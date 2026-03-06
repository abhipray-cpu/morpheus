package multilevel

import (
	"sync"
	"time"
)

// TTLManager manages time-to-live for cache entries.
type TTLManager struct {
	mu      sync.RWMutex
	entries map[string]time.Time
}

// NewTTLManager creates a new TTL manager.
func NewTTLManager() *TTLManager {
	return &TTLManager{
		entries: make(map[string]time.Time),
	}
}

// Set sets the TTL for a key. The key will expire after the specified duration.
func (tm *TTLManager) Set(key string, ttl time.Duration) {
	tm.mu.Lock()
	defer tm.mu.Unlock()

	tm.entries[key] = time.Now().Add(ttl)
}

// IsExpired checks if a key has expired.
// Returns true if the key has expired or doesn't exist.
func (tm *TTLManager) IsExpired(key string) bool {
	tm.mu.RLock()
	defer tm.mu.RUnlock()

	expiry, exists := tm.entries[key]
	if !exists {
		return true
	}

	return time.Now().After(expiry)
}

// GetRemaining returns the remaining TTL for a key.
// Returns 0 if the key has expired or doesn't exist.
func (tm *TTLManager) GetRemaining(key string) time.Duration {
	tm.mu.RLock()
	defer tm.mu.RUnlock()

	expiry, exists := tm.entries[key]
	if !exists {
		return 0
	}

	remaining := time.Until(expiry)
	if remaining < 0 {
		return 0
	}

	return remaining
}

// Delete removes a key from TTL tracking.
func (tm *TTLManager) Delete(key string) {
	tm.mu.Lock()
	defer tm.mu.Unlock()

	delete(tm.entries, key)
}

// CleanupExpired removes all expired entries from the TTL manager.
// Returns the number of entries cleaned up.
func (tm *TTLManager) CleanupExpired() int {
	tm.mu.Lock()
	defer tm.mu.Unlock()

	now := time.Now()
	count := 0

	for key, expiry := range tm.entries {
		if now.After(expiry) {
			delete(tm.entries, key)
			count++
		}
	}

	return count
}
