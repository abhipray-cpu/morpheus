package memory

import (
	"time"

	"github.com/abhipray-cpu/morpheus/pkg/adapter/queue/shared"
)

// circuitBreaker is a type alias for backward compatibility
type circuitBreaker = shared.CircuitBreaker

// NewCircuitBreaker creates a new public circuit breaker instance (backward compatible export)
func NewCircuitBreaker(threshold float64, minSamples int, recoveryTime time.Duration) *circuitBreaker {
	return shared.NewCircuitBreaker(threshold, minSamples, recoveryTime)
}
