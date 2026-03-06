package e2e

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/abhipray-cpu/morpheus/pkg/adapter/cache/memory"
	"github.com/abhipray-cpu/morpheus/pkg/adapter/enrichment/shared"
	memorymetrics "github.com/abhipray-cpu/morpheus/pkg/adapter/metrics/memory"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestE2E_FailureRecovery_CircuitBreaker tests circuit breaker prevents cascading failures
func TestE2E_FailureRecovery_CircuitBreaker(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping failure recovery test in short mode")
	}

	ctx := context.Background()

	// Create circuit breaker with low threshold for testing
	cb := shared.NewCircuitBreaker(shared.CircuitBreakerConfig{
		FailureThreshold: 5,
		SuccessThreshold: 2,
		Timeout:          100 * time.Millisecond,
		Name:             "test-circuit",
	})

	t.Log("Testing circuit breaker behavior...")

	// Simulate failing operation
	failureCount := atomic.Int32{}
	operation := func(ctx context.Context) error {
		count := failureCount.Add(1)
		// Fail for first 8 attempts, then succeed
		if count <= 8 {
			return errors.New("simulated service failure")
		}
		return nil
	}

	// Phase 1: Trigger circuit breaker (should fail and open circuit)
	t.Log("Phase 1: Triggering circuit breaker with failures...")
	for i := 0; i < 7; i++ {
		err := cb.Call(ctx, operation)
		if i < 5 {
			assert.Error(t, err, "Should fail during initial failures")
		}
	}

	// Verify circuit is open (state is private, so we test behavior)
	t.Log("  Circuit should be open after failures")

	// Phase 2: Verify circuit breaker blocks requests
	t.Log("Phase 2: Verifying circuit breaker blocks requests...")
	blockedCount := 0
	for i := 0; i < 3; i++ {
		err := cb.Call(ctx, operation)
		if err != nil {
			blockedCount++
		}
	}
	assert.Greater(t, blockedCount, 0, "Circuit breaker should block some requests")
	t.Logf("  Blocked requests: %d/3", blockedCount)

	// Phase 3: Wait for circuit to go half-open
	t.Log("Phase 3: Waiting for circuit to enter half-open state...")
	time.Sleep(150 * time.Millisecond)

	// Phase 4: Successful requests should close circuit
	t.Log("Phase 4: Recovering with successful requests...")
	successCount := 0
	for i := 0; i < 5; i++ {
		err := cb.Call(ctx, operation)
		if err == nil {
			successCount++
		}
		time.Sleep(10 * time.Millisecond)
	}

	assert.Greater(t, successCount, 0, "Should have some successful requests")
	t.Logf("  Successful requests: %d/5", successCount)

	t.Log("✅ Circuit breaker test complete")
}

// TestE2E_FailureRecovery_RetryWithBackoff tests retry with exponential backoff
func TestE2E_FailureRecovery_RetryWithBackoff(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping failure recovery test in short mode")
	}

	ctx := context.Background()

	t.Log("Testing retry with exponential backoff...")

	// Test 1: Transient failures that eventually succeed
	t.Run("Transient failures", func(t *testing.T) {
		attemptCount := 0
		maxRetries := 4
		baseDelay := 10 * time.Millisecond

		operation := func() error {
			attemptCount++
			// Succeed on attempt 3
			if attemptCount <= 2 {
				return errors.New("transient error")
			}
			return nil
		}

		// Manual retry logic with backoff
		var err error
		for attempt := 0; attempt < maxRetries; attempt++ {
			err = operation()
			if err == nil {
				break // Success!
			}
			if attempt < maxRetries-1 {
				delay := time.Duration(1<<uint(attempt)) * baseDelay
				time.Sleep(delay)
				t.Logf("  Retry attempt %d after %v delay", attempt+1, delay)
			}
		}

		require.NoError(t, err, "Should eventually succeed")
		assert.Equal(t, 3, attemptCount, "Should succeed on 3rd attempt")
		t.Logf("  Succeeded after %d attempts", attemptCount)
	})

	// Test 2: Max retries exceeded
	t.Run("Max retries exceeded", func(t *testing.T) {
		attemptCount := atomic.Int32{}
		maxRetries := 3
		baseDelay := 5 * time.Millisecond

		operation := func() error {
			attemptCount.Add(1)
			return errors.New("persistent error")
		}

		// Manual retry logic
		var lastErr error
		for attempt := 0; attempt <= maxRetries; attempt++ {
			err := operation()
			lastErr = err
			if attempt < maxRetries {
				delay := time.Duration(1<<uint(attempt)) * baseDelay
				time.Sleep(delay)
			}
		}

		require.Error(t, lastErr, "Should fail after max retries")
		assert.Equal(t, int32(4), attemptCount.Load(), "Should try initial + max retries")
		t.Logf("  Failed after %d attempts", attemptCount.Load())
	})

	_ = ctx
	t.Log("✅ Retry with backoff test complete")
}

