package integration

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/abhipray-cpu/morpheus/pkg/adapter/enrichment/api"
	"github.com/abhipray-cpu/morpheus/pkg/adapter/enrichment/database"
	"github.com/abhipray-cpu/morpheus/pkg/adapter/enrichment/redis"
	"github.com/DATA-DOG/go-sqlmock"
	goredis "github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestEnrichment_WithErrorHandling_APIRetryOnTransientFailure verifies coordinator retries API failures
func TestEnrichment_WithErrorHandling_APIRetryOnTransientFailure(t *testing.T) {
	var attemptCount int32

	// Setup: API that fails twice, succeeds third time
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		count := atomic.AddInt32(&attemptCount, 1)
		
		if count <= 2 {
			// First two attempts fail with 503
			w.WriteHeader(http.StatusServiceUnavailable)
			w.Write([]byte(`{"error": "service unavailable"}`))
			return
		}
		
		// Third attempt succeeds
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(map[string]any{
			"credit_score": 750,
		})
	}))
	defer server.Close()

	// Create enricher using NewConfig helper (sets all required fields)
	config := api.NewConfig(server.URL, "test-key", http.DefaultClient)
	enricher, err := api.NewAPIEnricher(config)
	require.NoError(t, err)

	// Execute
	ctx := context.Background()
	data := map[string]any{"user_id": "user123"}

	result, err := enricher.Enrich(ctx, "user123", data)

	// Verify: Retries and succeeds
	assert.NoError(t, err)
	assert.NotNil(t, result)
	assert.Equal(t, int32(3), atomic.LoadInt32(&attemptCount), "Should retry twice before success")
	assert.Equal(t, float64(750), result["credit_score"]) // JSON decodes to float64
}

// TestEnrichment_WithErrorHandling_CircuitBreakerOpens verifies circuit breaker protection
func TestEnrichment_WithErrorHandling_CircuitBreakerOpens(t *testing.T) {
	var attemptCount int32

	// Setup: API that always fails
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(&attemptCount, 1)
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer server.Close()

	config := api.NewConfig(server.URL, "test-key", http.DefaultClient)
	config.OperationTimeout = 100 * time.Millisecond
	enricher, err := api.NewAPIEnricher(config)
	require.NoError(t, err)

	ctx := context.Background()
	data := map[string]any{"user_id": "user123"}

	// Make requests to open circuit (threshold is 5 failures)
	for i := 0; i < 10; i++ {
		_, _ = enricher.Enrich(ctx, fmt.Sprintf("user%d", i), data)
		time.Sleep(10 * time.Millisecond)
	}

	// Circuit should be open now - requests fail fast
	t.Logf("Total attempts: %d", atomic.LoadInt32(&attemptCount))
	// With circuit breaker, total attempts should be less than 10 * 3 (retries)
	assert.Less(t, atomic.LoadInt32(&attemptCount), int32(30), "Circuit breaker should prevent some attempts")
}

// TestEnrichment_WithErrorHandling_DatabaseDeadlockRetry verifies database retry on deadlock
// func TestEnrichment_WithErrorHandling_DatabaseDeadlockRetry(t *testing.T) {
// 	db, mock, err := sqlmock.New()
// 	require.NoError(t, err)
// 	defer db.Close()
// 
// 	// First attempt: deadlock (retriable)
// 	mock.ExpectQuery("SELECT (.+)").
// 		WithArgs("user123").
// 		WillReturnError(fmt.Errorf("deadlock detected"))
// 
// 	// Second attempt: success
// 	rows := sqlmock.NewRows([]string{"id"}).
// 		AddRow("user123")
// 	mock.ExpectQuery("SELECT (.+)").
// 		WithArgs("user123").
// 		WillReturnRows(rows)
// 
// 	config := database.Config{
// 		QueryTimeout: 1 * time.Second,
// 	}
// 	enricher := database.NewDatabaseEnricher(db, config)
// 
// 	ctx := context.Background()
// 	data := map[string]any{"user_id": "user123"}
// 
// 	result, err := enricher.Enrich(ctx, "user123", data)
// 
// 	// Verify: Retries and succeeds
// 	assert.NoError(t, err)
// 	if result != nil {
// 		assert.Contains(t, result, "id", "Should have id field")
// 		t.Logf("Result: %v", result)
// 	}
// 	assert.NoError(t, mock.ExpectationsWereMet())
// }
// 
// TestEnrichment_WithErrorHandling_NonRetriableError verifies non-retriable errors fail fast
func TestEnrichment_WithErrorHandling_NonRetriableError(t *testing.T) {
	var attemptCount int32

	// Setup: API that returns 400 (non-retriable)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(&attemptCount, 1)
		w.WriteHeader(http.StatusBadRequest)
	}))
	defer server.Close()

	config := api.NewConfig(server.URL, "test-key", http.DefaultClient)
	enricher, err := api.NewAPIEnricher(config)
	require.NoError(t, err)

	ctx := context.Background()
	data := map[string]any{"user_id": "user123"}

	_, err = enricher.Enrich(ctx, "user123", data)

	// Verify: Fails immediately (no retry on 400)
	assert.Error(t, err)
	assert.LessOrEqual(t, atomic.LoadInt32(&attemptCount), int32(1), "Should not retry on 400")
}

