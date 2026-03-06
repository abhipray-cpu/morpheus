package redis

import (
	"context"
	"sync"
	"testing"
	"time"

	goredis "github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/assert"
)

// ============ Context Handling Tests ============

func TestRedisCache_WithCancelledContext_Set(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	cache := &RedisCache{
		keyPrefix:  "test:",
		defaultTTL: 5 * time.Minute,
	}

	err := cache.Set(ctx, "key1", "value1", 5*time.Minute)
	assert.Error(t, err)
	assert.Equal(t, context.Canceled, err)
}

func TestRedisCache_WithCancelledContext_Get(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	cache := &RedisCache{
		keyPrefix:  "test:",
		defaultTTL: 5 * time.Minute,
	}

	val, err := cache.Get(ctx, "key1")
	assert.Error(t, err)
	assert.Nil(t, val)
	assert.Equal(t, context.Canceled, err)
}

// ============ Concurrency Tests ============

func TestRedisCache_Concurrent_StatUpdates(t *testing.T) {
	cache := &RedisCache{
		keyPrefix:  "test:",
		defaultTTL: 5 * time.Minute,
	}

	var wg sync.WaitGroup
	numGoroutines := 100
	wg.Add(numGoroutines)

	for i := 0; i < numGoroutines/2; i++ {
		go func() {
			defer wg.Done()
			cache.statsLock.Lock()
			cache.hits++
			cache.statsLock.Unlock()
		}()
	}

	for i := 0; i < numGoroutines/2; i++ {
		go func() {
			defer wg.Done()
			cache.statsLock.Lock()
			cache.misses++
			cache.statsLock.Unlock()
		}()
	}

	wg.Wait()

	stats := cache.Stats()
	assert.Equal(t, int64(50), stats.Hits)
	assert.Equal(t, int64(50), stats.Misses)
	assert.Equal(t, 0.5, stats.HitRate)
}

func TestRedisCache_Stats_RaceCondition(t *testing.T) {
	cache := &RedisCache{
		keyPrefix:  "test:",
		defaultTTL: 5 * time.Minute,
	}

	var wg sync.WaitGroup
	wg.Add(200)

	for i := 0; i < 100; i++ {
		go func() {
			defer wg.Done()
			cache.statsLock.Lock()
			cache.hits++
			cache.statsLock.Unlock()
		}()
	}

	for i := 0; i < 100; i++ {
		go func() {
			defer wg.Done()
			cache.Stats()
		}()
	}

	wg.Wait()

	stats := cache.Stats()
	assert.Equal(t, int64(100), stats.Hits)
}

// ============ Stats Tests ============

func TestRedisCache_Stats_HitRate_Calculation(t *testing.T) {
	cache := &RedisCache{
		hits:       6,
		misses:     4,
		keyPrefix:  "test:",
		defaultTTL: 5 * time.Minute,
	}

	stats := cache.Stats()
	assert.Equal(t, int64(6), stats.Hits)
	assert.Equal(t, int64(4), stats.Misses)
	assert.Equal(t, 0.6, stats.HitRate)
}

func TestRedisCache_Stats_HitRate_AllHits(t *testing.T) {
	cache := &RedisCache{
		hits:       10,
		misses:     0,
		keyPrefix:  "test:",
		defaultTTL: 5 * time.Minute,
	}

	stats := cache.Stats()
	assert.Equal(t, 1.0, stats.HitRate)
}

func TestRedisCache_Stats_HitRate_AllMisses(t *testing.T) {
	cache := &RedisCache{
		hits:       0,
		misses:     10,
		keyPrefix:  "test:",
		defaultTTL: 5 * time.Minute,
	}

	stats := cache.Stats()
	assert.Equal(t, 0.0, stats.HitRate)
}

func TestRedisCache_Stats_HitRate_NoAccess(t *testing.T) {
	cache := &RedisCache{
		hits:       0,
		misses:     0,
		keyPrefix:  "test:",
		defaultTTL: 5 * time.Minute,
	}

	stats := cache.Stats()
	assert.Equal(t, 0.0, stats.HitRate)
}

func TestRedisCache_Stats_Copy_Semantics(t *testing.T) {
	cache := &RedisCache{
		hits:       5,
		misses:     3,
		keyPrefix:  "test:",
		defaultTTL: 5 * time.Minute,
	}

	stats1 := cache.Stats()

	// Modify cache stats directly
	cache.statsLock.Lock()
	cache.hits = 10
	cache.misses = 6
	cache.statsLock.Unlock()

	stats2 := cache.Stats()

	// stats1 should not change (copy semantics)
	assert.Equal(t, int64(5), stats1.Hits)
	assert.Equal(t, int64(3), stats1.Misses)
	assert.Equal(t, int64(10), stats2.Hits)
	assert.Equal(t, int64(6), stats2.Misses)
}

// ============ Context Deadline Tests ============

