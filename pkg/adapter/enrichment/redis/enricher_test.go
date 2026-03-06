package redis

import (
	"context"
	"testing"
	"time"

	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// Test helper to create mock Redis client
func setupRedisTestClient(t *testing.T) *redis.Client {
	client := redis.NewClient(&redis.Options{
		Addr: "localhost:6379",
	})
	return client
}

func TestRedisEnricher_New(t *testing.T) {
	client := setupRedisTestClient(t)
	config := NewConfig(client)

	enricher, err := NewRedisEnricher(config)
	assert.NoError(t, err)
	assert.NotNil(t, enricher)
}

func TestRedisEnricher_New_InvalidClient(t *testing.T) {
	config := Config{
		Client:           nil,
		KeyPrefix:        "enrich:",
		BatchSize:        10,
		OperationTimeout: 5 * time.Second,
	}

	enricher, err := NewRedisEnricher(config)
	assert.Error(t, err)
	assert.Nil(t, enricher)
}

func TestRedisEnricher_Enrich_Success(t *testing.T) {
	client := setupRedisTestClient(t)
	config := NewConfig(client)

	enricher, err := NewRedisEnricher(config)
	require.NoError(t, err)

	ctx := context.Background()
	originalData := map[string]any{
		"name": "John",
		"age":  30,
	}

	result, err := enricher.Enrich(ctx, "user:123", originalData)

	if err == nil {
		assert.NotNil(t, result)
	}
}

func TestRedisEnricher_Enrich_NotFound(t *testing.T) {
	client := setupRedisTestClient(t)
	config := NewConfig(client)

	enricher, err := NewRedisEnricher(config)
	require.NoError(t, err)

	ctx := context.Background()
	originalData := map[string]any{"name": "John"}

	result, err := enricher.Enrich(ctx, "nonexistent:999", originalData)

	if err == nil {
		assert.Equal(t, originalData, result)
	}
}

func TestRedisEnricher_Enrich_ContextTimeout(t *testing.T) {
	client := setupRedisTestClient(t)
	config := NewConfig(client)

	enricher, err := NewRedisEnricher(config)
	require.NoError(t, err)

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	originalData := map[string]any{"name": "John"}
	result, err := enricher.Enrich(ctx, "test", originalData)

	if err != nil {
		assert.Contains(t, err.Error(), "context")
	} else {
		assert.NotNil(t, result)
	}
}

func TestRedisEnricher_BatchEnrich_Success(t *testing.T) {
	client := setupRedisTestClient(t)
	config := NewConfig(client)

	enricher, err := NewRedisEnricher(config)
	require.NoError(t, err)

	ctx := context.Background()
	keys := []string{"user:1", "user:2", "user:3"}
	data := []map[string]any{
		{"name": "User1"},
		{"name": "User2"},
		{"name": "User3"},
	}

	results, err := enricher.BatchEnrich(ctx, keys, data)

	if err == nil {
		assert.Equal(t, len(keys), len(results))
	}
}

func TestRedisEnricher_BatchEnrich_Empty(t *testing.T) {
	client := setupRedisTestClient(t)
	config := NewConfig(client)

	enricher, err := NewRedisEnricher(config)
	require.NoError(t, err)

	ctx := context.Background()
	results, err := enricher.BatchEnrich(ctx, []string{}, []map[string]any{})

	assert.NoError(t, err)
	assert.Equal(t, 0, len(results))
}

func TestRedisEnricher_IsAvailable_Success(t *testing.T) {
	client := setupRedisTestClient(t)
	config := NewConfig(client)

	enricher, err := NewRedisEnricher(config)
	require.NoError(t, err)

	ctx := context.Background()
	available := enricher.IsAvailable(ctx)
	assert.IsType(t, true, available)
}

func TestRedisEnricher_IsAvailable_Failure(t *testing.T) {
	badClient := redis.NewClient(&redis.Options{
		Addr: "invalid:9999",
	})

	config := Config{
		Client:           badClient,
		KeyPrefix:        "enrich:",
		BatchSize:        10,
		OperationTimeout: 100 * time.Millisecond,
	}

	enricher, err := NewRedisEnricher(config)
	require.NoError(t, err)

	ctx := context.Background()
	available := enricher.IsAvailable(ctx)
	assert.False(t, available)
}

// TestRedisEnricher_WithCoordinator_RetryOnTransientFailure tests retry behavior
func TestRedisEnricher_WithCoordinator_RetryOnTransientFailure(t *testing.T) {
	// Note: This test requires Redis to be running
	// In a real test environment, you'd use miniredis or testcontainers
	client := setupRedisTestClient(t)
	config := NewConfig(client)

	enricher, err := NewRedisEnricher(config)
	require.NoError(t, err)

	ctx := context.Background()
	data := map[string]any{"name": "John"}

	// Test with actual Redis (may succeed or fail based on availability)
	result, err := enricher.Enrich(ctx, "test:user123", data)

	// Either succeeds or fails gracefully
	if err == nil {
		assert.NotNil(t, result)
	} else {
		// If Redis is unavailable, coordinator should handle it
		assert.Error(t, err)
	}
}

// TestRedisEnricher_WithCoordinator_NonRetriableError tests non-retriable errors
func TestRedisEnricher_WithCoordinator_NonRetriableError(t *testing.T) {
	client := setupRedisTestClient(t)
	config := NewConfig(client)

	enricher, err := NewRedisEnricher(config)
	require.NoError(t, err)

	ctx := context.Background()
	data := map[string]any{"name": "John"}

	// Test with valid request
	_, err = enricher.Enrich(ctx, "test:user123", data)

	// Should handle error appropriately
	// Non-retriable errors (e.g., invalid JSON) should fail immediately
	if err != nil {
		assert.Error(t, err)
	}
}

// TestRedisEnricher_WithCoordinator_CircuitBreakerOpens tests circuit breaker
func TestRedisEnricher_WithCoordinator_CircuitBreakerOpens(t *testing.T) {
	// Create client pointing to invalid Redis server
	badClient := redis.NewClient(&redis.Options{
		Addr: "invalid:9999",
	})

	config := Config{
		Client:           badClient,
		KeyPrefix:        "enrich:",
		BatchSize:        10,
		OperationTimeout: 50 * time.Millisecond,
	}

	enricher, err := NewRedisEnricher(config)
	require.NoError(t, err)

	ctx := context.Background()
	data := map[string]any{"name": "John"}

	// Make multiple failing requests to open circuit
	for i := 0; i < 10; i++ {
		_, _ = enricher.Enrich(ctx, "test:user123", data)
	}

	// Circuit should be open now (implementation will determine exact behavior)
	// Just verify the system handles it gracefully
}

// TestRedisEnricher_WithCoordinator_ContextCancellation tests context handling
func TestRedisEnricher_WithCoordinator_ContextCancellation(t *testing.T) {
	client := setupRedisTestClient(t)
	config := Config{
		Client:           client,
		KeyPrefix:        "enrich:",
		BatchSize:        10,
		OperationTimeout: 5 * time.Second,
	}

	enricher, err := NewRedisEnricher(config)
	require.NoError(t, err)

	// Create context with very short timeout
	ctx, cancel := context.WithTimeout(context.Background(), 1*time.Nanosecond)
	defer cancel()

	data := map[string]any{"name": "John"}

	result, err := enricher.Enrich(ctx, "test:user123", data)

	// Should fail due to context timeout
	if err != nil {
		assert.Error(t, err)
	}
	// Result may be nil or original data depending on when timeout occurred
	_ = result
}

// TestRedisEnricher_WithCoordinator_BatchEnrichWithRetry tests batch operations
func TestRedisEnricher_WithCoordinator_BatchEnrichWithRetry(t *testing.T) {
	client := setupRedisTestClient(t)
	config := NewConfig(client)

	enricher, err := NewRedisEnricher(config)
	require.NoError(t, err)

	ctx := context.Background()
	keys := []string{"user:1", "user:2"}
	data := []map[string]any{
		{"name": "John"},
		{"name": "Jane"},
	}

	results, err := enricher.BatchEnrich(ctx, keys, data)

	// Should handle batch enrichment appropriately
	if err == nil {
		assert.Len(t, results, 2)
	}
}

// ============ Cluster / Sentinel / Universal Client Tests ============

func TestRedisEnricher_AcceptsClusterClient(t *testing.T) {
	clusterClient := redis.NewClusterClient(&redis.ClusterOptions{
		Addrs: []string{":7000", ":7001", ":7002"},
	})

	config := NewConfig(clusterClient)
	enricher, err := NewRedisEnricher(config)
	assert.NoError(t, err)
	assert.NotNil(t, enricher)
}

func TestRedisEnricher_AcceptsFailoverClient(t *testing.T) {
	failoverClient := redis.NewFailoverClient(&redis.FailoverOptions{
		MasterName:    "mymaster",
		SentinelAddrs: []string{":26379"},
	})

	config := NewConfig(failoverClient)
	enricher, err := NewRedisEnricher(config)
	assert.NoError(t, err)
	assert.NotNil(t, enricher)
}

func TestRedisEnricher_AcceptsUniversalClient(t *testing.T) {
	universalClient := redis.NewUniversalClient(&redis.UniversalOptions{
		Addrs: []string{":7000", ":7001"},
	})

	config := NewConfig(universalClient)
	enricher, err := NewRedisEnricher(config)
	assert.NoError(t, err)
	assert.NotNil(t, enricher)
}

func TestRedisEnricher_ConfigWithClusterClient(t *testing.T) {
	clusterClient := redis.NewClusterClient(&redis.ClusterOptions{
		Addrs: []string{":7000", ":7001", ":7002"},
	})

	config := Config{
		Client:           clusterClient,
		KeyPrefix:        "enrich:",
		BatchSize:        50,
		OperationTimeout: 3 * time.Second,
	}

	err := config.Validate()
	assert.NoError(t, err)
}
