package redis

import (
	"context"
	"encoding/json"
	"fmt"
	"sync"
	"time"

	"github.com/abhipray-cpu/morpheus/pkg/domain/port"
	"github.com/redis/go-redis/v9"
)

// RedisCache implements port.CachePort using Redis as L2 cache.
//
// RedisCache accepts redis.UniversalClient, which means it works transparently with:
//   - redis.NewClient() — standalone Redis
//   - redis.NewClusterClient() — Redis Cluster
//   - redis.NewFailoverClient() — Redis Sentinel
//   - redis.NewUniversalClient() — auto-detection based on config
type RedisCache struct {
	client     redis.UniversalClient
	keyPrefix  string
	defaultTTL time.Duration
	statsLock  sync.Mutex
	hits       int64
	misses     int64
}

// NewRedisCache creates a new Redis-backed L2 cache from a single Redis address.
// For Redis Cluster or Sentinel, use NewRedisCacheFromClient instead.
func NewRedisCache(addr string, defaultTTL time.Duration) (*RedisCache, error) {
	if defaultTTL == 0 {
		defaultTTL = 5 * time.Minute
	}

	client := redis.NewClient(&redis.Options{
		Addr:     addr,
		DB:       0,
		PoolSize: 10,
	})

	return NewRedisCacheFromClient(client, defaultTTL)
}

// NewRedisCacheFromClient creates a new Redis-backed L2 cache from any redis.UniversalClient.
// This supports standalone Redis, Redis Cluster, and Redis Sentinel:
//
//	// Standalone
//	client := redis.NewClient(&redis.Options{Addr: "localhost:6379"})
//	cache, err := redis.NewRedisCacheFromClient(client, 5*time.Minute)
//
//	// Cluster
//	client := redis.NewClusterClient(&redis.ClusterOptions{
//	    Addrs: []string{":7000", ":7001", ":7002"},
//	})
//	cache, err := redis.NewRedisCacheFromClient(client, 5*time.Minute)
//
//	// Sentinel
//	client := redis.NewFailoverClient(&redis.FailoverOptions{
//	    MasterName:    "mymaster",
//	    SentinelAddrs: []string{":26379"},
//	})
//	cache, err := redis.NewRedisCacheFromClient(client, 5*time.Minute)
//
//	// Universal (auto-detect based on config)
//	client := redis.NewUniversalClient(&redis.UniversalOptions{
//	    Addrs: []string{":7000", ":7001", ":7002"},
//	})
//	cache, err := redis.NewRedisCacheFromClient(client, 5*time.Minute)
func NewRedisCacheFromClient(client redis.UniversalClient, defaultTTL time.Duration) (*RedisCache, error) {
	if client == nil {
		return nil, fmt.Errorf("redis client is required")
	}

	if defaultTTL == 0 {
		defaultTTL = 5 * time.Minute
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := client.Ping(ctx).Err(); err != nil {
		return nil, err
	}

	return &RedisCache{
		client:     client,
		keyPrefix:  "morpheus:cache:",
		defaultTTL: defaultTTL,
	}, nil
}

// Get retrieves a value from Redis cache - implements port.CachePort
func (rc *RedisCache) Get(ctx context.Context, key string) (any, error) {
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	default:
	}

	fullKey := rc.keyPrefix + key

	result, err := rc.client.Get(ctx, fullKey).Result()
	if err == redis.Nil {
		rc.statsLock.Lock()
		rc.misses++
		rc.statsLock.Unlock()
		return nil, nil
	}
	if err != nil {
		rc.statsLock.Lock()
		rc.misses++
		rc.statsLock.Unlock()
		return nil, err
	}

	var value any
	err = json.Unmarshal([]byte(result), &value)
	if err != nil {
		value = result
	}

	rc.statsLock.Lock()
	rc.hits++
	rc.statsLock.Unlock()

	return value, nil
}

// Set stores a value in Redis cache - implements port.CachePort
func (rc *RedisCache) Set(ctx context.Context, key string, value any, ttl time.Duration) error {
	select {
	case <-ctx.Done():
		return ctx.Err()
	default:
	}

	if ttl == 0 {
		ttl = rc.defaultTTL
	}

	fullKey := rc.keyPrefix + key

	var serialized string
	switch v := value.(type) {
	case string:
		serialized = v
	default:
		data, err := json.Marshal(value)
		if err != nil {
			return err
		}
		serialized = string(data)
	}

	return rc.client.Set(ctx, fullKey, serialized, ttl).Err()
}

// Delete removes a key from Redis cache - implements port.CachePort
func (rc *RedisCache) Delete(ctx context.Context, key string) error {
	select {
	case <-ctx.Done():
		return ctx.Err()
	default:
	}

	fullKey := rc.keyPrefix + key
	return rc.client.Del(ctx, fullKey).Err()
}

// Clear removes all cache keys - implements port.CachePort
func (rc *RedisCache) Clear(ctx context.Context) error {
	select {
	case <-ctx.Done():
		return ctx.Err()
	default:
	}

	pattern := rc.keyPrefix + "*"
	iter := rc.client.Scan(ctx, 0, pattern, 0).Iterator()

	for iter.Next(ctx) {
		key := iter.Val()
		err := rc.client.Del(ctx, key).Err()
		if err != nil {
			return err
		}
	}

	return iter.Err()
}

// Stats returns cache statistics - implements port.CachePort
func (rc *RedisCache) Stats() *port.CacheStats {
	rc.statsLock.Lock()
	defer rc.statsLock.Unlock()

	hits := rc.hits
	misses := rc.misses

	hitRate := 0.0
	if hits+misses > 0 {
		hitRate = float64(hits) / float64(hits+misses)
	}

	return &port.CacheStats{
		Hits:    hits,
		Misses:  misses,
		HitRate: hitRate,
		Size:    0,
	}
}

// Close closes the Redis connection
func (rc *RedisCache) Close() error {
	return rc.client.Close()
}