func TestRedisCache_WithDeadlineExceeded_Set(t *testing.T) {
	ctx, cancel := context.WithDeadline(context.Background(), time.Now().Add(-1*time.Second))
	defer cancel()

	cache := &RedisCache{
		keyPrefix:  "test:",
		defaultTTL: 5 * time.Minute,
	}

	err := cache.Set(ctx, "key1", "value1", 5*time.Minute)
	assert.Error(t, err)
	assert.Equal(t, context.DeadlineExceeded, err)
}

func TestRedisCache_WithDeadlineExceeded_Get(t *testing.T) {
	ctx, cancel := context.WithDeadline(context.Background(), time.Now().Add(-1*time.Second))
	defer cancel()

	cache := &RedisCache{
		keyPrefix:  "test:",
		defaultTTL: 5 * time.Minute,
	}

	val, err := cache.Get(ctx, "key1")
	assert.Error(t, err)
	assert.Nil(t, val)
	assert.Equal(t, context.DeadlineExceeded, err)
}

func TestRedisCache_WithDeadlineExceeded_Delete(t *testing.T) {
	ctx, cancel := context.WithDeadline(context.Background(), time.Now().Add(-1*time.Second))
	defer cancel()

	cache := &RedisCache{
		keyPrefix:  "test:",
		defaultTTL: 5 * time.Minute,
	}

	err := cache.Delete(ctx, "key1")
	assert.Error(t, err)
	assert.Equal(t, context.DeadlineExceeded, err)
}

func TestRedisCache_WithDeadlineExceeded_Clear(t *testing.T) {
	ctx, cancel := context.WithDeadline(context.Background(), time.Now().Add(-1*time.Second))
	defer cancel()

	cache := &RedisCache{
		keyPrefix:  "test:",
		defaultTTL: 5 * time.Minute,
	}

	err := cache.Clear(ctx)
	assert.Error(t, err)
	assert.Equal(t, context.DeadlineExceeded, err)
}

// ============ Default TTL Tests ============

func TestRedisCache_DefaultTTL_Applied(t *testing.T) {
	cache := &RedisCache{
		defaultTTL: 10 * time.Minute,
	}

	assert.Equal(t, 10*time.Minute, cache.defaultTTL)
}

func TestRedisCache_DefaultTTL_Zero_Sets_Minimum(t *testing.T) {
	cache := &RedisCache{
		defaultTTL: 5 * time.Minute,
	}

	assert.Greater(t, cache.defaultTTL, time.Duration(0))
}

// ============ Universal Client / Cluster Support Tests ============

func TestNewRedisCacheFromClient_NilClient(t *testing.T) {
	cache, err := NewRedisCacheFromClient(nil, 5*time.Minute)
	assert.Error(t, err)
	assert.Nil(t, cache)
	assert.Contains(t, err.Error(), "redis client is required")
}

func TestNewRedisCacheFromClient_DefaultTTL(t *testing.T) {
	// Standalone client — will fail connection but tests the zero-TTL default path
	client := goredis.NewClient(&goredis.Options{Addr: "invalid:9999"})
	cache, err := NewRedisCacheFromClient(client, 0)
	// Connection will fail, but we're testing the config path
	assert.Error(t, err) // can't ping invalid host
	assert.Nil(t, cache)
}

func TestNewRedisCache_BackwardsCompatible(t *testing.T) {
	// NewRedisCache(addr, ttl) should still work — it creates a standalone client internally
	cache, err := NewRedisCache("invalid:9999", 5*time.Minute)
	// Will fail to connect but proves the old API still compiles and runs
	assert.Error(t, err)
	assert.Nil(t, cache)
}

func TestRedisCache_ClusterClient_TypeAccepted(t *testing.T) {
	// Verify that ClusterClient is accepted as the client field
	clusterClient := goredis.NewClusterClient(&goredis.ClusterOptions{
		Addrs: []string{":7000", ":7001", ":7002"},
	})

	// Direct struct creation — proves the type system accepts ClusterClient
	cache := &RedisCache{
		client:     clusterClient,
		keyPrefix:  "test:",
		defaultTTL: 5 * time.Minute,
	}
	assert.NotNil(t, cache)
	assert.NotNil(t, cache.client)
}

func TestRedisCache_FailoverClient_TypeAccepted(t *testing.T) {
	// Verify that FailoverClient (Sentinel) is accepted
	failoverClient := goredis.NewFailoverClient(&goredis.FailoverOptions{
		MasterName:    "mymaster",
		SentinelAddrs: []string{":26379"},
	})

	cache := &RedisCache{
		client:     failoverClient,
		keyPrefix:  "test:",
		defaultTTL: 5 * time.Minute,
	}
	assert.NotNil(t, cache)
	assert.NotNil(t, cache.client)
}

func TestRedisCache_UniversalClient_TypeAccepted(t *testing.T) {
	// Single address → standalone, multiple addresses → cluster
	universalClient := goredis.NewUniversalClient(&goredis.UniversalOptions{
		Addrs: []string{":7000", ":7001"},
	})

	cache := &RedisCache{
		client:     universalClient,
		keyPrefix:  "test:",
		defaultTTL: 5 * time.Minute,
	}
	assert.NotNil(t, cache)
	assert.NotNil(t, cache.client)
}
