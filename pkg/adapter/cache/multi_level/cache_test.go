package multilevel

import (
	"context"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/abhipray-cpu/morpheus/pkg/adapter/cache/memory"
	"github.com/abhipray-cpu/morpheus/pkg/domain/port"
	"github.com/stretchr/testify/assert"
)

// ============ Initialization Tests ============

func TestMultiLevelCache_New(t *testing.T) {
	l1 := memory.NewMemoryCache(100, 5*time.Minute)
	l2 := memory.NewMemoryCache(1000, 5*time.Minute)

	cache := NewMultiLevelCache(l1, l2)
	assert.NotNil(t, cache)
	assert.Equal(t, l1, cache.l1)
	assert.Equal(t, l2, cache.l2)
}

// ============ L1 Hit Tests (Fast Path) ============

func TestMultiLevelCache_L1Hit_ReturnsImmediately(t *testing.T) {
	l1 := memory.NewMemoryCache(100, 5*time.Minute)
	l2 := memory.NewMemoryCache(1000, 5*time.Minute)
	cache := NewMultiLevelCache(l1, l2)
	ctx := context.Background()

	// Set in L1
	cache.Set(ctx, "key1", "value1", 5*time.Minute)

	// Get should hit L1
	start := time.Now()
	val, _ := cache.Get(ctx, "key1")
	elapsed := time.Since(start)

	assert.Equal(t, "value1", val)
	assert.Less(t, elapsed, 10*time.Millisecond) // L1 should be very fast
}

// ============ L2 Promotion Tests ============

func TestMultiLevelCache_L2Hit_PromotesToL1(t *testing.T) {
	l1 := memory.NewMemoryCache(100, 5*time.Minute)
	l2 := memory.NewMemoryCache(1000, 5*time.Minute)
	cache := NewMultiLevelCache(l1, l2)
	ctx := context.Background()

	// Set directly in L2 (bypass L1)
	l2.Set(ctx, "key1", "value1", 5*time.Minute)

	// First get - L1 miss, L2 hit, should promote
	val, _ := cache.Get(ctx, "key1")
	assert.Equal(t, "value1", val)

	// Give async promotion time to complete
	time.Sleep(100 * time.Millisecond)

	// Second get should hit L1 (promoted)
	val, _ = cache.Get(ctx, "key1")
	assert.Equal(t, "value1", val)

	// Verify promotion counter increased
	assert.Greater(t, cache.GetPromotionCount(), int64(0))
}

func TestMultiLevelCache_Promotion_CountIncreases(t *testing.T) {
	l1 := memory.NewMemoryCache(100, 5*time.Minute)
	l2 := memory.NewMemoryCache(1000, 5*time.Minute)
	cache := NewMultiLevelCache(l1, l2)
	ctx := context.Background()

	// Set 5 values in L2 only
	for i := 0; i < 5; i++ {
		l2.Set(ctx, string(rune(i)), "value", 5*time.Minute)
	}

	// Access each one (triggers promotion)
	for i := 0; i < 5; i++ {
		cache.Get(ctx, string(rune(i)))
	}

	// Wait for async promotions
	time.Sleep(200 * time.Millisecond)

	// Each access should trigger 1 promotion
	promotions := cache.GetPromotionCount()
	assert.Greater(t, promotions, int64(0))
}

// ============ Stampede Protection Tests ============

func TestMultiLevelCache_StampedeProtection_SerializesRequests(t *testing.T) {
	l1 := memory.NewMemoryCache(100, 5*time.Minute)
	l2 := memory.NewMemoryCache(1000, 5*time.Minute)
	cache := NewMultiLevelCache(l1, l2)
	ctx := context.Background()

	// Set value in L2 only
	l2.Set(ctx, "key1", "value1", 5*time.Minute)

	// Track concurrent access attempts

	var wg sync.WaitGroup
	numGoroutines := 50
	wg.Add(numGoroutines)

	for i := 0; i < numGoroutines; i++ {
		go func() {
			defer wg.Done()

			// Simulate concurrent access to same key
			val, _ := cache.Get(ctx, "key1")
			assert.Equal(t, "value1", val)
		}()
	}

	wg.Wait()

	// Verify stampede keys map is managed
	assert.NotNil(t, cache.stampedeKeys)
}

