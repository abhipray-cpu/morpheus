package shared

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestCircuitBreaker_Closed_Success(t *testing.T) {
	config := DefaultCircuitBreakerConfig("test")
	cb := NewCircuitBreaker(config)

	ctx := context.Background()
	callCount := 0

	err := cb.Call(ctx, func(c context.Context) error {
		callCount++
		return nil
	})

	assert.NoError(t, err)
	assert.Equal(t, 1, callCount)
	assert.Equal(t, StateClosed, cb.GetState())
}

func TestCircuitBreaker_Closed_Failure_Opens(t *testing.T) {
	config := DefaultCircuitBreakerConfig("test")
	config.FailureThreshold = 3
	cb := NewCircuitBreaker(config)

	ctx := context.Background()
	testErr := errors.New("test error")

	// Fail 3 times to trigger open
	for i := 0; i < 3; i++ {
		err := cb.Call(ctx, func(c context.Context) error {
			return testErr
		})
		assert.Error(t, err)
		assert.Equal(t, testErr, err)
	}

	assert.Equal(t, StateOpen, cb.GetState())
}

func TestCircuitBreaker_Open_RejectsCall(t *testing.T) {
	config := DefaultCircuitBreakerConfig("test")
	config.FailureThreshold = 1
	cb := NewCircuitBreaker(config)

	ctx := context.Background()

	// Trigger open state
	cb.Call(ctx, func(c context.Context) error {
		return errors.New("fail")
	})

	assert.Equal(t, StateOpen, cb.GetState())

	// Next call should be rejected with CircuitOpenError
	err := cb.Call(ctx, func(c context.Context) error {
		return errors.New("should not be called")
	})

	assert.Error(t, err)
	assert.True(t, IsCircuitOpenError(err))
}

func TestCircuitBreaker_HalfOpen_Success_Closes(t *testing.T) {
	config := DefaultCircuitBreakerConfig("test")
	config.FailureThreshold = 1
	config.SuccessThreshold = 1
	config.Timeout = 50 * time.Millisecond
	cb := NewCircuitBreaker(config)

	ctx := context.Background()

	// Open circuit with one failure
	cb.Call(ctx, func(c context.Context) error {
		return errors.New("fail")
	})
	assert.Equal(t, StateOpen, cb.GetState())

	// Wait for timeout to allow half-open attempt
	time.Sleep(100 * time.Millisecond)

	// Make a successful call - should close circuit
	err := cb.Call(ctx, func(c context.Context) error {
		return nil
	})

	assert.NoError(t, err)
	assert.Equal(t, StateClosed, cb.GetState())
}

func TestCircuitBreaker_HalfOpen_Failure_Opens(t *testing.T) {
	config := DefaultCircuitBreakerConfig("test")
	config.FailureThreshold = 1
	config.SuccessThreshold = 1
	config.Timeout = 100 * time.Millisecond
	cb := NewCircuitBreaker(config)

	ctx := context.Background()

	// Open circuit
	cb.Call(ctx, func(c context.Context) error {
		return errors.New("fail")
	})
	assert.Equal(t, StateOpen, cb.GetState())

	// Wait for timeout to allow half-open attempt
	time.Sleep(150 * time.Millisecond)

	// Failing call in half-open should reopen
	err := cb.Call(ctx, func(c context.Context) error {
		return errors.New("fail again")
	})

	assert.Error(t, err)
	// After failed half-open attempt, circuit goes back to open
	assert.Equal(t, StateOpen, cb.GetState())
}

func TestCircuitBreaker_GetStats(t *testing.T) {
	config := DefaultCircuitBreakerConfig("test")
	config.FailureThreshold = 2
	cb := NewCircuitBreaker(config)

	ctx := context.Background()

	// Make a failing call
	cb.Call(ctx, func(c context.Context) error {
		return errors.New("fail")
	})

	stats := cb.GetStats()
	assert.Equal(t, int64(1), stats.FailureCount)
	assert.Equal(t, StateClosed, stats.State)
}

func TestFallback_PartialDataFallback(t *testing.T) {
	fallback := &PartialDataFallback{}
	ctx := context.Background()

	originalData := map[string]any{
		"name": "John",
	}

	result := fallback.GetFallback(ctx, "user:1", originalData)

	assert.Equal(t, originalData, result)
}

func TestFallback_DegradationFallback(t *testing.T) {
	fallback := &DegradationFallback{}
	ctx := context.Background()

	originalData := map[string]any{
		"name": "John",
	}

	result := fallback.GetFallback(ctx, "user:1", originalData)

	assert.Equal(t, true, result["_enrichment_degraded"])
	assert.Equal(t, "John", result["name"])
}

func TestFallback_StaleDataFallback(t *testing.T) {
	fallback := NewStaleDataFallback()
	ctx := context.Background()

	originalData := map[string]any{
		"name": "John",
	}

	staleData := map[string]any{
		"email":    "john@example.com",
		"verified": true,
	}

	fallback.SetStaleData("user:1", staleData)

	result := fallback.GetFallback(ctx, "user:1", originalData)

	assert.Equal(t, "John", result["name"])
	assert.Equal(t, "john@example.com", result["email"])
	assert.Equal(t, true, result["verified"])
}
