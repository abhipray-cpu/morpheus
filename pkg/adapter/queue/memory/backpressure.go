package memory

import "github.com/abhipray-cpu/morpheus/pkg/adapter/queue/shared"

// backpressureManager is a type alias for backward compatibility
type backpressureManager = shared.BackpressureManager

// NewBackpressureManager creates a new public instance (backward compatible export)
func NewBackpressureManager(maxQueueSize int, maxMemoryMB int64) *backpressureManager {
	return shared.NewBackpressureManager(maxQueueSize, maxMemoryMB)
}
