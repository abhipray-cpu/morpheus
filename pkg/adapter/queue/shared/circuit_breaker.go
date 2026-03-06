package shared

import (
	"sync"
	"time"

	"github.com/abhipray-cpu/morpheus/pkg/domain/port"
)

// CircuitState represents circuit breaker state machine
type CircuitState int

const (
	StateClosed CircuitState = iota
	StateOpen
	StateHalfOpen
)

// CircuitBreaker implements circuit breaker pattern for resilience
type CircuitBreaker struct {
	state           CircuitState
	failures        int
	successes       int
	totalRequests   int
	threshold       float64
	minSamples      int
	recoveryTime    time.Duration
	lastFailureTime time.Time
	mu              sync.RWMutex
}

// newCircuitBreaker creates a new circuit breaker
func newCircuitBreaker(threshold float64, minSamples int, recoveryTime time.Duration) *CircuitBreaker {
	return &CircuitBreaker{
		state:        StateClosed,
		threshold:    threshold,
		minSamples:   minSamples,
		recoveryTime: recoveryTime,
	}
}

// call executes function within circuit breaker protection
func (cb *CircuitBreaker) call(fn func() error) error {
	cb.mu.RLock()
	state := cb.state
	cb.mu.RUnlock()

	if state == StateOpen {
		// Check if recovery time has passed
		if time.Since(cb.lastFailureTime) >= cb.recoveryTime {
			cb.transitionToHalfOpen()
		} else {
			return port.ErrCircuitOpen
		}
	}

	// Execute function
	err := fn()

	// Record result
	if err != nil {
		cb.recordFailure()
	} else {
		cb.recordSuccess()
	}

	return err
}

// recordFailure records a failure and may open the circuit
func (cb *CircuitBreaker) recordFailure() {
	cb.mu.Lock()
	defer cb.mu.Unlock()

	cb.failures++
	cb.totalRequests++
	cb.lastFailureTime = time.Now()

	// Check if should open circuit
	if cb.totalRequests >= cb.minSamples {
		failureRate := float64(cb.failures) / float64(cb.totalRequests)
		if failureRate >= cb.threshold {
			cb.state = StateOpen
		}
	}
}

// recordSuccess records a success and may close the circuit
func (cb *CircuitBreaker) recordSuccess() {
	cb.mu.Lock()
	defer cb.mu.Unlock()

	cb.successes++
	cb.totalRequests++

	// If in half-open state and success, close circuit
	if cb.state == StateHalfOpen {
		cb.state = StateClosed
		cb.reset()
	}
}

// transitionToHalfOpen moves circuit to half-open state
func (cb *CircuitBreaker) transitionToHalfOpen() {
	cb.mu.Lock()
	defer cb.mu.Unlock()
	cb.state = StateHalfOpen
}

// reset clears failure/success counters
func (cb *CircuitBreaker) reset() {
	cb.failures = 0
	cb.successes = 0
	cb.totalRequests = 0
}

// IsOpen checks if circuit is currently open
func (cb *CircuitBreaker) IsOpen() bool {
	cb.mu.RLock()
	defer cb.mu.RUnlock()
	return cb.state == StateOpen
}

// NewCircuitBreaker creates a new public circuit breaker instance
func NewCircuitBreaker(threshold float64, minSamples int, recoveryTime time.Duration) *CircuitBreaker {
	return newCircuitBreaker(threshold, minSamples, recoveryTime)
}

// Call executes function within circuit breaker protection (public wrapper)
func (cb *CircuitBreaker) Call(fn func() error) error {
	return cb.call(fn)
}
