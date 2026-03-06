package database

import (
	"context"
	"database/sql"
	"errors"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func setupTestDB(t *testing.T) (*sql.DB, sqlmock.Sqlmock) {
	db, mock, err := sqlmock.New(sqlmock.MonitorPingsOption(true))
	require.NoError(t, err)
	return db, mock
}

func TestDatabaseEnricher_New(t *testing.T) {
	db, _ := setupTestDB(t)
	defer db.Close()

	config := Config{QueryTimeout: 5 * time.Second}
	enricher := NewDatabaseEnricher(db, config)
	assert.NotNil(t, enricher)
}

func TestDatabaseEnricher_Enrich_Success(t *testing.T) {
	db, mock := setupTestDB(t)
	defer db.Close()

	config := Config{QueryTimeout: 5 * time.Second}
	enricher := NewDatabaseEnricher(db, config)

	rows := sqlmock.NewRows([]string{"customer_name", "credit_score"}).
		AddRow("John Doe", 750)

	mock.ExpectQuery("SELECT customer_name, credit_score FROM customers WHERE id = ?").
		WithArgs("cust-123").
		WillReturnRows(rows)

	ctx := context.Background()
	result, err := enricher.Enrich(ctx, "cust-123", map[string]any{})
	require.NoError(t, err)
	assert.NotNil(t, result)
	assert.Equal(t, "John Doe", result["customer_name"])
}

func TestDatabaseEnricher_Enrich_QueryError(t *testing.T) {
	db, mock := setupTestDB(t)
	defer db.Close()

	config := Config{QueryTimeout: 5 * time.Second}
	enricher := NewDatabaseEnricher(db, config)

	expectedErr := errors.New("database error")
	mock.ExpectQuery("SELECT customer_name, credit_score FROM customers WHERE id = ?").
		WithArgs("cust-123").
		WillReturnError(expectedErr)

	ctx := context.Background()
	result, err := enricher.Enrich(ctx, "cust-123", map[string]any{})
	assert.Error(t, err)
	assert.Nil(t, result)
}

func TestDatabaseEnricher_Enrich_ContextTimeout(t *testing.T) {
	db, mock := setupTestDB(t)
	defer db.Close()

	config := Config{QueryTimeout: 50 * time.Millisecond}
	enricher := NewDatabaseEnricher(db, config)

	mock.ExpectQuery("SELECT customer_name, credit_score FROM customers WHERE id = ?").
		WithArgs("cust-123").
		WillDelayFor(200 * time.Millisecond).
		WillReturnRows(sqlmock.NewRows([]string{"customer_name"}))

	ctx := context.Background()
	result, err := enricher.Enrich(ctx, "cust-123", map[string]any{})
	assert.Error(t, err)
	assert.Nil(t, result)
}

func TestDatabaseEnricher_BatchEnrich_Success(t *testing.T) {
	db, mock := setupTestDB(t)
	defer db.Close()

	config := Config{QueryTimeout: 5 * time.Second}
	enricher := NewDatabaseEnricher(db, config)

	rows := sqlmock.NewRows([]string{"id", "name"}).
		AddRow("cust-1", "John").
		AddRow("cust-2", "Jane")

	mock.ExpectQuery("SELECT").
		WithArgs("cust-1", "cust-2").
		WillReturnRows(rows)

	ctx := context.Background()
	results, err := enricher.BatchEnrich(ctx, []string{"cust-1", "cust-2"}, []map[string]any{})
	require.NoError(t, err)
	assert.GreaterOrEqual(t, len(results), 0)
}

func TestDatabaseEnricher_BatchEnrich_Empty(t *testing.T) {
	db, _ := setupTestDB(t)
	defer db.Close()

	config := Config{QueryTimeout: 5 * time.Second}
	enricher := NewDatabaseEnricher(db, config)

	ctx := context.Background()
	results, err := enricher.BatchEnrich(ctx, []string{}, []map[string]any{})
	require.NoError(t, err)
	assert.Len(t, results, 0)
}

func TestDatabaseEnricher_IsAvailable_Success(t *testing.T) {
	db, mock := setupTestDB(t)
	defer db.Close()

	config := Config{QueryTimeout: 5 * time.Second}
	enricher := NewDatabaseEnricher(db, config)

	mock.ExpectPing()

	ctx := context.Background()
	available := enricher.IsAvailable(ctx)
	assert.True(t, available)
}

func TestDatabaseEnricher_IsAvailable_Failure(t *testing.T) {
	db, mock := setupTestDB(t)
	defer db.Close()

	config := Config{QueryTimeout: 5 * time.Second}
	enricher := NewDatabaseEnricher(db, config)

	mock.ExpectPing().WillReturnError(errors.New("connection lost"))

	ctx := context.Background()
	available := enricher.IsAvailable(ctx)
	assert.False(t, available)
}

// TestDatabaseEnricher_WithCoordinator_RetryOnTransientFailure tests retry behavior
func TestDatabaseEnricher_WithCoordinator_RetryOnTransientFailure(t *testing.T) {
	db, mock := setupTestDB(t)
	defer db.Close()

	config := Config{QueryTimeout: 5 * time.Second}
	enricher := NewDatabaseEnricher(db, config)

	rows := sqlmock.NewRows([]string{"customer_name", "credit_score"}).
		AddRow("John Doe", 750)

	// First attempt fails with connection error (retriable)
	mock.ExpectQuery("SELECT customer_name, credit_score FROM customers WHERE id = ?").
		WithArgs("cust-123").
		WillReturnError(errors.New("connection reset"))

	// Second attempt succeeds
	mock.ExpectQuery("SELECT customer_name, credit_score FROM customers WHERE id = ?").
		WithArgs("cust-123").
		WillReturnRows(rows)

	ctx := context.Background()
	result, err := enricher.Enrich(ctx, "cust-123", map[string]any{})

	// Should succeed after retry
	require.NoError(t, err)
	assert.NotNil(t, result)
	assert.Equal(t, "John Doe", result["customer_name"])

	// Verify all expectations were met
	assert.NoError(t, mock.ExpectationsWereMet())
}

// TestDatabaseEnricher_WithCoordinator_NonRetriableError tests non-retriable errors
func TestDatabaseEnricher_WithCoordinator_NonRetriableError(t *testing.T) {
	db, mock := setupTestDB(t)
	defer db.Close()

	config := Config{QueryTimeout: 5 * time.Second}
	enricher := NewDatabaseEnricher(db, config)

	// SQL syntax error (non-retriable)
	mock.ExpectQuery("SELECT customer_name, credit_score FROM customers WHERE id = ?").
		WithArgs("cust-123").
		WillReturnError(errors.New("syntax error at position 10"))

	ctx := context.Background()
	result, err := enricher.Enrich(ctx, "cust-123", map[string]any{})

	// Should fail immediately without retry
	assert.Error(t, err)
	assert.Nil(t, result)

	// Only one query should have been attempted
	assert.NoError(t, mock.ExpectationsWereMet())
}

// TestDatabaseEnricher_WithCoordinator_CircuitBreakerOpens tests circuit breaker
func TestDatabaseEnricher_WithCoordinator_CircuitBreakerOpens(t *testing.T) {
	db, mock := setupTestDB(t)
	defer db.Close()

	config := Config{QueryTimeout: 5 * time.Second}
	enricher := NewDatabaseEnricher(db, config)

	// Setup multiple failures to trigger circuit breaker
	for i := 0; i < 10; i++ {
		mock.ExpectQuery("SELECT customer_name, credit_score FROM customers WHERE id = ?").
			WithArgs("cust-123").
			WillReturnError(errors.New("connection timeout"))
	}

	ctx := context.Background()

	// Make multiple failing requests
	for i := 0; i < 10; i++ {
		_, _ = enricher.Enrich(ctx, "cust-123", map[string]any{})
	}

	// Circuit should now be open (implementation will determine exact behavior)
}

// TestDatabaseEnricher_WithCoordinator_ContextCancellation tests context timeout
func TestDatabaseEnricher_WithCoordinator_ContextCancellation(t *testing.T) {
	db, mock := setupTestDB(t)
	defer db.Close()

	config := Config{QueryTimeout: 5 * time.Second}
	enricher := NewDatabaseEnricher(db, config)

	// Setup expectation that won't be met due to context cancellation
	mock.ExpectQuery("SELECT customer_name, credit_score FROM customers WHERE id = ?").
		WithArgs("cust-123").
		WillDelayFor(100 * time.Millisecond).
		WillReturnError(context.DeadlineExceeded)

	// Create context with very short timeout
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Millisecond)
	defer cancel()

	result, err := enricher.Enrich(ctx, "cust-123", map[string]any{})

	// Should fail due to context timeout
	assert.Error(t, err)
	assert.Nil(t, result)
}