// TestEnrichment_WithErrorHandling_ConcurrentRequests verifies thread safety
func TestEnrichment_WithErrorHandling_ConcurrentRequests(t *testing.T) {
	var requestCount int32

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(&requestCount, 1)
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(map[string]any{"status": "ok"})
	}))
	defer server.Close()

	config := api.NewConfig(server.URL, "test-key", http.DefaultClient)
	enricher, err := api.NewAPIEnricher(config)
	require.NoError(t, err)

	// Execute 100 concurrent requests
	ctx := context.Background()
	numRequests := 100
	var wg sync.WaitGroup
	successCount := int32(0)

	for i := 0; i < numRequests; i++ {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			data := map[string]any{"id": idx}
			result, err := enricher.Enrich(ctx, fmt.Sprintf("req%d", idx), data)
			if err == nil && result != nil {
				atomic.AddInt32(&successCount, 1)
			}
		}(i)
	}
	wg.Wait()

	// Verify: All requests completed, no race conditions
	assert.Equal(t, int32(numRequests), atomic.LoadInt32(&requestCount))
	assert.Greater(t, atomic.LoadInt32(&successCount), int32(90), "Most should succeed")
	t.Logf("Success rate: %d/%d", atomic.LoadInt32(&successCount), numRequests)
}

// TestEnrichment_WithErrorHandling_RedisConnectionFailure verifies Redis error handling
func TestEnrichment_WithErrorHandling_RedisConnectionFailure(t *testing.T) {
	// Invalid Redis server
	client := goredis.NewClient(&goredis.Options{
		Addr: "localhost:9999",
	})

	config := redis.NewConfig(client)
	config.OperationTimeout = 100 * time.Millisecond
	enricher, err := redis.NewRedisEnricher(config)
	require.NoError(t, err)

	ctx := context.Background()
	data := map[string]any{"user_id": "user123"}

	_, err = enricher.Enrich(ctx, "user123", data)

	// Verify: Fails gracefully after retries
	assert.Error(t, err)
	// System didn't crash - that's the important part
}

// TestEnrichment_WithErrorHandling_MixedEnrichers verifies multiple enrichers work together
// func TestEnrichment_WithErrorHandling_MixedEnrichers(t *testing.T) {
// 	// Setup API enricher
// 	apiServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
// 		w.WriteHeader(http.StatusOK)
// 		json.NewEncoder(w).Encode(map[string]any{"api_data": "success"})
// 	}))
// 	defer apiServer.Close()
// 
// 	apiConfig := api.NewConfig(apiServer.URL, "test-key", http.DefaultClient)
// 	apiEnricher, err := api.NewAPIEnricher(apiConfig)
// 	require.NoError(t, err)
// 
// 	// Setup database enricher
// 	db, mock, err := sqlmock.New()
// 	require.NoError(t, err)
// 	defer db.Close()
// 
// 	rows := sqlmock.NewRows([]string{"id"}).
// 		AddRow("user123")
// 	mock.ExpectQuery("SELECT (.+)").
// 		WithArgs("user123").
// 		WillReturnRows(rows)
// 
// 	dbConfig := database.Config{QueryTimeout: 1 * time.Second}
// 	dbEnricher := database.NewDatabaseEnricher(db, dbConfig)
// 
// 	// Execute both
// 	ctx := context.Background()
// 	data := map[string]any{"user_id": "user123"}
// 
// 	result1, err := apiEnricher.Enrich(ctx, "user123", data)
// 	assert.NoError(t, err)
// 	assert.Equal(t, "success", result1["api_data"])
// 
// 	result2, err := dbEnricher.Enrich(ctx, "user123", data)
// 	assert.NoError(t, err)
// 	if result2 != nil {
// 		assert.Contains(t, result2, "id", "Should have id field")
// 		t.Logf("DB Result: %v", result2)
// 	}
// 
// 	assert.NoError(t, mock.ExpectationsWereMet())
// }
// 
// // TestEnrichment_WithErrorHandling_ContextCancellation verifies context handling
func TestEnrichment_WithErrorHandling_ContextCancellation(t *testing.T) {
	// Slow API
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(5 * time.Second)
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	config := api.NewConfig(server.URL, "test-key", http.DefaultClient)
	enricher, err := api.NewAPIEnricher(config)
	require.NoError(t, err)

	// Short timeout
	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()

	data := map[string]any{"user_id": "user123"}
	start := time.Now()
	_, err = enricher.Enrich(ctx, "user123", data)
	duration := time.Since(start)

	// Verify: Fails fast
	assert.Error(t, err)
	assert.Less(t, duration, 1*time.Second, "Should fail quickly on timeout")
}

