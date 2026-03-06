package database

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"time"

	"github.com/abhipray-cpu/morpheus/pkg/adapter/enrichment/shared"
	errorpkg "github.com/abhipray-cpu/morpheus/pkg/adapter/error"
	"github.com/abhipray-cpu/morpheus/pkg/domain/entity"
	"github.com/abhipray-cpu/morpheus/pkg/domain/port"
)

// DatabaseEnricher implements port.EnrichmentPort using a database backend
// It supports both single and batch enrichment with configurable queries and error handling
type DatabaseEnricher struct {
	db          *sql.DB
	config      Config
	coordinator *errorpkg.Coordinator
}

// NewDatabaseEnricher creates a new database enricher instance with error handling
func NewDatabaseEnricher(db *sql.DB, config Config) port.EnrichmentPort {
	if config.QueryTimeout == 0 {
		config.QueryTimeout = DefaultConfig().QueryTimeout
	}

	// Create error handling coordinator
	// Default: 3 retries, exponential backoff, circuit breaker enabled, no DLQ
	retry := errorpkg.NewRetryHandler(errorpkg.RetryConfig{
		MaxAttempts:  3,
		InitialDelay: 100 * time.Millisecond,
		MaxDelay:     5 * time.Second,
		Multiplier:   2.0,
	})

	circuit := shared.NewCircuitBreaker(shared.CircuitBreakerConfig{
		FailureThreshold: 5,
		SuccessThreshold: 2,
		Timeout:          30 * time.Second,
	})

	coordinator := errorpkg.NewCoordinator(
		errorpkg.CoordinatorConfig{
			EnableRetry:   true,
			EnableCircuit: true,
			EnableDLQ:     false,
		},
		retry,
		circuit,
		nil, // No DLQ for database enricher by default
	)

	return &DatabaseEnricher{
		db:          db,
		config:      config,
		coordinator: coordinator,
	}
}

// Enrich retrieves enrichment data for a single key from the database
// Uses coordinator for automatic retry, circuit breaking, and error handling
func (de *DatabaseEnricher) Enrich(ctx context.Context, key string, data map[string]any) (map[string]any, error) {
	// Create job for error handling coordinator
	job := entity.NewJob(key, entity.PriorityHigh, data)

	var result map[string]any

	// Execute with coordinator (handles retry, circuit breaker, DLQ)
	err := de.coordinator.Execute(ctx, job, func(ctx context.Context) error {
		queryCtx, cancel := context.WithTimeout(ctx, de.config.QueryTimeout)
		defer cancel()

		// Use configured query or default
		query := de.getQuery()
		row := de.db.QueryRowContext(queryCtx, query, key)

		// Scan the row into a map
		var scanErr error
		result, scanErr = scanRow(row)
		if scanErr == sql.ErrNoRows {
			// No rows is not an error, just return nil
			return nil
		}
		if scanErr != nil {
			// Determine if error is retriable
			if isRetriableDBError(scanErr) {
				return errorpkg.NewRetryableError(fmt.Errorf("enrich query failed: %w", scanErr))
			}
			return errorpkg.NewNonRetryableError(fmt.Errorf("enrich query failed: %w", scanErr))
		}

		return nil
	})

	return result, err
}

// isRetriableDBError determines if a database error should be retried
func isRetriableDBError(err error) bool {
	if err == nil {
		return false
	}
	errStr := err.Error()
	// Common retriable database errors
	retriableErrors := []string{
		"deadlock",
		"lock wait timeout",
		"connection reset",
		"connection refused",
		"connection lost",
		"connection pool exhausted",
		"temporary",
		"timeout",
	}
	for _, retriable := range retriableErrors {
		if strings.Contains(strings.ToLower(errStr), retriable) {
			return true
		}
	}
	return false
}

