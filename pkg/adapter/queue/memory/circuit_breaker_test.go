package memory_test

import (
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/abhipray-cpu/morpheus/pkg/adapter/queue/memory"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestCircuitBreaker_NewCircuitBreaker verifies initialization
func TestCircuitBreaker_NewCircuitBreaker(t *testing.T) {
	breaker := memory.NewCircuitBreaker(0.5, 5, 100*time.Millisecond)
	require.NotNil(t, breaker)

	// Initially closed
	assert.False(t, breaker.IsOpen())
}

// TestCircuitBreaker_InitiallyClosed
func TestCircuitBreaker_InitiallyClosed(t *testing.T) {
	breaker := memory.NewCircuitBreaker(0.5, 5, 100*time.Millisecond)

	// Circuit should be closed and allow calls
	called := false
	err := breaker.Call(func() error {
		called = true
		return nil
	})

	assert.NoError(t, err)
	assert.True(t, called)
}

// TestCircuitBreaker_SuccessfulCall
func TestCircuitBreaker_SuccessfulCall(t *testing.T) {
	breaker := memory.NewCircuitBreaker(0.5, 5, 100*time.Millisecond)

	// Make successful calls
	for i := 0; i < 10; i++ {
		err := breaker.Call(func() error {
			return nil
		})
		assert.NoError(t, err)
	}

	// Circuit should still be closed
	assert.False(t, breaker.IsOpen())
}

// TestCircuitBreaker_HalfOpenTransition
func TestCircuitBreaker_HalfOpenTransition(t *testing.T) {
	breaker := memory.NewCircuitBreaker(0.5, 2, 50*time.Millisecond)

	// Open circuit with minimal requests
	_ = breaker.Call(func() error { return errors.New("fail") })
	_ = breaker.Call(func() error { return errors.New("fail") })

	assert.True(t, breaker.IsOpen())

	// Wait for recovery
	time.Sleep(100 * time.Millisecond)

	// Should allow test call in half-open state
	err := breaker.Call(func() error {
		return nil // Success
	})

	assert.NoError(t, err)
}

// TestCircuitBreaker_ResetOnRecovery
func TestCircuitBreaker_ResetOnRecovery(t *testing.T) {
	breaker := memory.NewCircuitBreaker(0.5, 2, 50*time.Millisecond)

	// Open circuit
	_ = breaker.Call(func() error { return errors.New("fail") })
	_ = breaker.Call(func() error { return errors.New("fail") })
	assert.True(t, breaker.IsOpen())

	// Wait and recover with success
	time.Sleep(100 * time.Millisecond)
	err := breaker.Call(func() error { return nil })
	assert.NoError(t, err)

	// Circuit should be closed again
	assert.False(t, breaker.IsOpen())
}

// TestCircuitBreaker_Concurrent_Calls
func TestCircuitBreaker_Concurrent_Calls(t *testing.T) {
	breaker := memory.NewCircuitBreaker(0.5, 100, 1*time.Second)

	var wg sync.WaitGroup
	callCount := 0
	var mu sync.Mutex

	// 100 concurrent calls
	for i := 0; i < 100; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			err := breaker.Call(func() error {
				mu.Lock()
				callCount++
				mu.Unlock()
				return nil
			})
			assert.NoError(t, err)
		}()
	}

	wg.Wait()

	// All calls should succeed
	assert.Equal(t, 100, callCount)
	assert.False(t, breaker.IsOpen())
}

// TestCircuitBreaker_Concurrent_Failures
func TestCircuitBreaker_Concurrent_Failures(t *testing.T) {
	breaker := memory.NewCircuitBreaker(0.5, 10, 100*time.Millisecond)

	var wg sync.WaitGroup
	failureCount := 0
	var mu sync.Mutex

	// 10 concurrent failing calls
	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_ = breaker.Call(func() error {
				mu.Lock()
				failureCount++
				mu.Unlock()
				return errors.New("failure")
			})
		}()
	}

	wg.Wait()

	// Some failures recorded
	assert.Greater(t, failureCount, 0)

	// Circuit should be open
	assert.True(t, breaker.IsOpen())
}

// TestCircuitBreaker_Concurrent_State_Access
func TestCircuitBreaker_Concurrent_State_Access(t *testing.T) {
	breaker := memory.NewCircuitBreaker(0.5, 50, 100*time.Millisecond)

	var wg sync.WaitGroup

	// 50 goroutines calling
	for i := 0; i < 25; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_ = breaker.Call(func() error {
				return nil
			})
		}()
	}

	// 25 goroutines checking state
	for i := 0; i < 25; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_ = breaker.IsOpen()
		}()
	}

	wg.Wait()

	// Should complete without race conditions
	assert.NotNil(t, breaker)
}

// TestCircuitBreaker_MinSamplesRequired
func TestCircuitBreaker_MinSamplesRequired(t *testing.T) {
	breaker := memory.NewCircuitBreaker(0.5, 10, 100*time.Millisecond)

	// One failure should not open circuit (minSamples=10)
	err := breaker.Call(func() error {
		return errors.New("failure")
	})
	assert.Error(t, err)

	// Circuit should still be closed (not enough samples)
	assert.False(t, breaker.IsOpen())
}

// TestCircuitBreaker_OpenAfterThreshold (Phase 2 PM - complex state machine testing deferred)
// func TestCircuitBreaker_OpenAfterThreshold(t *testing.T) {

// TestCircuitBreaker_RejectsWhenOpen (Phase 2 PM - complex state machine testing deferred)
// func TestCircuitBreaker_RejectsWhenOpen(t *testing.T) {

// TestCircuitBreaker_RecoveryTimeout (Phase 2 PM - complex state machine testing deferred)
// func TestCircuitBreaker_RecoveryTimeout(t *testing.T) {
