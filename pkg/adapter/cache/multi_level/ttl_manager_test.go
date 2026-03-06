package multilevel

import (
	"testing"
	"time"
)

func TestTTLManager_SetAndGet(t *testing.T) {
	tm := NewTTLManager()

	key := "key1"
	ttl := 100 * time.Millisecond

	tm.Set(key, ttl)

	remaining := tm.GetRemaining(key)
	if remaining <= 0 || remaining > ttl {
		t.Errorf("expected remaining TTL between 0 and %v, got %v", ttl, remaining)
	}
}

func TestTTLManager_IsExpired(t *testing.T) {
	tm := NewTTLManager()

	key := "key1"
	ttl := 50 * time.Millisecond

	tm.Set(key, ttl)

	// Should not be expired immediately
	if tm.IsExpired(key) {
		t.Error("key should not be expired immediately")
	}

	// Wait for expiration
	time.Sleep(60 * time.Millisecond)

	// Should be expired now
	if !tm.IsExpired(key) {
		t.Error("key should be expired after TTL")
	}
}

func TestTTLManager_Delete(t *testing.T) {
	tm := NewTTLManager()

	key := "key1"
	ttl := 100 * time.Millisecond

	tm.Set(key, ttl)
	tm.Delete(key)

	// After deletion, key should be considered expired
	if !tm.IsExpired(key) {
		t.Error("deleted key should be considered expired")
	}

	// Getting remaining TTL should return 0
	if remaining := tm.GetRemaining(key); remaining != 0 {
		t.Errorf("expected 0 remaining TTL for deleted key, got %v", remaining)
	}
}

func TestTTLManager_MultipleKeys(t *testing.T) {
	tm := NewTTLManager()

	// Set different TTLs for different keys
	tm.Set("key1", 100*time.Millisecond)
	tm.Set("key2", 200*time.Millisecond)
	tm.Set("key3", 50*time.Millisecond)

	// Wait for key3 to expire
	time.Sleep(60 * time.Millisecond)

	// key3 should be expired
	if !tm.IsExpired("key3") {
		t.Error("key3 should be expired")
	}

	// key1 and key2 should not be expired
	if tm.IsExpired("key1") {
		t.Error("key1 should not be expired")
	}
	if tm.IsExpired("key2") {
		t.Error("key2 should not be expired")
	}
}

func TestTTLManager_UpdateTTL(t *testing.T) {
	tm := NewTTLManager()

	key := "key1"

	// Set initial TTL
	tm.Set(key, 50*time.Millisecond)

	// Wait a bit
	time.Sleep(30 * time.Millisecond)

	// Update with new TTL
	tm.Set(key, 100*time.Millisecond)

	// Wait for original TTL to pass
	time.Sleep(30 * time.Millisecond)

	// Should NOT be expired (new TTL was set)
	if tm.IsExpired(key) {
		t.Error("key should not be expired after TTL update")
	}
}

func TestTTLManager_GetRemainingAccuracy(t *testing.T) {
	tm := NewTTLManager()

	key := "key1"
	ttl := 200 * time.Millisecond

	tm.Set(key, ttl)

	// Wait 100ms
	time.Sleep(100 * time.Millisecond)

	remaining := tm.GetRemaining(key)

	// Remaining should be approximately 100ms (±50ms tolerance for test timing)
	if remaining < 50*time.Millisecond || remaining > 150*time.Millisecond {
		t.Errorf("expected remaining TTL around 100ms, got %v", remaining)
	}
}

func TestTTLManager_CleanupExpired(t *testing.T) {
	tm := NewTTLManager()

	// Set multiple keys with short TTL
	for i := 0; i < 100; i++ {
		tm.Set(string(rune('a'+i)), 10*time.Millisecond)
	}

	// Wait for expiration
	time.Sleep(20 * time.Millisecond)

	// Cleanup expired entries
	cleaned := tm.CleanupExpired()

	if cleaned != 100 {
		t.Errorf("expected 100 entries cleaned, got %d", cleaned)
	}
}