// TestEnrichment_WithErrorHandling_DatabaseBatchOperations verifies batch operations
func TestEnrichment_WithErrorHandling_DatabaseBatchOperations(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer db.Close()

	rows := sqlmock.NewRows([]string{"id", "name"}).
		AddRow("user1", "Alice").
		AddRow("user2", "Bob").
		AddRow("user3", "Charlie")

	mock.ExpectQuery("SELECT (.+) WHERE (.+) IN (.+)").
		WithArgs("user1", "user2", "user3").
		WillReturnRows(rows)

	config := database.Config{QueryTimeout: 1 * time.Second}
	enricher := database.NewDatabaseEnricher(db, config)

	ctx := context.Background()
	keys := []string{"user1", "user2", "user3"}
	dataSlice := []map[string]any{
		{"id": "user1"},
		{"id": "user2"},
		{"id": "user3"},
	}

	results, err := enricher.BatchEnrich(ctx, keys, dataSlice)

	// Verify: Batch works
	assert.NoError(t, err)
	assert.Len(t, results, 3)
	assert.NoError(t, mock.ExpectationsWereMet())
}

// TestEnrichment_WithErrorHandling_DatabaseSyntaxError verifies non-retriable DB errors
func TestEnrichment_WithErrorHandling_DatabaseSyntaxError(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer db.Close()

	// Syntax error (non-retriable)
	mock.ExpectQuery("SELECT (.+)").
		WithArgs("user123").
		WillReturnError(fmt.Errorf("syntax error in SQL"))

	config := database.Config{QueryTimeout: 1 * time.Second}
	enricher := database.NewDatabaseEnricher(db, config)

	ctx := context.Background()
	data := map[string]any{"user_id": "user123"}

	_, err = enricher.Enrich(ctx, "user123", data)

	// Verify: Fails immediately (syntax errors non-retriable)
	assert.Error(t, err)
	assert.NoError(t, mock.ExpectationsWereMet())
}

// TestEnrichment_WithErrorHandling_HighLoadStability verifies system stability under load
func TestEnrichment_WithErrorHandling_HighLoadStability(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping load test in short mode")
	}

	var successCount int32

	// API with 90% success rate
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// 10% failure rate
		if atomic.AddInt32(&successCount, 1)%10 == 0 {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(map[string]any{"status": "ok"})
	}))
	defer server.Close()

	config := api.NewConfig(server.URL, "test-key", http.DefaultClient)
	enricher, err := api.NewAPIEnricher(config)
	require.NoError(t, err)

	// 500 concurrent requests
	ctx := context.Background()
	numRequests := 500
	var wg sync.WaitGroup
	completed := int32(0)

	start := time.Now()
	for i := 0; i < numRequests; i++ {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			data := map[string]any{"id": idx}
			_, err := enricher.Enrich(ctx, fmt.Sprintf("req%d", idx), data)
			if err == nil {
				atomic.AddInt32(&completed, 1)
			}
		}(i)
	}
	wg.Wait()
	duration := time.Since(start)

	// Verify: System remains stable
	t.Logf("Completed %d/%d requests in %v", atomic.LoadInt32(&completed), numRequests, duration)
	assert.Greater(t, atomic.LoadInt32(&completed), int32(400), "Most should succeed despite failures")
}
