package shared

import (
	"context"
	"fmt"
	"sync"
	"sync/atomic"
	"time"
)

// CircuitBreakerState represents the state of the circuit breaker
type CircuitBreakerState int

const (
	StateClosed CircuitBreakerState = iota
	StateOpen
	StateHalfOpen
)

// CircuitBreaker implements the circuit breaker pattern to protect enrichment calls
// from cascading failures when enrichment sources are unavailable
type CircuitBreaker struct {
	mu              sync.RWMutex
	state           CircuitBreakerState
	failureCount    int64
	successCount    int64
	lastFailureTime time.Time
	lastStateChange time.Time

	config CircuitBreakerConfig
}

// CircuitBreakerConfig holds configuration for circuit breaker behavior
type CircuitBreakerConfig struct {
	// FailureThreshold is the number of failures before opening the circuit
	FailureThreshold int
	// SuccessThreshold is the number of successes before closing the circuit
	SuccessThreshold int
	// Timeout is the duration before attempting to half-open the circuit
	Timeout time.Duration
	// Name is the circuit breaker identifier for logging
	Name string
}

// DefaultCircuitBreakerConfig returns sensible defaults
func DefaultCircuitBreakerConfig(name string) CircuitBreakerConfig {
	return CircuitBreakerConfig{
		FailureThreshold: 5,
		SuccessThreshold: 2,
		Timeout:          30 * time.Second,
		Name:             name,
	}
}

// NewCircuitBreaker creates a new circuit breaker
func NewCircuitBreaker(config CircuitBreakerConfig) *CircuitBreaker {
	return &CircuitBreaker{
		state:           StateClosed,
		failureCount:    0,
		successCount:    0,
		lastStateChange: time.Now(),
		config:          config,
	}
}

// Call executes the given function with circuit breaker protection
// Returns CircuitOpenError if circuit is open
func (cb *CircuitBreaker) Call(ctx context.Context, fn func(context.Context) error) error {
	cb.mu.Lock()
	state := cb.state
	cb.mu.Unlock()

	switch state {
	case StateClosed:
		return cb.callClosed(ctx, fn)
	case StateOpen:
		return cb.callOpenOrHalfOpen(ctx, fn)
	case StateHalfOpen:
		return cb.callHalfOpen(ctx, fn)
	default:
		return fmt.Errorf("unknown circuit breaker state: %d", state)
	}
}

// callOpenOrHalfOpen checks if we should transition to half-open, otherwise returns error
func (cb *CircuitBreaker) callOpenOrHalfOpen(ctx context.Context, fn func(context.Context) error) error {
	cb.mu.Lock()
	if time.Since(cb.lastStateChange) > cb.config.Timeout {
		cb.state = StateHalfOpen
		cb.successCount = 0
		cb.failureCount = 0
		cb.lastStateChange = time.Now()
		cb.mu.Unlock()
		// Attempt the call in half-open state
		return cb.callHalfOpen(ctx, fn)
	}
	cb.mu.Unlock()

	return CircuitOpenError{Name: cb.config.Name, Message: "circuit open"}
}

// callClosed attempts to call the function in closed state
func (cb *CircuitBreaker) callClosed(ctx context.Context, fn func(context.Context) error) error {
	err := fn(ctx)

	cb.mu.Lock()
	defer cb.mu.Unlock()

	if err != nil {
		atomic.AddInt64(&cb.failureCount, 1)
		cb.lastFailureTime = time.Now()

		if cb.failureCount >= int64(cb.config.FailureThreshold) {
			cb.state = StateOpen
			cb.successCount = 0
			cb.lastStateChange = time.Now()
		}
		return err
	}

	// Reset on success
	atomic.StoreInt64(&cb.failureCount, 0)
	return nil
}

// callHalfOpen attempts to call in half-open state
func (cb *CircuitBreaker) callHalfOpen(ctx context.Context, fn func(context.Context) error) error {
	err := fn(ctx)

	cb.mu.Lock()
	defer cb.mu.Unlock()

	if err != nil {
		atomic.AddInt64(&cb.failureCount, 1)
		if cb.failureCount >= int64(cb.config.FailureThreshold) {
			cb.state = StateOpen
			cb.successCount = 0
			cb.lastStateChange = time.Now()
		}
		return err
	}

	atomic.AddInt64(&cb.successCount, 1)
	if cb.successCount >= int64(cb.config.SuccessThreshold) {
		cb.state = StateClosed
		cb.failureCount = 0
		cb.successCount = 0
		cb.lastStateChange = time.Now()
	}

	return nil
}

// GetState returns the current state of the circuit breaker
func (cb *CircuitBreaker) GetState() CircuitBreakerState {
	cb.mu.RLock()
	defer cb.mu.RUnlock()
	return cb.state
}

// GetStats returns circuit breaker statistics
func (cb *CircuitBreaker) GetStats() CircuitBreakerStats {
	cb.mu.RLock()
	defer cb.mu.RUnlock()

	return CircuitBreakerStats{
		State:           cb.state,
		FailureCount:    atomic.LoadInt64(&cb.failureCount),
		SuccessCount:    atomic.LoadInt64(&cb.successCount),
		LastFailureTime: cb.lastFailureTime,
		LastStateChange: cb.lastStateChange,
	}
}

// CircuitBreakerStats holds statistics about circuit breaker operation
type CircuitBreakerStats struct {
	State           CircuitBreakerState
	FailureCount    int64
	SuccessCount    int64
	LastFailureTime time.Time
	LastStateChange time.Time
}

// CircuitOpenError is returned when circuit is open
type CircuitOpenError struct {
	Name    string
	Message string
}

func (e CircuitOpenError) Error() string {
	return fmt.Sprintf("circuit breaker '%s': %s", e.Name, e.Message)
}

// IsCircuitOpenError checks if error is a circuit open error
func IsCircuitOpenError(err error) bool {
	_, ok := err.(CircuitOpenError)
	return ok
}