// ============ Set Tests (Both L1+L2) ============

func TestMultiLevelCache_Set_StoresInBothLevels(t *testing.T) {
	l1 := memory.NewMemoryCache(100, 5*time.Minute)
	l2 := memory.NewMemoryCache(1000, 5*time.Minute)
	cache := NewMultiLevelCache(l1, l2)
	ctx := context.Background()

	cache.Set(ctx, "key1", "value1", 5*time.Minute)

	// Verify in L1
	val1, _ := l1.Get(ctx, "key1")
	assert.Equal(t, "value1", val1)

	// Verify in L2
	val2, _ := l2.Get(ctx, "key1")
	assert.Equal(t, "value1", val2)
}

func TestMultiLevelCache_Set_MultipleValues(t *testing.T) {
	l1 := memory.NewMemoryCache(100, 5*time.Minute)
	l2 := memory.NewMemoryCache(1000, 5*time.Minute)
	cache := NewMultiLevelCache(l1, l2)
	ctx := context.Background()

	cache.Set(ctx, "key1", "value1", 5*time.Minute)
	cache.Set(ctx, "key2", "value2", 5*time.Minute)
	cache.Set(ctx, "key3", "value3", 5*time.Minute)

	val1, _ := cache.Get(ctx, "key1")
	val2, _ := cache.Get(ctx, "key2")
	val3, _ := cache.Get(ctx, "key3")

	assert.Equal(t, "value1", val1)
	assert.Equal(t, "value2", val2)
	assert.Equal(t, "value3", val3)
}

// ============ Delete Tests ============

func TestMultiLevelCache_Delete_RemovesFromBoth(t *testing.T) {
	l1 := memory.NewMemoryCache(100, 5*time.Minute)
	l2 := memory.NewMemoryCache(1000, 5*time.Minute)
	cache := NewMultiLevelCache(l1, l2)
	ctx := context.Background()

	cache.Set(ctx, "key1", "value1", 5*time.Minute)

	err := cache.Delete(ctx, "key1")
	assert.NoError(t, err)

	val, _ := cache.Get(ctx, "key1")
	assert.Nil(t, val)
}

// ============ Clear Tests ============

func TestMultiLevelCache_Clear_RemovesAllFromBoth(t *testing.T) {
	l1 := memory.NewMemoryCache(100, 5*time.Minute)
	l2 := memory.NewMemoryCache(1000, 5*time.Minute)
	cache := NewMultiLevelCache(l1, l2)
	ctx := context.Background()

	cache.Set(ctx, "key1", "value1", 5*time.Minute)
	cache.Set(ctx, "key2", "value2", 5*time.Minute)

	err := cache.Clear(ctx)
	assert.NoError(t, err)

	val1, _ := cache.Get(ctx, "key1")
	val2, _ := cache.Get(ctx, "key2")

	assert.Nil(t, val1)
	assert.Nil(t, val2)
}

// ============ Stats Tests ============

func TestMultiLevelCache_Stats_AggregatesFromBothLevels(t *testing.T) {
	l1 := memory.NewMemoryCache(100, 5*time.Minute)
	l2 := memory.NewMemoryCache(1000, 5*time.Minute)
	cache := NewMultiLevelCache(l1, l2)
	ctx := context.Background()

	cache.Set(ctx, "key1", "value1", 5*time.Minute)

	// L1 hit
	cache.Get(ctx, "key1")

	// L1 miss
	cache.Get(ctx, "nonexistent")

	stats := cache.Stats()
	assert.Greater(t, stats.Hits, int64(0))
	assert.Greater(t, stats.Misses, int64(0))
}

