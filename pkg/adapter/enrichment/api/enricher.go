package api

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/abhipray-cpu/morpheus/pkg/adapter/enrichment/shared"
	errorpkg "github.com/abhipray-cpu/morpheus/pkg/adapter/error"
	"github.com/abhipray-cpu/morpheus/pkg/domain/entity"
	"github.com/abhipray-cpu/morpheus/pkg/domain/port"
)

// APIEnricher implements the EnrichmentPort interface using HTTP API as backend
// Supports single and batch enrichment with rate limiting and error handling
type APIEnricher struct {
	client      *http.Client
	config      Config
	rateLimiter *RateLimiter
	healthCheck *HealthChecker
	coordinator *errorpkg.Coordinator // Error handling coordinator
}

// NewAPIEnricher creates a new API enrichment adapter with error handling
// Validates configuration and initializes rate limiter and error coordinator
func NewAPIEnricher(config Config) (port.EnrichmentPort, error) {
	if err := config.Validate(); err != nil {
		return nil, err
	}

	rateLimiter := NewRateLimiter(config.RequestsPerSecond)
	healthCheck := NewHealthChecker(config.Client, config.OperationTimeout, config.BaseURL, config.HealthCheckPath)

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
		nil, // No DLQ for API enricher by default
	)

	return &APIEnricher{
		client:      config.Client,
		config:      config,
		rateLimiter: rateLimiter,
		healthCheck: healthCheck,
		coordinator: coordinator,
	}, nil
}

// Enrich fetches enrichment data from API for a single key
// Uses coordinator for automatic retry, circuit breaking, and error handling
// Respects rate limiting and operation timeout
func (ae *APIEnricher) Enrich(ctx context.Context, key string, data map[string]any) (map[string]any, error) {
	// Create job for error handling coordinator
	job := entity.NewJob(key, entity.PriorityHigh, data)

	var result map[string]any

	// Execute with coordinator (handles retry, circuit breaker, DLQ)
	err := ae.coordinator.Execute(ctx, job, func(ctx context.Context) error {
		// Rate limit
		if err := ae.rateLimiter.Wait(ctx); err != nil {
			return errorpkg.NewNonRetryableError(err)
		}

		// Create timeout context for this attempt
		attemptCtx, cancel := context.WithTimeout(ctx, ae.config.OperationTimeout)
		defer cancel()

		url := fmt.Sprintf("%s/enrich/%s", ae.config.BaseURL, key)
		payload, _ := json.Marshal(data)

		req, err := http.NewRequestWithContext(attemptCtx, "POST", url, bytes.NewReader(payload))
		if err != nil {
			return errorpkg.NewNonRetryableError(err)
		}

		ae.setAuthHeader(req)
		req.Header.Set("Content-Type", "application/json")

		resp, err := ae.client.Do(req)
		if err != nil {
			// Network errors are retriable
			return errorpkg.NewRetryableError(err)
		}
		defer func() {
			if err := resp.Body.Close(); err != nil {
				_ = err
			}
		}()

		// Server errors (5xx) are retriable
		if resp.StatusCode >= 500 {
			return errorpkg.NewRetryableError(fmt.Errorf("API error: status %d", resp.StatusCode))
		}

		// Client errors (4xx) are non-retriable
		if resp.StatusCode >= 400 {
			return errorpkg.NewNonRetryableError(fmt.Errorf("API error: status %d", resp.StatusCode))
		}

		if resp.StatusCode != http.StatusOK {
			return errorpkg.NewNonRetryableError(fmt.Errorf("API error: status %d", resp.StatusCode))
		}

		if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
			return errorpkg.NewNonRetryableError(err)
		}

		return nil
	})

	return result, err
}

// BatchEnrich fetches enrichment data for multiple keys
// Processes each key respecting rate limiting
func (ae *APIEnricher) BatchEnrich(ctx context.Context, keys []string, data []map[string]any) ([]map[string]any, error) {
	if len(keys) == 0 {
		return []map[string]any{}, nil
	}

	results := make([]map[string]any, len(keys))

	for i, key := range keys {
		result, err := ae.Enrich(ctx, key, data[i])
		if err != nil {
			results[i] = data[i]
			continue
		}
		results[i] = result
	}

	return results, nil
}

// IsAvailable checks if API is reachable and healthy
func (ae *APIEnricher) IsAvailable(ctx context.Context) bool {
	return ae.healthCheck.IsHealthy(ctx)
}

// setAuthHeader sets the authorization header
func (ae *APIEnricher) setAuthHeader(req *http.Request) {
	if ae.config.APIKey != "" {
		req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", ae.config.APIKey))
	}
}
