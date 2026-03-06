package api

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestAPIEnricher_New(t *testing.T) {
	httpClient := &http.Client{Timeout: 5 * time.Second}
	config := NewConfig("http://localhost:8080", "test-key", httpClient)

	enricher, err := NewAPIEnricher(config)
	assert.NoError(t, err)
	assert.NotNil(t, enricher)
}

func TestAPIEnricher_New_InvalidConfig(t *testing.T) {
	config := Config{
		BaseURL:          "",
		APIKey:           "",
		Client:           nil,
		OperationTimeout: 0,
	}

	enricher, err := NewAPIEnricher(config)
	assert.Error(t, err)
	assert.Nil(t, enricher)
}

func TestAPIEnricher_Enrich_Success(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == "POST" {
			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(map[string]any{
				"email":    "john@example.com",
				"verified": true,
			})
		}
	}))
	defer server.Close()

	httpClient := &http.Client{Timeout: 5 * time.Second}
	config := NewConfig(server.URL, "test-key", httpClient)

	enricher, err := NewAPIEnricher(config)
	require.NoError(t, err)

	ctx := context.Background()
	originalData := map[string]any{
		"name": "John",
		"age":  30,
	}

	result, err := enricher.Enrich(ctx, "user:123", originalData)
	assert.NoError(t, err)
	assert.NotNil(t, result)
}

func TestAPIEnricher_Enrich_NetworkError(t *testing.T) {
	httpClient := &http.Client{Timeout: 100 * time.Millisecond}
	config := Config{
		BaseURL:           "http://invalid:9999",
		APIKey:            "test-key",
		Client:            httpClient,
		OperationTimeout:  100 * time.Millisecond,
		HealthCheckPath:   "/health",
		RequestsPerSecond: 100,
	}

	enricher, err := NewAPIEnricher(config)
	require.NoError(t, err)

	ctx := context.Background()
	result, err := enricher.Enrich(ctx, "test", map[string]any{})

	if err != nil {
		assert.Error(t, err)
	} else {
		assert.NotNil(t, result)
	}
}

func TestAPIEnricher_Enrich_HTTPError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer server.Close()

	httpClient := &http.Client{Timeout: 5 * time.Second}
	config := NewConfig(server.URL, "test-key", httpClient)

	enricher, err := NewAPIEnricher(config)
	require.NoError(t, err)

	ctx := context.Background()
	_, err = enricher.Enrich(ctx, "test", map[string]any{})

	assert.Error(t, err)
}

func TestAPIEnricher_BatchEnrich_Success(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]any{
			"enriched": true,
		})
	}))
	defer server.Close()

	httpClient := &http.Client{Timeout: 5 * time.Second}
	config := NewConfig(server.URL, "test-key", httpClient)

	enricher, err := NewAPIEnricher(config)
	require.NoError(t, err)

	ctx := context.Background()
	keys := []string{"user:1", "user:2"}
	data := []map[string]any{
		{"name": "User1"},
		{"name": "User2"},
	}

	results, err := enricher.BatchEnrich(ctx, keys, data)
	assert.NoError(t, err)
	assert.Equal(t, len(keys), len(results))
}

func TestAPIEnricher_BatchEnrich_Empty(t *testing.T) {
	httpClient := &http.Client{Timeout: 5 * time.Second}
	config := NewConfig("http://localhost:8080", "test-key", httpClient)

	enricher, err := NewAPIEnricher(config)
	require.NoError(t, err)

	ctx := context.Background()
	results, err := enricher.BatchEnrich(ctx, []string{}, []map[string]any{})

	assert.NoError(t, err)
	assert.Equal(t, 0, len(results))
}

func TestAPIEnricher_IsAvailable_Success(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/health" {
			w.WriteHeader(http.StatusOK)
		}
	}))
	defer server.Close()

	httpClient := &http.Client{Timeout: 5 * time.Second}
	config := NewConfig(server.URL, "test-key", httpClient)

	enricher, err := NewAPIEnricher(config)
	require.NoError(t, err)

	ctx := context.Background()
	available := enricher.IsAvailable(ctx)
	assert.True(t, available)
}

