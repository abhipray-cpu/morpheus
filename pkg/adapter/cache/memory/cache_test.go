package memory

import (
	"context"
	"fmt"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// ============ Initialization Tests ============

func TestMemoryCache_New(t *testing.T) {
	cache := NewMemoryCache(1000, 5*time.Minute)
	assert.NotNil(t, cache)
}

func TestMemoryCache_New_WithZeroCapacity(t *testing.T) {
	cache := NewMemoryCache(0, 5*time.Minute)
	assert.NotNil(t, cache)
}

func TestMemoryCache_New_WithZeroTTL(t *testing.T) {
	cache := NewMemoryCache(1000, 0)
	assert.NotNil(t, cache)
	// Should have default TTL
	assert.Greater(t, cache.ttl, time.Duration(0))
}

// ============ Basic Set/Get Tests ============

func TestMemoryCache_Set_And_Get(t *testing.T) {
	cache := NewMemoryCache(1000, 5*time.Minute)
	ctx := context.Background()

	err := cache.Set(ctx, "key1", "value1", 5*time.Minute)
	require.NoError(t, err)

	val, err := cache.Get(ctx, "key1")
	require.NoError(t, err)
	assert.Equal(t, "value1", val)
}

func TestMemoryCache_Get_NonExistent(t *testing.T) {
	cache := NewMemoryCache(1000, 5*time.Minute)
	ctx := context.Background()

	val, err := cache.Get(ctx, "nonexistent")
	require.NoError(t, err)
	assert.Nil(t, val)
}

func TestMemoryCache_Set_MultipleValues(t *testing.T) {
	cache := NewMemoryCache(1000, 5*time.Minute)
	ctx := context.Background()

	cache.Set(ctx, "key1", "value1", 5*time.Minute)
	cache.Set(ctx, "key2", 42, 5*time.Minute)
	cache.Set(ctx, "key3", []string{"a", "b", "c"}, 5*time.Minute)

	val1, _ := cache.Get(ctx, "key1")
	val2, _ := cache.Get(ctx, "key2")
	val3, _ := cache.Get(ctx, "key3")

	assert.Equal(t, "value1", val1)
	assert.Equal(t, 42, val2)
	assert.Equal(t, []string{"a", "b", "c"}, val3)
}

// ============ Expiration Tests ============

func TestMemoryCache_Expiration_TTLExpires(t *testing.T) {
	cache := NewMemoryCache(1000, 100*time.Millisecond)
	ctx := context.Background()

	cache.Set(ctx, "key1", "value1", 100*time.Millisecond)

	// Should exist immediately
	val, _ := cache.Get(ctx, "key1")
	assert.Equal(t, "value1", val)

	// Wait for expiration
	time.Sleep(150 * time.Millisecond)

	// Should be expired
	val, _ = cache.Get(ctx, "key1")
	assert.Nil(t, val)
}

func TestMemoryCache_Expiration_CustomTTL(t *testing.T) {
	cache := NewMemoryCache(1000, 5*time.Minute) // Default TTL
	ctx := context.Background()

	// Override with short TTL
	cache.Set(ctx, "key1", "value1", 50*time.Millisecond)

	val, _ := cache.Get(ctx, "key1")
	assert.Equal(t, "value1", val)

	time.Sleep(100 * time.Millisecond)

	val, _ = cache.Get(ctx, "key1")
	assert.Nil(t, val)
}

// ============ Delete Tests ============

func TestMemoryCache_Delete_RemovesEntry(t *testing.T) {
	cache := NewMemoryCache(1000, 5*time.Minute)
	ctx := context.Background()

	cache.Set(ctx, "key1", "value1", 5*time.Minute)

	err := cache.Delete(ctx, "key1")
	require.NoError(t, err)

	val, _ := cache.Get(ctx, "key1")
	assert.Nil(t, val)
}

func TestMemoryCache_Delete_NonExistent(t *testing.T) {
	cache := NewMemoryCache(1000, 5*time.Minute)
	ctx := context.Background()

	err := cache.Delete(ctx, "nonexistent")
	require.NoError(t, err) // Should not error
}

// ============ Clear Tests ============

func TestMemoryCache_Clear_RemovesAll(t *testing.T) {
	cache := NewMemoryCache(1000, 5*time.Minute)
	ctx := context.Background()

	cache.Set(ctx, "key1", "value1", 5*time.Minute)
	cache.Set(ctx, "key2", "value2", 5*time.Minute)
	cache.Set(ctx, "key3", "value3", 5*time.Minute)

	err := cache.Clear(ctx)
	require.NoError(t, err)

	val1, _ := cache.Get(ctx, "key1")
	val2, _ := cache.Get(ctx, "key2")
	val3, _ := cache.Get(ctx, "key3")

	assert.Nil(t, val1)
	assert.Nil(t, val2)
	assert.Nil(t, val3)
}

// ============ Eviction/LRU Tests ============

func TestMemoryCache_Eviction_EvictsOldestOnCapacityExceeded(t *testing.T) {
	cache := NewMemoryCache(3, 5*time.Minute) // Capacity of 3
	ctx := context.Background()

	cache.Set(ctx, "key1", "value1", 5*time.Minute)
	cache.Set(ctx, "key2", "value2", 5*time.Minute)
	cache.Set(ctx, "key3", "value3", 5*time.Minute)

	// Adding 4th should evict oldest (key1)
	cache.Set(ctx, "key4", "value4", 5*time.Minute)

	val1, _ := cache.Get(ctx, "key1")
	val4, _ := cache.Get(ctx, "key4")

	assert.Nil(t, val1)             // Evicted
	assert.Equal(t, "value4", val4) // New entry exists
}

func TestMemoryCache_LRU_EvictsLeastRecentlyUsed(t *testing.T) {
	cache := NewMemoryCache(3, 5*time.Minute)
	ctx := context.Background()

	cache.Set(ctx, "key1", "value1", 5*time.Minute)
	cache.Set(ctx, "key2", "value2", 5*time.Minute)
	cache.Set(ctx, "key3", "value3", 5*time.Minute)

	// Access key1 (makes it recently used)
	cache.Get(ctx, "key1")

	// Add 4th entry (should evict key2, not key1)
	cache.Set(ctx, "key4", "value4", 5*time.Minute)

	val1, _ := cache.Get(ctx, "key1")
	val2, _ := cache.Get(ctx, "key2")

	assert.Equal(t, "value1", val1) // Still exists (recently accessed)
	assert.Nil(t, val2)             // Evicted (least recently used)
}

func TestMemoryCache_LRU_AccessUpdatesOrder(t *testing.T) {
	cache := NewMemoryCache(2, 5*time.Minute)
	ctx := context.Background()

	cache.Set(ctx, "key1", "value1", 5*time.Minute)
	cache.Set(ctx, "key2", "value2", 5*time.Minute)

	// Access key1 (makes it most recent)
	cache.Get(ctx, "key1")

	// Add key3 (should evict key2)
	cache.Set(ctx, "key3", "value3", 5*time.Minute)

	val1, _ := cache.Get(ctx, "key1")
	val2, _ := cache.Get(ctx, "key2")
	val3, _ := cache.Get(ctx, "key3")

	assert.Equal(t, "value1", val1)
	assert.Nil(t, val2)
	assert.Equal(t, "value3", val3)
}

// ============ Stats Tests ============

func TestMemoryCache_Stats_ReturnsAccurate(t *testing.T) {
	cache := NewMemoryCache(1000, 5*time.Minute)
	ctx := context.Background()

	cache.Set(ctx, "key1", "value1", 5*time.Minute)
	cache.Get(ctx, "key1") // Hit
	cache.Get(ctx, "key2") // Miss

	stats := cache.Stats()

	assert.Equal(t, int64(1), stats.Hits)
	assert.Equal(t, int64(1), stats.Misses)
	assert.Equal(t, int64(1), stats.Size)
	assert.Greater(t, stats.HitRate, float64(49)) // ~50%
	assert.Less(t, stats.HitRate, float64(51))
}

func TestMemoryCache_Stats_HitRate(t *testing.T) {
	cache := NewMemoryCache(1000, 5*time.Minute)
	ctx := context.Background()

	cache.Set(ctx, "key1", "value1", 5*time.Minute)

	// 3 hits
	cache.Get(ctx, "key1")
	cache.Get(ctx, "key1")
	cache.Get(ctx, "key1")

	// 1 miss
	cache.Get(ctx, "nonexistent")

	stats := cache.Stats()
	expectedHitRate := float64(3) / float64(4) * 100
	assert.InDelta(t, expectedHitRate, stats.HitRate, 0.1)
}

func TestMemoryCache_Stats_Evictions(t *testing.T) {
	cache := NewMemoryCache(2, 5*time.Minute)
	ctx := context.Background()

	cache.Set(ctx, "key1", "value1", 5*time.Minute)
	cache.Set(ctx, "key2", "value2", 5*time.Minute)
	cache.Set(ctx, "key3", "value3", 5*time.Minute) // Evicts 1
	cache.Set(ctx, "key4", "value4", 5*time.Minute) // Evicts 1

	stats := cache.Stats()
	assert.Equal(t, int64(2), stats.Evictions)
}

func TestMemoryCache_Stats_CopySemantics(t *testing.T) {
	cache := NewMemoryCache(1000, 5*time.Minute)
	ctx := context.Background()

	cache.Set(ctx, "key1", "value1", 5*time.Minute)

	stats1 := cache.Stats()
	stats1.Hits = 999

	stats2 := cache.Stats()

	// Modifying stats1 should not affect stats2
	assert.NotEqual(t, stats1.Hits, stats2.Hits)
	assert.Equal(t, int64(0), stats2.Hits)
}

// ============ Context Tests ============

func TestMemoryCache_WithCancelledContext_Set(t *testing.T) {
	cache := NewMemoryCache(1000, 5*time.Minute)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	err := cache.Set(ctx, "key1", "value1", 5*time.Minute)
	assert.Error(t, err)
}

func TestMemoryCache_WithCancelledContext_Get(t *testing.T) {
	cache := NewMemoryCache(1000, 5*time.Minute)
	ctx := context.Background()

	cache.Set(ctx, "key1", "value1", 5*time.Minute)

	ctx2, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := cache.Get(ctx2, "key1")
	assert.Error(t, err)
}

// ============ Concurrency Tests ============

func TestMemoryCache_Concurrent_MultipleSets(t *testing.T) {
	cache := NewMemoryCache(1000, 5*time.Minute)
	ctx := context.Background()

	var wg sync.WaitGroup
	for i := 0; i < 100; i++ {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			cache.Set(ctx, fmt.Sprintf("key_%d", idx), fmt.Sprintf("value_%d", idx), 5*time.Minute)
		}(i)
	}

	wg.Wait()

	stats := cache.Stats()
	assert.Equal(t, int64(100), stats.Size)
}

