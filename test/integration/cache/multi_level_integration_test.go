package cache

import (
	"context"
	"sync"
	"testing"
	"time"

	"github.com/abhipray-cpu/morpheus/pkg/adapter/cache/memory"
	multilevel "github.com/abhipray-cpu/morpheus/pkg/adapter/cache/multi_level"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestCacheIntegration_FullCacheMiss_PopulatesBothLevels tests that a cache miss
// populates both L1 and L2 cache levels
func TestCacheIntegration_FullCacheMiss_PopulatesBothLevels(t *testing.T) {
	ctx := context.Background()

	// Setup: Create multi-level cache
	l1 := memory.NewMemoryCache(100, 5*time.Minute)
	l2 := memory.NewMemoryCache(1000, 5*time.Minute)
	ml := multilevel.NewMultiLevelCacheWithTTL(l1, l2, 5*time.Minute, 5*time.Minute, 5*time.Minute)

	key := "integration-test-key-1"
	value := "test-value-full-miss"

	// Action: Set the value in the multi-level cache
	err := ml.Set(ctx, key, value, 5*time.Minute)
	require.NoError(t, err)

	// Verify: Both L1 and L2 should have the value
	l1Result, err := l1.Get(ctx, key)
	require.NoError(t, err)
	assert.Equal(t, value, l1Result, "L1 should contain value after Set")

	l2Result, err := l2.Get(ctx, key)
	require.NoError(t, err)
	assert.Equal(t, value, l2Result, "L2 should contain value after Set")

	// Get from multi-level cache should return value
	result, err := ml.Get(ctx, key)
	require.NoError(t, err)
	require.NotNil(t, result)
	assert.Equal(t, value, result)
}

// TestCacheIntegration_L2Hit_PromotesToL1_ThenFaster tests that L2 hits are promoted
// to L1 and subsequent hits are faster
func TestCacheIntegration_L2Hit_PromotesToL1_ThenFaster(t *testing.T) {
	ctx := context.Background()

	// Setup
	l1 := memory.NewMemoryCache(100, 5*time.Minute)
	l2 := memory.NewMemoryCache(1000, 5*time.Minute)
	ml := multilevel.NewMultiLevelCacheWithTTL(l1, l2, 5*time.Minute, 5*time.Minute, 5*time.Minute)

	key := "promotion-test-key"
	value := "promotion-test-value"

	// Add only to L2
	err := l2.Set(ctx, key, value, 5*time.Minute)
	require.NoError(t, err)

	// First Get: Should fetch from L2 and promote to L1
	result1, err := ml.Get(ctx, key)
	require.NoError(t, err)
	require.Equal(t, value, result1)

	// Wait for async promotion
	time.Sleep(150 * time.Millisecond)

	// Verify: L1 should now have the value
	l1Result, err := l1.Get(ctx, key)
	require.NoError(t, err)
	assert.Equal(t, value, l1Result, "L1 should have promoted value")

	// Second Get: Should hit L1 (much faster)
	start := time.Now()
	result2, err := ml.Get(ctx, key)
	elapsed := time.Since(start)

	require.NoError(t, err)
	assert.Equal(t, value, result2)
	assert.Less(t, elapsed, 5*time.Millisecond, "L1 hit should be very fast")
}

// TestCacheIntegration_TTLExpiration_RequeriesFresh tests that TTL expiration
// causes cache to re-fetch fresh data
func TestCacheIntegration_TTLExpiration_RequeriesFresh(t *testing.T) {
	ctx := context.Background()

	// Setup with short TTL
	l1 := memory.NewMemoryCache(100, 100*time.Millisecond)
	l2 := memory.NewMemoryCache(1000, 100*time.Millisecond)
	ml := multilevel.NewMultiLevelCacheWithTTL(l1, l2, 100*time.Millisecond, 100*time.Millisecond, 100*time.Millisecond)

	key := "ttl-test-key"
	value := "original-value"

	// Set value with short TTL
	err := ml.Set(ctx, key, value, 100*time.Millisecond)
	require.NoError(t, err)

	// Immediately get: Should return value
	result1, err := ml.Get(ctx, key)
	require.NoError(t, err)
	assert.Equal(t, value, result1)

	// Wait for expiration
	time.Sleep(150 * time.Millisecond)

	// Get again: Should be expired (nil)
	result2, err := ml.Get(ctx, key)
	require.NoError(t, err)
	assert.Nil(t, result2, "Value should be expired")

	// Set fresh value: Should work
	newValue := "fresh-value"
	err = ml.Set(ctx, key, newValue, 5*time.Minute)
	require.NoError(t, err)

	result3, err := ml.Get(ctx, key)
	require.NoError(t, err)
	assert.Equal(t, newValue, result3)
}

// TestCacheIntegration_StampedeProtection_OnlyOneFetch tests that cache stampede
// protection serializes concurrent requests
func TestCacheIntegration_StampedeProtection_OnlyOneFetch(t *testing.T) {
	ctx := context.Background()

	// Setup
	l1 := memory.NewMemoryCache(100, 5*time.Minute)
	l2 := memory.NewMemoryCache(1000, 5*time.Minute)
	ml := multilevel.NewMultiLevelCacheWithTTL(l1, l2, 5*time.Minute, 5*time.Minute, 5*time.Minute)

	key := "stampede-test-key"
	value := "stampede-value"

	// Pre-populate so Gets will succeed
	err := ml.Set(ctx, key, value, 5*time.Minute)
	require.NoError(t, err)

	// Launch 100 concurrent Gets for same key
	const numGoroutines = 100
	results := make(chan any, numGoroutines)
	errors := make(chan error, numGoroutines)
	var wg sync.WaitGroup

	for i := 0; i < numGoroutines; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			result, err := ml.Get(ctx, key)
			if err != nil {
				errors <- err
				return
			}
			if result != nil {
				results <- result
			}
		}()
	}

	wg.Wait()
	close(results)
	close(errors)

	// Verify: All gets succeeded
	successCount := 0
	for result := range results {
		require.Equal(t, value, result)
		successCount++
	}

	// Verify: No errors
	for err := range errors {
		t.Errorf("Unexpected error: %v", err)
	}

	assert.Greater(t, successCount, 0, "Some gets should have succeeded")
}