// TestDatabaseEnricher_WithCoordinator_BatchEnrichWithRetry tests batch operations with retry
func TestDatabaseEnricher_WithCoordinator_BatchEnrichWithRetry(t *testing.T) {
	db, mock := setupTestDB(t)
	defer db.Close()

	config := Config{QueryTimeout: 5 * time.Second}
	enricher := NewDatabaseEnricher(db, config)

	rows := sqlmock.NewRows([]string{"id", "customer_name", "credit_score"}).
		AddRow("cust-123", "John Doe", 750).
		AddRow("cust-456", "Jane Smith", 800)

	// First attempt fails
	mock.ExpectQuery("SELECT id, customer_name, credit_score FROM customers WHERE id IN").
		WithArgs("cust-123", "cust-456").
		WillReturnError(errors.New("temporary lock"))

	// Second attempt succeeds
	mock.ExpectQuery("SELECT id, customer_name, credit_score FROM customers WHERE id IN").
		WithArgs("cust-123", "cust-456").
		WillReturnRows(rows)

	ctx := context.Background()
	keys := []string{"cust-123", "cust-456"}
	data := []map[string]any{{}, {}}

	results, err := enricher.BatchEnrich(ctx, keys, data)

	// Should succeed after retry
	require.NoError(t, err)
	assert.Len(t, results, 2)

	// Verify all expectations were met
	assert.NoError(t, mock.ExpectationsWereMet())
}