func TestMemoryCache_Concurrent_ReadWrite(t *testing.T) {
	cache := NewMemoryCache(1000, 5*time.Minute)
	ctx := context.Background()

	cache.Set(ctx, "key1", "value1", 5*time.Minute)

	var wg sync.WaitGroup
	readResults := make(chan any, 50)

	// 50 concurrent reads
	for i := 0; i < 50; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			val, _ := cache.Get(ctx, "key1")
			readResults <- val
		}()
	}

	// 10 concurrent writes
	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			cache.Set(ctx, fmt.Sprintf("key_%d", idx), fmt.Sprintf("value_%d", idx), 5*time.Minute)
		}(i)
	}

	wg.Wait()
	close(readResults)

	readCount := 0
	for range readResults {
		readCount++
	}
	assert.Equal(t, 50, readCount)
}

func TestMemoryCache_Concurrent_DeleteAndGet(t *testing.T) {
	cache := NewMemoryCache(1000, 5*time.Minute)
	ctx := context.Background()

	cache.Set(ctx, "key1", "value1", 5*time.Minute)

	var wg sync.WaitGroup

	// Concurrent reads
	for i := 0; i < 50; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			cache.Get(ctx, "key1")
		}()
	}

	// Concurrent deletes
	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			time.Sleep(10 * time.Millisecond)
			cache.Delete(ctx, "key1")
		}()
	}

	wg.Wait()
}