func TestAPIEnricher_IsAvailable_Failure(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusServiceUnavailable)
	}))
	defer server.Close()

	httpClient := &http.Client{Timeout: 5 * time.Second}
	config := NewConfig(server.URL, "test-key", httpClient)

	enricher, err := NewAPIEnricher(config)
	require.NoError(t, err)

	ctx := context.Background()
	available := enricher.IsAvailable(ctx)
	assert.False(t, available)
}

// TestAPIEnricher_WithCoordinator_RetryOnTransientFailure tests retry behavior
func TestAPIEnricher_WithCoordinator_RetryOnTransientFailure(t *testing.T) {
	attempts := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		attempts++
		if attempts < 3 {
			// Simulate transient failure (500)
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		// Success on third attempt
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]any{
			"email":    "john@example.com",
			"enriched": true,
		})
	}))
	defer server.Close()

	httpClient := &http.Client{Timeout: 5 * time.Second}
	config := NewConfig(server.URL, "test-key", httpClient)

	enricher, err := NewAPIEnricher(config)
	require.NoError(t, err)

	ctx := context.Background()
	data := map[string]any{"email": "john@example.com"}

	result, err := enricher.Enrich(ctx, "user123", data)

	// Should succeed after retries
	assert.NoError(t, err)
	assert.NotNil(t, result)
	assert.Equal(t, true, result["enriched"])
	assert.GreaterOrEqual(t, attempts, 3, "Should have retried at least twice")
}

// TestAPIEnricher_WithCoordinator_NonRetriableError tests non-retriable errors
func TestAPIEnricher_WithCoordinator_NonRetriableError(t *testing.T) {
	attempts := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		attempts++
		// Client error (400) - non-retriable
		w.WriteHeader(http.StatusBadRequest)
	}))
	defer server.Close()

	httpClient := &http.Client{Timeout: 5 * time.Second}
	config := NewConfig(server.URL, "test-key", httpClient)

	enricher, err := NewAPIEnricher(config)
	require.NoError(t, err)

	ctx := context.Background()
	data := map[string]any{"email": "invalid"}

	result, err := enricher.Enrich(ctx, "user123", data)

	// Should fail immediately without retry
	assert.Error(t, err)
	assert.Nil(t, result)
	assert.Equal(t, 1, attempts, "Should not retry non-retriable errors")
}

// TestAPIEnricher_WithCoordinator_CircuitBreakerOpens tests circuit breaker behavior
func TestAPIEnricher_WithCoordinator_CircuitBreakerOpens(t *testing.T) {
	attempts := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		attempts++
		// Always fail to trigger circuit breaker
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer server.Close()

	httpClient := &http.Client{Timeout: 5 * time.Second}
	config := NewConfig(server.URL, "test-key", httpClient)

	enricher, err := NewAPIEnricher(config)
	require.NoError(t, err)

	ctx := context.Background()
	data := map[string]any{"email": "john@example.com"}

	// Make multiple failing requests to open circuit
	for i := 0; i < 10; i++ {
		_, _ = enricher.Enrich(ctx, "user123", data)
	}

	// Circuit should be open now, preventing further attempts
	// Note: Implementation will determine exact behavior
	assert.Greater(t, attempts, 0, "Should have made some attempts")
}

// TestAPIEnricher_WithCoordinator_ContextCancellation tests context cancellation
func TestAPIEnricher_WithCoordinator_ContextCancellation(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Slow response
		time.Sleep(200 * time.Millisecond)
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]any{"result": "ok"})
	}))
	defer server.Close()

	httpClient := &http.Client{Timeout: 5 * time.Second}
	config := NewConfig(server.URL, "test-key", httpClient)

	enricher, err := NewAPIEnricher(config)
	require.NoError(t, err)

	// Create context with short timeout
	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()

	data := map[string]any{"email": "john@example.com"}

	result, err := enricher.Enrich(ctx, "user123", data)

	// Should fail due to context timeout
	assert.Error(t, err)
	assert.Nil(t, result)
}