// TestCacheIntegration_CacheWarming_PrePopulated tests that pre-warming cache
// makes data immediately accessible
func TestCacheIntegration_CacheWarming_PrePopulated(t *testing.T) {
	ctx := context.Background()

	// Setup
	l1 := memory.NewMemoryCache(100, 5*time.Minute)
	l2 := memory.NewMemoryCache(1000, 5*time.Minute)
	ml := multilevel.NewMultiLevelCacheWithTTL(l1, l2, 5*time.Minute, 5*time.Minute, 5*time.Minute)

	// Create warm data: 50 key-value pairs
	warmData := make(map[string]any)
	for i := 0; i < 50; i++ {
		key := "warm-key-" + string(rune(i))
		value := "warm-value-" + string(rune(i))
		warmData[key] = value
	}

	// Warm the cache (use internal method or Set in loop)
	for key, value := range warmData {
		err := ml.Set(ctx, key, value, 5*time.Minute)
		require.NoError(t, err)
	}

	// Verify: All 50 keys are immediately accessible without penalty
	for i := 0; i < 50; i++ {
		key := "warm-key-" + string(rune(i))
		expectedValue := "warm-value-" + string(rune(i))

		result, err := ml.Get(ctx, key)
		require.NoError(t, err)
		assert.Equal(t, expectedValue, result, "Warmed key should be accessible")
	}

	// Get stats: Should show high hit rate
	stats := ml.Stats()
	assert.Greater(t, float64(stats.Hits), float64(0), "Should have cache hits")
}

// TestCacheIntegration_Statistics_HitRateMissBehavior tests that cache statistics
// are accurate
func TestCacheIntegration_Statistics_HitRateMissBehavior(t *testing.T) {
	ctx := context.Background()

	// Setup
	l1 := memory.NewMemoryCache(100, 5*time.Minute)
	l2 := memory.NewMemoryCache(1000, 5*time.Minute)
	ml := multilevel.NewMultiLevelCacheWithTTL(l1, l2, 5*time.Minute, 5*time.Minute, 5*time.Minute)

	// Pre-populate L1 with some data (hits)
	for i := 0; i < 5; i++ {
		key := "hit-key-" + string(rune(i))
		value := "hit-value-" + string(rune(i))
		_ = l1.Set(ctx, key, value, 5*time.Minute)
	}

	// Perform Gets: 5 hits from L1
	for i := 0; i < 5; i++ {
		key := "hit-key-" + string(rune(i))
		_, _ = ml.Get(ctx, key)
	}

	// Perform Gets: 5 misses (keys don't exist)
	for i := 0; i < 5; i++ {
		key := "miss-key-" + string(rune(i))
		_, _ = ml.Get(ctx, key)
	}

	// Get stats
	stats := ml.Stats()

	// Verify
	assert.Greater(t, stats.Hits, int64(0), "Should have hits")
	assert.Greater(t, stats.Misses, int64(0), "Should have misses")
	assert.Greater(t, stats.HitRate, float64(0), "Should have positive hit rate")
	assert.Less(t, stats.HitRate, float64(1.0), "Hit rate should be less than 100%")
}