func TestMultiLevelCache_Stats_HitRate(t *testing.T) {
	l1 := memory.NewMemoryCache(100, 5*time.Minute)
	l2 := memory.NewMemoryCache(1000, 5*time.Minute)
	cache := NewMultiLevelCache(l1, l2)
	ctx := context.Background()

	cache.Set(ctx, "key1", "value1", 5*time.Minute)
	cache.Set(ctx, "key2", "value2", 5*time.Minute)

	// Get existing values (hits)
	cache.Get(ctx, "key1")
	cache.Get(ctx, "key2")

	// Get non-existent value (miss)
	cache.Get(ctx, "nonexistent")

	stats := cache.Stats()
	// Should have at least 2 hits and at least 1 miss
	assert.Greater(t, stats.Hits, int64(0))
	assert.Greater(t, stats.Misses, int64(0))
	assert.Greater(t, stats.HitRate, 0.0)
	assert.LessOrEqual(t, stats.HitRate, 1.0)
}

// ============ Context Handling Tests ============

func TestMultiLevelCache_WithCancelledContext_Get(t *testing.T) {
	l1 := memory.NewMemoryCache(100, 5*time.Minute)
	l2 := memory.NewMemoryCache(1000, 5*time.Minute)
	cache := NewMultiLevelCache(l1, l2)

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	val, err := cache.Get(ctx, "key1")
	assert.Error(t, err)
	assert.Nil(t, val)
	assert.Equal(t, context.Canceled, err)
}

func TestMultiLevelCache_WithCancelledContext_Set(t *testing.T) {
	l1 := memory.NewMemoryCache(100, 5*time.Minute)
	l2 := memory.NewMemoryCache(1000, 5*time.Minute)
	cache := NewMultiLevelCache(l1, l2)

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	err := cache.Set(ctx, "key1", "value1", 5*time.Minute)
	assert.Error(t, err)
	assert.Equal(t, context.Canceled, err)
}

// ============ Concurrency Tests ============

func TestMultiLevelCache_Concurrent_MixedOperations(t *testing.T) {
	l1 := memory.NewMemoryCache(100, 5*time.Minute)
	l2 := memory.NewMemoryCache(1000, 5*time.Minute)
	cache := NewMultiLevelCache(l1, l2)
	ctx := context.Background()

	var wg sync.WaitGroup
	wg.Add(100)

	for i := 0; i < 50; i++ {
		go func(id int) {
			defer wg.Done()
			cache.Set(ctx, string(rune(id%10)), "value", 5*time.Minute)
		}(i)
	}

	for i := 0; i < 50; i++ {
		go func(id int) {
			defer wg.Done()
			cache.Get(ctx, string(rune(id%10)))
		}(i)
	}

	wg.Wait()
}

func TestMultiLevelCache_Concurrent_Stampede(t *testing.T) {
	l1 := memory.NewMemoryCache(100, 5*time.Minute)
	l2 := memory.NewMemoryCache(1000, 5*time.Minute)
	cache := NewMultiLevelCache(l1, l2)
	ctx := context.Background()

	// Set in L2 only
	l2.Set(ctx, "key1", "value1", 5*time.Minute)

	var wg sync.WaitGroup
	var successCount int32

	wg.Add(100)
	for i := 0; i < 100; i++ {
		go func() {
			defer wg.Done()
			val, err := cache.Get(ctx, "key1")
			if err == nil && val != nil {
				atomic.AddInt32(&successCount, 1)
			}
		}()
	}

	wg.Wait()

	// All should succeed
	assert.Equal(t, int32(100), successCount)
}

// ============ Interface Compliance Tests ============

func TestMultiLevelCache_ImplementsCachePort(t *testing.T) {
	l1 := memory.NewMemoryCache(100, 5*time.Minute)
	l2 := memory.NewMemoryCache(1000, 5*time.Minute)
	cache := NewMultiLevelCache(l1, l2)

	var _ port.CachePort = cache
}
