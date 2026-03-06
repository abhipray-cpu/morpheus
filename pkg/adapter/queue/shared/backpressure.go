package shared

import (
	"runtime"
	"sync"
)

// BackpressureManager monitors system resources and applies backpressure
type BackpressureManager struct {
	maxQueueSize    int
	maxMemoryMB     int64
	currentMemoryMB int64
	enabled         bool
	mu              sync.RWMutex
}

// newBackpressureManager creates a new backpressure manager
func newBackpressureManager(maxQueueSize int, maxMemoryMB int64) *BackpressureManager {
	return &BackpressureManager{
		maxQueueSize:    maxQueueSize,
		maxMemoryMB:     maxMemoryMB,
		currentMemoryMB: 0,
		enabled:         true,
	}
}

// NewBackpressureManager creates a new public instance of backpressure manager
func NewBackpressureManager(maxQueueSize int, maxMemoryMB int64) *BackpressureManager {
	return newBackpressureManager(maxQueueSize, maxMemoryMB)
}

// shouldReject determines if new jobs should be rejected due to resource constraints
func (bpm *BackpressureManager) shouldReject(currentQueueSize int) bool {
	if !bpm.enabled {
		return false
	}

	// Check queue size
	if currentQueueSize >= bpm.maxQueueSize {
		return true
	}

	// Check memory usage
	if bpm.isMemoryExceeded() {
		return true
	}

	return false
}

// isMemoryExceeded checks if memory usage exceeds limit
func (bpm *BackpressureManager) isMemoryExceeded() bool {
	var m runtime.MemStats
	runtime.ReadMemStats(&m)

	currentMemoryMB := int64(m.Alloc / 1024 / 1024)
	return currentMemoryMB >= bpm.maxMemoryMB
}

// updateMemoryUsage reads current memory stats
func (bpm *BackpressureManager) updateMemoryUsage() int64 {
	var m runtime.MemStats
	runtime.ReadMemStats(&m)

	bpm.mu.Lock()
	defer bpm.mu.Unlock()
	bpm.currentMemoryMB = int64(m.Alloc / 1024 / 1024)

	return bpm.currentMemoryMB
}

// getCurrentMemoryMB returns current memory usage in MB
func (bpm *BackpressureManager) getCurrentMemoryMB() int64 {
	bpm.mu.RLock()
	defer bpm.mu.RUnlock()
	return bpm.currentMemoryMB
}

// ShouldReject determines if new jobs should be rejected due to resource constraints
func (bpm *BackpressureManager) ShouldReject(currentQueueSize int) bool {
	return bpm.shouldReject(currentQueueSize)
}

// IsMemoryExceeded checks if memory usage exceeds limit
func (bpm *BackpressureManager) IsMemoryExceeded() bool {
	return bpm.isMemoryExceeded()
}

// UpdateMemoryUsage reads current memory stats
func (bpm *BackpressureManager) UpdateMemoryUsage() int64 {
	return bpm.updateMemoryUsage()
}

// GetCurrentMemoryMB returns current memory usage in MB
func (bpm *BackpressureManager) GetCurrentMemoryMB() int64 {
	return bpm.getCurrentMemoryMB()
}

// Enable allows backpressure checks to be applied
func (bpm *BackpressureManager) Enable() {
	bpm.mu.Lock()
	defer bpm.mu.Unlock()
	bpm.enabled = true
}

// Disable temporarily disables backpressure checks
func (bpm *BackpressureManager) Disable() {
	bpm.mu.Lock()
	defer bpm.mu.Unlock()
	bpm.enabled = false
}
