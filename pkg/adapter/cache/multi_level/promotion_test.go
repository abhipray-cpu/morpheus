package multilevel

import (
	"context"
	"fmt"
	"sync"
	"testing"
	"time"

	"github.com/abhipray-cpu/morpheus/pkg/adapter/cache/memory"
)

// setupMultiLevelCacheForTests creates a test multi-level cache
func setupMultiLevelCacheForTests() *MultiLevelCache {
	l1 := memory.NewMemoryCache(100, 5*time.Minute)
	l2 := memory.NewMemoryCache(1000, 5*time.Minute)
	return NewMultiLevelCacheWithTTL(l1, l2, 5*time.Minute, 5*time.Minute, 5*time.Minute)
}

func TestCachePromotion_L2HitPromotesToL1(t *testing.T) {
	ml := setupMultiLevelCacheForTests()
	ctx := context.Background()

	key := "promo-test-1"
	value := "test-value"

	// Manually add to L2 (Memory cache) only
	err := ml.l2.Set(ctx, key, value, 1*time.Hour)
	if err != nil {
		t.Fatalf("failed to set in L2: %v", err)
	}

	// Get from multi-level cache (should fetch from L2 and promote to L1)
	result, err := ml.Get(ctx, key)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result != value {
		t.Errorf("expected %v, got %v", value, result)
	}

	// Wait for async promotion
	time.Sleep(100 * time.Millisecond)

	// Verify value is now in L1
	result, err = ml.l1.Get(ctx, key)
	if err != nil {
		t.Errorf("L1 get error: %v", err)
		return
	}
	if result != value {
		t.Errorf("L1 value mismatch: expected %v, got %v", value, result)
	}
}

func TestCachePromotion_L1HitNotPromoted(t *testing.T) {
	ml := setupMultiLevelCacheForTests()
	ctx := context.Background()

	key := "promo-test-2"
	value := "test-value"

	// Add directly to L1
	ml.l1.Set(ctx, key, value, 1*time.Hour)

	// Get from multi-level cache
	result, err := ml.Get(ctx, key)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result != value {
		t.Errorf("expected %v, got %v", value, result)
	}
}

func TestCachePromotion_SubsequentL1Hit(t *testing.T) {
	ml := setupMultiLevelCacheForTests()
	ctx := context.Background()

	key := "promo-test-3"
	value := "test-value"

	// Add to L2 only
	err := ml.l2.Set(ctx, key, value, 1*time.Hour)
	if err != nil {
		t.Fatalf("failed to set in L2: %v", err)
	}

	// First Get: L2 hit -> fetch from L2, promote to L1
	result1, err := ml.Get(ctx, key)
	if err != nil {
		t.Fatalf("first get failed: %v", err)
	}
	if result1 != value {
		t.Errorf("expected %v, got %v", value, result1)
	}

	time.Sleep(100 * time.Millisecond) // Wait for promotion

	// Second Get: should hit L1 (much faster)
	start := time.Now()
	result2, err := ml.Get(ctx, key)
	elapsed := time.Since(start)

	if err != nil {
		t.Fatalf("second get failed: %v", err)
	}
	if result2 != value {
		t.Errorf("expected %v, got %v", value, result2)
	}

	// L1 hit should be very fast (<10ms)
	if elapsed > 10*time.Millisecond {
		t.Logf("warning: L1 hit took %v (expected <10ms)", elapsed)
	}
}

func TestCachePromotion_ConcurrentPromotion(t *testing.T) {
	ml := setupMultiLevelCacheForTests()
	ctx := context.Background()

	key := "promo-test-4"
	value := "test-value"

	// Add to L2 only
	err := ml.l2.Set(ctx, key, value, 1*time.Hour)
	if err != nil {
		t.Fatalf("failed to set in L2: %v", err)
	}

	// Launch 50 concurrent Gets
	var wg sync.WaitGroup
	errors := make(chan error, 50)

	for i := 0; i < 50; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			result, err := ml.Get(ctx, key)
			if err != nil {
				errors <- fmt.Errorf("get failed: %v", err)
				return
			}
			if result != value {
				errors <- fmt.Errorf("value mismatch: expected %v, got %v", value, result)
			}
		}()
	}

	wg.Wait()
	close(errors)

	for err := range errors {
		t.Errorf("concurrent error: %v", err)
	}

	// Wait for promotion
	time.Sleep(100 * time.Millisecond)

	// Verify promotion occurred despite concurrency
	result, err := ml.l1.Get(ctx, key)
	if err != nil {
		t.Errorf("L1 get error: %v", err)
		return
	}
	if result != value {
		t.Errorf("L1 value mismatch: expected %v, got %v", value, result)
	}
}

func TestCachePromotion_MultipleKeys(t *testing.T) {
	ml := setupMultiLevelCacheForTests()
	ctx := context.Background()

	// Add 10 keys to L2
	for i := 0; i < 10; i++ {
		key := fmt.Sprintf("key-%d", i)
		value := fmt.Sprintf("value-%d", i)
		err := ml.l2.Set(ctx, key, value, 1*time.Hour)
		if err != nil {
			t.Fatalf("failed to set key %s: %v", key, err)
		}
	}

	// Get all keys (should promote all to L1)
	for i := 0; i < 10; i++ {
		key := fmt.Sprintf("key-%d", i)
		expected := fmt.Sprintf("value-%d", i)

		result, err := ml.Get(ctx, key)
		if err != nil {
			t.Fatalf("failed to get key %s: %v", key, err)
		}
		if result != expected {
			t.Errorf("key %s: expected %v, got %v", key, expected, result)
		}
	}

	// Wait for promotions
	time.Sleep(200 * time.Millisecond)

	// Verify all are in L1
	for i := 0; i < 10; i++ {
		key := fmt.Sprintf("key-%d", i)
		expected := fmt.Sprintf("value-%d", i)

		result, err := ml.l1.Get(ctx, key)
		if err != nil {
			t.Errorf("L1 get error for key %s: %v", key, err)
			continue
		}
		if result != expected {
			t.Errorf("L1 key %s: expected %v, got %v", key, expected, result)
		}
	}
}
