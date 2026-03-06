package multilevel

import (
	"context"
	"sync"
	"time"

	"github.com/abhipray-cpu/morpheus/pkg/domain/port"
)

// MultiLevelCache implements port.CachePort using L1 + L2 caching strategy
type MultiLevelCache struct {
	l1           port.CachePort
	l2           port.CachePort
	statsLock    sync.Mutex
	promotions   int64
	stampedeKeys map[string]*sync.Mutex
	stampedeLock sync.Mutex
	l1TTL        time.Duration // TTL for L1 cache
	l2TTL        time.Duration // TTL for L2 cache
	promotionTTL time.Duration // TTL for promoted items (L2->L1)
}

// NewMultiLevelCache creates a coordinated L1+L2 cache
func NewMultiLevelCache(l1, l2 port.CachePort) *MultiLevelCache {
	return &MultiLevelCache{
		l1:           l1,
		l2:           l2,
		stampedeKeys: make(map[string]*sync.Mutex),
		l1TTL:        5 * time.Minute, // Default L1 TTL
		l2TTL:        5 * time.Minute, // Default L2 TTL
		promotionTTL: 5 * time.Minute, // Default promotion TTL
	}
}

// NewMultiLevelCacheWithTTL creates a coordinated L1+L2 cache with custom TTLs
func NewMultiLevelCacheWithTTL(l1, l2 port.CachePort, l1TTL, l2TTL, promotionTTL time.Duration) *MultiLevelCache {
	if l1TTL == 0 {
		l1TTL = 5 * time.Minute
	}
	if l2TTL == 0 {
		l2TTL = 5 * time.Minute
	}
	if promotionTTL == 0 {
		promotionTTL = 5 * time.Minute
	}

	return &MultiLevelCache{
		l1:           l1,
		l2:           l2,
		stampedeKeys: make(map[string]*sync.Mutex),
		l1TTL:        l1TTL,
		l2TTL:        l2TTL,
		promotionTTL: promotionTTL,
	}
}

// Get retrieves a value with L1->L2 fallback and promotion
func (mlc *MultiLevelCache) Get(ctx context.Context, key string) (any, error) {
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	default:
	}

	// Try L1 first (fast path)
	val, err := mlc.l1.Get(ctx, key)
	if err != nil {
		return nil, err
	}
	if val != nil {
		return val, nil
	}

	// L1 miss - get per-key mutex for stampede protection
	keyMutex := mlc.getOrCreateKeyMutex(key)
	keyMutex.Lock()
	defer keyMutex.Unlock()

	// Check L1 again (another goroutine might have promoted it)
	val, err = mlc.l1.Get(ctx, key)
	if err != nil {
		return nil, err
	}
	if val != nil {
		return val, nil
	}

	// Try L2
	val, err = mlc.l2.Get(ctx, key)
	if err != nil {
		return nil, err
	}
	if val == nil {
		return nil, nil
	}

	// L2 hit - promote to L1 (async)
	mlc.promoteToL1(key, val)

	return val, nil
}

// Set stores a value in both L1 and L2
func (mlc *MultiLevelCache) Set(ctx context.Context, key string, value any, ttl time.Duration) error {
	select {
	case <-ctx.Done():
		return ctx.Err()
	default:
	}

	errL1 := mlc.l1.Set(ctx, key, value, ttl)
	errL2 := mlc.l2.Set(ctx, key, value, ttl)

	if errL2 != nil {
		return errL2
	}
	return errL1
}

// Delete removes from both L1 and L2
func (mlc *MultiLevelCache) Delete(ctx context.Context, key string) error {
	select {
	case <-ctx.Done():
		return ctx.Err()
	default:
	}

	errL1 := mlc.l1.Delete(ctx, key)
	errL2 := mlc.l2.Delete(ctx, key)

	if errL2 != nil {
		return errL2
	}
	return errL1
}

// Clear removes from both L1 and L2
func (mlc *MultiLevelCache) Clear(ctx context.Context) error {
	select {
	case <-ctx.Done():
		return ctx.Err()
	default:
	}

	errL1 := mlc.l1.Clear(ctx)
	errL2 := mlc.l2.Clear(ctx)

	mlc.stampedeLock.Lock()
	mlc.stampedeKeys = make(map[string]*sync.Mutex)
	mlc.stampedeLock.Unlock()

	if errL2 != nil {
		return errL2
	}
	return errL1
}

// Stats aggregates statistics from both levels
func (mlc *MultiLevelCache) Stats() *port.CacheStats {
	l1Stats := mlc.l1.Stats()
	l2Stats := mlc.l2.Stats()

	totalHits := l1Stats.Hits + l2Stats.Hits
	totalMisses := l1Stats.Misses + l2Stats.Misses
	totalEvictions := l1Stats.Evictions + l2Stats.Evictions

	hitRate := 0.0
	if totalHits+totalMisses > 0 {
		hitRate = float64(totalHits) / float64(totalHits+totalMisses)
	}

	return &port.CacheStats{
		Hits:      totalHits,
		Misses:    totalMisses,
		Evictions: totalEvictions,
		Size:      l1Stats.Size + l2Stats.Size,
		HitRate:   hitRate,
	}
}

// getOrCreateKeyMutex returns or creates a per-key mutex for stampede protection
func (mlc *MultiLevelCache) getOrCreateKeyMutex(key string) *sync.Mutex {
	mlc.stampedeLock.Lock()
	defer mlc.stampedeLock.Unlock()

	if mu, exists := mlc.stampedeKeys[key]; exists {
		return mu
	}

	mu := &sync.Mutex{}
	mlc.stampedeKeys[key] = mu
	return mu
}

// GetPromotionCount returns number of L2->L1 promotions
func (mlc *MultiLevelCache) GetPromotionCount() int64 {
	mlc.statsLock.Lock()
	defer mlc.statsLock.Unlock()
	return mlc.promotions
}

// SetPromotionTTL updates the TTL for promoted items
func (mlc *MultiLevelCache) SetPromotionTTL(ttl time.Duration) {
	if ttl > 0 {
		mlc.promotionTTL = ttl
	}
}

// GetPromotionTTL returns the current promotion TTL
func (mlc *MultiLevelCache) GetPromotionTTL() time.Duration {
	return mlc.promotionTTL
}
