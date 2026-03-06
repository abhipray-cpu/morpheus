// pkg/domain/port/cache_port.go
package port

import (
	"context"
	"time"
)

// CachePort defines caching interface for transformation results
type CachePort interface {
	// Get retrieves a cached value
	Get(ctx context.Context, key string) (any, error)

	// Set stores a value with TTL
	Set(ctx context.Context, key string, value any, ttl time.Duration) error

	// Delete removes a cached value
	Delete(ctx context.Context, key string) error

	// Clear removes all cached values
	Clear(ctx context.Context) error

	// Stats returns cache statistics
	Stats() *CacheStats
}

// CacheStats holds cache metrics
type CacheStats struct {
	Hits      int64
	Misses    int64
	Evictions int64
	Size      int64
	HitRate   float64
}
