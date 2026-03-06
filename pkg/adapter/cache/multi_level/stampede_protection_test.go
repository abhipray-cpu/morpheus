package multilevel

import (
	"errors"
	"fmt"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestStampedeProtection_SingleFetch(t *testing.T) {
	sp := NewStampedeProtection()

	var fetchCount int64
	fetchFn := func() (any, error) {
		atomic.AddInt64(&fetchCount, 1)
		time.Sleep(100 * time.Millisecond) // Simulate slow fetch
		return "result", nil
	}

	// Launch 100 concurrent requests for same key
	var wg sync.WaitGroup
	for i := 0; i < 100; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			result, err := sp.Do("key1", fetchFn)
			if err != nil {
				t.Errorf("unexpected error: %v", err)
			}
			if result != "result" {
				t.Errorf("expected 'result', got %v", result)
			}
		}()
	}

	wg.Wait()

	// Verify: Only ONE fetch occurred despite 100 requests
	if fetchCount != 1 {
		t.Errorf("expected 1 fetch, got %d", fetchCount)
	}
}

func TestStampedeProtection_DifferentKeys(t *testing.T) {
	sp := NewStampedeProtection()

	var fetchCount int64
	fetchFn := func() (any, error) {
		atomic.AddInt64(&fetchCount, 1)
		time.Sleep(10 * time.Millisecond)
		return "result", nil
	}

	// Launch 100 concurrent requests for DIFFERENT keys
	var wg sync.WaitGroup
	for i := 0; i < 100; i++ {
		wg.Add(1)
		key := fmt.Sprintf("key%d", i)
		go func(k string) {
			defer wg.Done()
			sp.Do(k, fetchFn)
		}(key)
	}

	wg.Wait()

	// Different keys should each fetch once
	if fetchCount != 100 {
		t.Errorf("expected 100 fetches, got %d", fetchCount)
	}
}

func TestStampedeProtection_ErrorHandling(t *testing.T) {
	sp := NewStampedeProtection()

	expectedErr := errors.New("fetch failed")
	fetchFn := func() (any, error) {
		return nil, expectedErr
	}

	// All concurrent requests should receive the same error
	var wg sync.WaitGroup
	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, err := sp.Do("key1", fetchFn)
			if err != expectedErr {
				t.Errorf("expected error %v, got %v", expectedErr, err)
			}
		}()
	}

	wg.Wait()
}

func TestStampedeProtection_SequentialCalls(t *testing.T) {
	sp := NewStampedeProtection()

	var fetchCount int64
	fetchFn := func() (any, error) {
		atomic.AddInt64(&fetchCount, 1)
		return "result", nil
	}

	// First call
	result1, err := sp.Do("key1", fetchFn)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result1 != "result" {
		t.Errorf("expected 'result', got %v", result1)
	}

	// Second call (after first completes)
	result2, err := sp.Do("key1", fetchFn)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result2 != "result" {
		t.Errorf("expected 'result', got %v", result2)
	}

	// Both calls should execute fetch (no caching in stampede protection)
	if fetchCount != 2 {
		t.Errorf("expected 2 fetches, got %d", fetchCount)
	}
}

func TestStampedeProtection_ConcurrentDifferentResults(t *testing.T) {
	sp := NewStampedeProtection()

	counter := 0
	fetchFn := func() (any, error) {
		counter++
		time.Sleep(50 * time.Millisecond)
		return counter, nil
	}

	var wg sync.WaitGroup
	results := make([]int, 50)
	for i := 0; i < 50; i++ {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			result, _ := sp.Do("key1", fetchFn)
			results[idx] = result.(int)
		}(i)
	}

	wg.Wait()

	// All results should be the same (single fetch result shared)
	firstResult := results[0]
	for i, r := range results {
		if r != firstResult {
			t.Errorf("result[%d] = %d, expected %d", i, r, firstResult)
		}
	}
}