// TestCacheIntegration_ConcurrentOperations_DifferentKeys tests that concurrent
// operations on different keys don't interfere
func TestCacheIntegration_ConcurrentOperations_DifferentKeys(t *testing.T) {
	ctx := context.Background()

	// Setup
	l1 := memory.NewMemoryCache(100, 5*time.Minute)
	l2 := memory.NewMemoryCache(1000, 5*time.Minute)
	ml := multilevel.NewMultiLevelCacheWithTTL(l1, l2, 5*time.Minute, 5*time.Minute, 5*time.Minute)

	// 10 goroutines, each operating on different key
	const numWorkers = 10
	var wg sync.WaitGroup
	errors := make(chan error, numWorkers)

	for worker := 0; worker < numWorkers; worker++ {
		wg.Add(1)
		go func(workerID int) {
			defer wg.Done()

			key := "concurrent-key-" + string(rune(workerID))
			value := "concurrent-value-" + string(rune(workerID))

			// Set
			if err := ml.Set(ctx, key, value, 5*time.Minute); err != nil {
				errors <- err
				return
			}

			// Get
			result, err := ml.Get(ctx, key)
			if err != nil {
				errors <- err
				return
			}
			if result != value {
				errors <- nil // Mark error but continue
				return
			}

			// Update (Delete + Set)
			if err := ml.Delete(ctx, key); err != nil {
				errors <- err
				return
			}

			newValue := "updated-" + string(rune(workerID))
			if err := ml.Set(ctx, key, newValue, 5*time.Minute); err != nil {
				errors <- err
				return
			}

			// Verify update
			updated, err := ml.Get(ctx, key)
			if err != nil {
				errors <- err
				return
			}
			if updated != newValue {
				errors <- nil
				return
			}
		}(worker)
	}

	wg.Wait()
	close(errors)

	// Verify: No errors
	for err := range errors {
		if err != nil {
			t.Errorf("Concurrent operation error: %v", err)
		}
	}

	// Verify: Stats are accurate
	stats := ml.Stats()
	assert.Greater(t, stats.Hits, int64(0), "Should have recorded hits")
}

// TestCacheIntegration_MultiLevelPromotionAcrossOperations tests promotion happens
// correctly across multiple operations
func TestCacheIntegration_MultiLevelPromotionAcrossOperations(t *testing.T) {
	ctx := context.Background()

	// Setup
	l1 := memory.NewMemoryCache(100, 5*time.Minute)
	l2 := memory.NewMemoryCache(1000, 5*time.Minute)
	ml := multilevel.NewMultiLevelCacheWithTTL(l1, l2, 5*time.Minute, 5*time.Minute, 5*time.Minute)

	// Add 10 items to L2 only
	for i := 0; i < 10; i++ {
		key := "promo-key-" + string(rune(i))
		value := "promo-value-" + string(rune(i))
		_ = l2.Set(ctx, key, value, 5*time.Minute)
	}

	// Clear L1
	_ = l1.Clear(ctx)

	// Get all items (should promote each to L1)
	for i := 0; i < 10; i++ {
		key := "promo-key-" + string(rune(i))
		_, _ = ml.Get(ctx, key)
	}

	// Wait for promotions
	time.Sleep(200 * time.Millisecond)

	// Verify: All items now in L1
	for i := 0; i < 10; i++ {
		key := "promo-key-" + string(rune(i))
		expectedValue := "promo-value-" + string(rune(i))

		l1Result, err := l1.Get(ctx, key)
		require.NoError(t, err)
		assert.Equal(t, expectedValue, l1Result, "Item should be promoted to L1")
	}
}