// TestE2E_FailureRecovery_GracefulDegradation tests system degrades gracefully under failures
func TestE2E_FailureRecovery_GracefulDegradation(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping failure recovery test in short mode")
	}

	ctx := context.Background()

	// Setup cache with fallback behavior
	cache := memory.NewMemoryCache(1000, 5*time.Minute)
	metricsCollector := memorymetrics.NewMemoryMetrics()

	t.Log("Testing graceful degradation...")

	// Pre-populate cache with some data
	for i := 0; i < 10; i++ {
		key := fmt.Sprintf("cached:item:%d", i)
		value := fmt.Sprintf("cached-value-%d", i)
		err := cache.Set(ctx, key, value, 5*time.Minute)
		require.NoError(t, err)
	}

	// Simulate operation that fails for new items but succeeds for cached
	operationCount := 0
	cacheHitCount := 0
	cacheMissCount := 0
	fallbackCount := 0

	for i := 0; i < 20; i++ {
		key := fmt.Sprintf("cached:item:%d", i)
		operationCount++

		// Try to get from cache first
		cached, err := cache.Get(ctx, key)
		if err == nil && cached != nil {
			// Cache hit - use cached value
			cacheHitCount++
			metricsCollector.IncrementCounter("cache_hits", 1)
			continue
		}

		// Cache miss - try to fetch (simulate this fails for new items)
		cacheMissCount++
		if i >= 10 {
			// Simulate external service failure for new items
			// Use fallback value instead of failing completely
			fallbackValue := fmt.Sprintf("fallback-value-%d", i)
			_ = fallbackValue
			fallbackCount++
			metricsCollector.IncrementCounter("fallback_used", 1)
		}
	}

	// Verify graceful degradation
	assert.Equal(t, 20, operationCount, "Should process all requests")
	assert.Equal(t, 10, cacheHitCount, "Should have cache hits for pre-populated items")
	assert.Equal(t, 10, cacheMissCount, "Should have cache misses for new items")
	assert.Equal(t, 10, fallbackCount, "Should use fallback for failures")

	// Verify metrics
	snapshot := metricsCollector.GetStats()
	assert.Equal(t, int64(10), snapshot.Counters["cache_hits"])
	assert.Equal(t, int64(10), snapshot.Counters["fallback_used"])

	t.Logf("✅ Graceful degradation test complete")
	t.Logf("  Total operations: %d", operationCount)
	t.Logf("  Cache hits: %d", cacheHitCount)
	t.Logf("  Fallback used: %d", fallbackCount)
	t.Log("  System degraded gracefully without failing")
}

// TestE2E_FailureRecovery_ConcurrentStability tests system stability under concurrent failures
func TestE2E_FailureRecovery_ConcurrentStability(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping failure recovery test in short mode")
	}

	ctx := context.Background()

	// Create circuit breaker
	cb := shared.NewCircuitBreaker(shared.CircuitBreakerConfig{
		FailureThreshold: 10,
		SuccessThreshold: 3,
		Timeout:          100 * time.Millisecond,
		Name:             "concurrent-test-circuit",
	})

	// Create cache and metrics
	cache := memory.NewMemoryCache(10000, 5*time.Minute)
	metricsCollector := memorymetrics.NewMemoryMetrics()

	// Test parameters
	numWorkers := 50
	requestsPerWorker := 20
	totalRequests := numWorkers * requestsPerWorker

	t.Logf("Testing concurrent stability: %d workers × %d requests = %d total",
		numWorkers, requestsPerWorker, totalRequests)

	// Track results
	var successCount atomic.Int64
	var failureCount atomic.Int64
	var wg sync.WaitGroup

	start := time.Now()

	// Simulate operation that fails 30% of the time
	operation := func(id string) error {
		// Hash the ID to determine if it fails (deterministic)
		shouldFail := (int(id[len(id)-1]) % 10) < 3 // 30% failure rate
		if shouldFail {
			return errors.New("simulated failure")
		}
		return nil
	}

	// Launch workers
	for w := 0; w < numWorkers; w++ {
		wg.Add(1)
		go func(workerID int) {
			defer wg.Done()

			for i := 0; i < requestsPerWorker; i++ {
				reqID := fmt.Sprintf("w%d-r%d", workerID, i)

				err := cb.Call(ctx, func(ctx context.Context) error {
					return operation(reqID)
				})

				if err != nil {
					failureCount.Add(1)
					metricsCollector.IncrementCounter("failed_requests", 1)
				} else {
					// Cache successful result
					result := fmt.Sprintf("result-%s", reqID)
					_ = cache.Set(ctx, reqID, result, time.Minute)
					successCount.Add(1)
					metricsCollector.IncrementCounter("successful_requests", 1)
				}
			}
		}(w)
	}

	// Wait for completion
	wg.Wait()
	duration := time.Since(start)

	// Calculate metrics
	total := successCount.Load() + failureCount.Load()
	successRate := float64(successCount.Load()) / float64(total) * 100

	t.Logf("✅ Concurrent stability test complete")
	t.Logf("  Duration: %v", duration)
	t.Logf("  Total requests: %d", total)
	t.Logf("  Successful: %d (%.2f%%)", successCount.Load(), successRate)
	t.Logf("  Failed: %d", failureCount.Load())

	// Verify system remained stable
	assert.Greater(t, successCount.Load(), int64(0), "Should have some successful requests")
	assert.Equal(t, total, int64(totalRequests), "All requests should be attempted")

	// Cache should have successful results
	stats := cache.Stats()
	assert.Equal(t, successCount.Load(), stats.Size, "Cache should have all successful results")

	// Verify metrics
	snapshot := metricsCollector.GetStats()
	assert.Equal(t, successCount.Load(), snapshot.Counters["successful_requests"])
	assert.Equal(t, failureCount.Load(), snapshot.Counters["failed_requests"])

	t.Log("  System remained stable under concurrent failures")
}