// BatchEnrich retrieves enrichment data for multiple keys from the database
// Implements efficient batch querying using IN clause with error handling
func (de *DatabaseEnricher) BatchEnrich(ctx context.Context, keys []string, data []map[string]any) ([]map[string]any, error) {
	if len(keys) == 0 {
		return []map[string]any{}, nil
	}

	// Create job for batch operation
	job := entity.NewJob("batch", entity.PriorityMedium, map[string]any{
		"keys": keys,
	})

	var results []map[string]any

	// Execute with coordinator
	err := de.coordinator.Execute(ctx, job, func(ctx context.Context) error {
		queryCtx, cancel := context.WithTimeout(ctx, de.config.QueryTimeout)
		defer cancel()

		// Build batch query with IN clause
		placeholders := make([]string, len(keys))
		args := make([]any, len(keys))
		for i, key := range keys {
			placeholders[i] = "?"
			args[i] = key
		}

		query := de.getBatchQuery(strings.Join(placeholders, ","))

		rows, queryErr := de.db.QueryContext(queryCtx, query, args...)
		if queryErr != nil {
			if isRetriableDBError(queryErr) {
				return errorpkg.NewRetryableError(fmt.Errorf("batch query failed: %w", queryErr))
			}
			return errorpkg.NewNonRetryableError(fmt.Errorf("batch query failed: %w", queryErr))
		}
		defer func() {
			if err := rows.Close(); err != nil {
				// Log or handle the close error silently
				_ = err
			}
		}()

		// Scan all result rows
		results = []map[string]any{}
		for rows.Next() {
			result, scanErr := scanRowFromRows(rows)
			if scanErr != nil {
				return errorpkg.NewNonRetryableError(fmt.Errorf("failed to scan row: %w", scanErr))
			}
			results = append(results, result)
		}

		if rowsErr := rows.Err(); rowsErr != nil {
			if isRetriableDBError(rowsErr) {
				return errorpkg.NewRetryableError(rowsErr)
			}
			return errorpkg.NewNonRetryableError(rowsErr)
		}

		return nil
	})

	if err != nil {
		return nil, err
	}

	return results, nil
}

// IsAvailable checks if the database is reachable and healthy
func (de *DatabaseEnricher) IsAvailable(ctx context.Context) bool {
	queryCtx, cancel := context.WithTimeout(ctx, de.config.QueryTimeout)
	defer cancel()

	err := de.db.PingContext(queryCtx)
	return err == nil
}

// getQuery returns the configured query or default
func (de *DatabaseEnricher) getQuery() string {
	if de.config.DefaultQuery != "" {
		return de.config.DefaultQuery
	}
	// Default query - should be overridden via config in production
	return "SELECT customer_name, credit_score FROM customers WHERE id = ?"
}

// getBatchQuery returns a batch query with IN clause
func (de *DatabaseEnricher) getBatchQuery(placeholders string) string {
	// Default batch query structure - customize via config
	return fmt.Sprintf("SELECT id, customer_name, credit_score FROM customers WHERE id IN (%s)", placeholders)
}

// scanRow scans a single row from QueryRow
func scanRow(row *sql.Row) (map[string]any, error) {
	var name string
	var score int

	err := row.Scan(&name, &score)
	if err != nil {
		return nil, err
	}

	result := make(map[string]any)
	result["customer_name"] = name
	result["credit_score"] = score

	return result, nil
}

// scanRowFromRows scans a row from Rows
func scanRowFromRows(rows *sql.Rows) (map[string]any, error) {
	// Get column names
	cols, err := rows.Columns()
	if err != nil {
		return nil, err
	}

	// Prepare scan targets
	values := make([]any, len(cols))
	for i := range cols {
		values[i] = new(any)
	}

	// Scan row
	err = rows.Scan(values...)
	if err != nil {
		return nil, err
	}

	// Build result map
	result := make(map[string]any)
	for i, col := range cols {
		result[col] = *values[i].(*any)
	}

	return result, nil
}
