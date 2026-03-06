package cache

import (
	"context"
	"sync"
	"testing"
	"time"

	"github.com/abhipray-cpu/morpheus/pkg/adapter/cache/memory"
	multilevel "github.com/abhipray-cpu/morpheus/pkg/adapter/cache/multi_level"
)

// BenchmarkL1CacheHit_Latency benchmarks L1 cache hit latency
// Target: <1µs per operation
func BenchmarkL1CacheHit_Latency(b *testing.B) {
	ctx := context.Background()

	// Setup: L1 with pre-populated key
	l1 := memory.NewMemoryCache(100, 5*time.Minute)
	l2 := memory.NewMemoryCache(1000, 5*time.Minute)
	ml := multilevel.NewMultiLevelCacheWithTTL(l1, l2, 5*time.Minute, 5*time.Minute, 5*time.Minute)

	// Pre-populate L1
	key := "bench-l1-hit"
	value := "bench-value"
	_ = ml.Set(ctx, key, value, 5*time.Minute)

	b.ResetTimer()
	b.ReportAllocs()

	for i := 0; i < b.N; i++ {
		_, _ = ml.Get(ctx, key)
	}
}

// BenchmarkL2CacheHit_Latency benchmarks L2 cache hit latency
// Target: <5ms per operation
func BenchmarkL2CacheHit_Latency(b *testing.B) {
	ctx := context.Background()

	// Setup: L2 with pre-populated key, L1 empty
	l1 := memory.NewMemoryCache(100, 5*time.Minute)
	l2 := memory.NewMemoryCache(1000, 5*time.Minute)
	ml := multilevel.NewMultiLevelCacheWithTTL(l1, l2, 5*time.Minute, 5*time.Minute, 5*time.Minute)

	// Add to L2 only
	key := "bench-l2-hit"
	value := "bench-value"
	_ = l2.Set(ctx, key, value, 5*time.Minute)

	// Clear L1 to force L2 hit
	_ = l1.Clear(ctx)

	b.ResetTimer()
	b.ReportAllocs()

	for i := 0; i < b.N; i++ {
		_, _ = ml.Get(ctx, key)
	}
}

// BenchmarkCacheMissAndPopulate_Latency benchmarks full cache miss + populate cycle
// Target: <10ms per operation
func BenchmarkCacheMissAndPopulate_Latency(b *testing.B) {
	ctx := context.Background()

	// Setup: Empty cache
	l1 := memory.NewMemoryCache(100, 5*time.Minute)
	l2 := memory.NewMemoryCache(1000, 5*time.Minute)
	ml := multilevel.NewMultiLevelCacheWithTTL(l1, l2, 5*time.Minute, 5*time.Minute, 5*time.Minute)

	b.ResetTimer()
	b.ReportAllocs()

	for i := 0; i < b.N; i++ {
		key := "bench-miss-" + string(rune(i%100))
		value := "bench-value-" + string(rune(i%100))

		// Clear to simulate miss
		_ = ml.Delete(ctx, key)

		// Now populate
		_ = ml.Set(ctx, key, value, 5*time.Minute)

		// Get to trigger potential promotion
		_, _ = ml.Get(ctx, key)
	}
}

// BenchmarkConcurrentAccess_1000Goroutines benchmarks concurrent access performance
// Target: <100ms total for 1000 goroutines
func BenchmarkConcurrentAccess_1000Goroutines(b *testing.B) {
	ctx := context.Background()

	// Setup
	l1 := memory.NewMemoryCache(100, 5*time.Minute)
	l2 := memory.NewMemoryCache(1000, 5*time.Minute)
	ml := multilevel.NewMultiLevelCacheWithTTL(l1, l2, 5*time.Minute, 5*time.Minute, 5*time.Minute)

	// Pre-populate with 100 keys
	for i := 0; i < 100; i++ {
		key := "concurrent-key-" + string(rune(i))
		value := "concurrent-value-" + string(rune(i))
		_ = ml.Set(ctx, key, value, 5*time.Minute)
	}

	b.ResetTimer()
	b.ReportAllocs()

	for run := 0; run < b.N; run++ {
		const numGoroutines = 1000
		var wg sync.WaitGroup

		for g := 0; g < numGoroutines; g++ {
			wg.Add(1)
			go func(goroutineID int) {
				defer wg.Done()

				// Perform Get on random key
				keyIndex := goroutineID % 100
				key := "concurrent-key-" + string(rune(keyIndex))
				_, _ = ml.Get(ctx, key)
			}(g)
		}

		wg.Wait()
	}
}

// BenchmarkSetOperation_Throughput benchmarks Set operation throughput
func BenchmarkSetOperation_Throughput(b *testing.B) {
	ctx := context.Background()

	// Setup
	l1 := memory.NewMemoryCache(100, 5*time.Minute)
	l2 := memory.NewMemoryCache(1000, 5*time.Minute)
	ml := multilevel.NewMultiLevelCacheWithTTL(l1, l2, 5*time.Minute, 5*time.Minute, 5*time.Minute)

	b.ResetTimer()
	b.ReportAllocs()

	for i := 0; i < b.N; i++ {
		key := "set-bench-" + string(rune(i%100))
		value := "value-" + string(rune(i))
		_ = ml.Set(ctx, key, value, 5*time.Minute)
	}
}
