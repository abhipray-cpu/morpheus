package memory

import (
	"context"
	"sync"
	"time"

	"github.com/abhipray-cpu/morpheus/pkg/domain/port"
)

// cacheEntry represents a single cached item
type cacheEntry struct {
	key       string
	value     any
	expiresAt time.Time
	lastUsed  time.Time
}

// MemoryCache implements port.CachePort with LRU eviction
type MemoryCache struct {
	entries   map[string]*cacheEntry
	mu        sync.RWMutex
	maxSize   int
	ttl       time.Duration
	lruOrder  []*cacheEntry
	hits      int64
	misses    int64
	evictions int64
}

// NewMemoryCache creates a new in-memory cache with LRU eviction
func NewMemoryCache(maxSize int, ttl time.Duration) *MemoryCache {
	if ttl == 0 {
		ttl = 5 * time.Minute // Default TTL
	}

	return &MemoryCache{
		entries:  make(map[string]*cacheEntry),
		maxSize:  maxSize,
		ttl:      ttl,
		lruOrder: make([]*cacheEntry, 0, maxSize),
	}
}

// Get retrieves a value from cache
func (mc *MemoryCache) Get(ctx context.Context, key string) (any, error) {
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	default:
	}

	mc.mu.Lock()
	defer mc.mu.Unlock()

	entry, exists := mc.entries[key]
	if !exists {
		mc.misses++
		return nil, nil
	}

	// Check if expired
	if time.Now().After(entry.expiresAt) {
		delete(mc.entries, key)
		mc.removeLRUEntry(entry)
		mc.misses++
		return nil, nil
	}

	// Update last used time and move to end (most recently used)
	entry.lastUsed = time.Now()
	mc.updateLRUOrder(entry)
	mc.hits++

	return entry.value, nil
}

// Set stores a value in cache
func (mc *MemoryCache) Set(ctx context.Context, key string, value any, ttl time.Duration) error {
	select {
	case <-ctx.Done():
		return ctx.Err()
	default:
	}

	mc.mu.Lock()
	defer mc.mu.Unlock()

	now := time.Now()

	// Check if key already exists
	if existing, exists := mc.entries[key]; exists {
		// Update existing entry
		existing.value = value
		existing.expiresAt = now.Add(ttl)
		existing.lastUsed = now
		mc.updateLRUOrder(existing)
		return nil
	}

	// Check capacity and evict if needed
	if mc.maxSize > 0 && len(mc.entries) >= mc.maxSize {
		mc.evictLRU()
	}

	// Create new entry
	entry := &cacheEntry{
		key:       key,
		value:     value,
		expiresAt: now.Add(ttl),
		lastUsed:  now,
	}

	mc.entries[key] = entry
	mc.lruOrder = append(mc.lruOrder, entry)

	return nil
}

// Delete removes a key from cache
func (mc *MemoryCache) Delete(ctx context.Context, key string) error {
	select {
	case <-ctx.Done():
		return ctx.Err()
	default:
	}

	mc.mu.Lock()
	defer mc.mu.Unlock()

	if entry, exists := mc.entries[key]; exists {
		delete(mc.entries, key)
		mc.removeLRUEntry(entry)
	}

	return nil
}

// Clear removes all entries from cache
func (mc *MemoryCache) Clear(ctx context.Context) error {
	select {
	case <-ctx.Done():
		return ctx.Err()
	default:
	}

	mc.mu.Lock()
	defer mc.mu.Unlock()

	mc.entries = make(map[string]*cacheEntry)
	mc.lruOrder = make([]*cacheEntry, 0, mc.maxSize)
	mc.hits = 0
	mc.misses = 0
	mc.evictions = 0

	return nil
}

// Stats returns cache statistics
func (mc *MemoryCache) Stats() *port.CacheStats {
	mc.mu.RLock()
	defer mc.mu.RUnlock()

	total := mc.hits + mc.misses
	hitRate := float64(0)
	if total > 0 {
		hitRate = float64(mc.hits) / float64(total) * 100
	}

	return &port.CacheStats{
		Hits:      mc.hits,
		Misses:    mc.misses,
		Evictions: mc.evictions,
		Size:      int64(len(mc.entries)),
		HitRate:   hitRate,
	}
}

// Helper methods

func (mc *MemoryCache) evictLRU() {
	if len(mc.lruOrder) == 0 {
		return
	}

	// Evict least recently used (first in order)
	lruEntry := mc.lruOrder[0]
	delete(mc.entries, lruEntry.key)
	mc.lruOrder = mc.lruOrder[1:]
	mc.evictions++
}

func (mc *MemoryCache) updateLRUOrder(entry *cacheEntry) {
	// Remove entry from current position
	for i, e := range mc.lruOrder {
		if e == entry {
			mc.lruOrder = append(mc.lruOrder[:i], mc.lruOrder[i+1:]...)
			break
		}
	}

	// Append to end (most recently used)
	mc.lruOrder = append(mc.lruOrder, entry)
}

func (mc *MemoryCache) removeLRUEntry(entry *cacheEntry) {
	for i, e := range mc.lruOrder {
		if e == entry {
			mc.lruOrder = append(mc.lruOrder[:i], mc.lruOrder[i+1:]...)
			break
		}
	}
}
