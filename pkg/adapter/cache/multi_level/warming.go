package multilevel

import (
	"context"
	"time"
)

// CacheWarmer pre-populates the cache with data at startup.
type CacheWarmer struct {
	cache *MultiLevelCache
}

// NewCacheWarmer creates a new cache warmer.
func NewCacheWarmer(cache *MultiLevelCache) *CacheWarmer {
	return &CacheWarmer{
		cache: cache,
	}
}

// Warmup pre-populates the cache with the given data.
// Uses default TTL of 1 hour.
func (cw *CacheWarmer) Warmup(ctx context.Context, data map[string]any) error {
	return cw.WarmupWithTTL(ctx, data, 1*time.Hour)
}

// WarmupWithTTL pre-populates the cache with the given data and custom TTL.
func (cw *CacheWarmer) WarmupWithTTL(ctx context.Context, data map[string]any, ttl time.Duration) error {
	for key, value := range data {
		// Set in both L1 and L2 for immediate availability
		err := cw.cache.Set(ctx, key, value, ttl)
		if err != nil {
			return err
		}
	}

	return nil
}

// WarmupByKeys pre-populates cache with keys from a slice.
// Useful for warming up specific frequently-accessed keys.
func (cw *CacheWarmer) WarmupByKeys(ctx context.Context, keys []string, valueFn func(string) any) error {
	for _, key := range keys {
		value := valueFn(key)
		err := cw.cache.Set(ctx, key, value, 1*time.Hour)
		if err != nil {
			return err
		}
	}

	return nil
}