func TestMemoryCache_RaceCondition_ConcurrentAccess(t *testing.T) {
	cache := NewMemoryCache(100, 5*time.Minute)
	ctx := context.Background()

	var wg sync.WaitGroup

	for i := 0; i < 200; i++ {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			key := fmt.Sprintf("key_%d", idx%20)

			switch idx % 4 {
			case 0:
				cache.Set(ctx, key, fmt.Sprintf("value_%d", idx), 5*time.Minute)
			case 1:
				cache.Get(ctx, key)
			case 2:
				cache.Delete(ctx, key)
			case 3:
				cache.Stats()
			}
		}(i)
	}

	wg.Wait()
}

// ============ Edge Cases ============

func TestMemoryCache_EmptyKey(t *testing.T) {
	cache := NewMemoryCache(1000, 5*time.Minute)
	ctx := context.Background()

	err := cache.Set(ctx, "", "value", 5*time.Minute)
	require.NoError(t, err)

	val, _ := cache.Get(ctx, "")
	assert.Equal(t, "value", val)
}

func TestMemoryCache_NilValue(t *testing.T) {
	cache := NewMemoryCache(1000, 5*time.Minute)
	ctx := context.Background()

	cache.Set(ctx, "key1", nil, 5*time.Minute)

	val, _ := cache.Get(ctx, "key1")
	assert.Nil(t, val)
}

func TestMemoryCache_LargeValue(t *testing.T) {
	cache := NewMemoryCache(1000, 5*time.Minute)
	ctx := context.Background()

	largeValue := make([]byte, 10*1024*1024) // 10MB
	cache.Set(ctx, "large", largeValue, 5*time.Minute)

	val, _ := cache.Get(ctx, "large")
	assert.Equal(t, largeValue, val)
}

func TestMemoryCache_ComplexTypes(t *testing.T) {
	cache := NewMemoryCache(1000, 5*time.Minute)
	ctx := context.Background()

	complexVal := map[string]any{
		"nested": map[string]any{
			"value": 42,
		},
		"list": []int{1, 2, 3},
	}

	cache.Set(ctx, "complex", complexVal, 5*time.Minute)

	val, _ := cache.Get(ctx, "complex")
	assert.Equal(t, complexVal, val)
}
