package memory_test

import (
	"sync"
	"testing"

	"github.com/abhipray-cpu/morpheus/pkg/adapter/queue/memory"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestBackpressureManager_NewBackpressureManager verifies initialization
func TestBackpressureManager_NewBackpressureManager(t *testing.T) {
	manager := memory.NewBackpressureManager(100, 512)
	require.NotNil(t, manager)

	// Verify initial state - should be disabled state is enabled but memory not updated yet
	assert.GreaterOrEqual(t, manager.GetCurrentMemoryMB(), int64(0))
}

// TestBackpressureManager_ShouldReject_QueueFull
func TestBackpressureManager_ShouldReject_QueueFull(t *testing.T) {
	manager := memory.NewBackpressureManager(10, 512)

	// Queue not full
	assert.False(t, manager.ShouldReject(5))

	// Queue at capacity - should reject
	assert.True(t, manager.ShouldReject(10))

	// Queue over capacity
	assert.True(t, manager.ShouldReject(11))
}

// TestBackpressureManager_ShouldReject_MemoryExceeded
func TestBackpressureManager_ShouldReject_MemoryExceeded(t *testing.T) {
	manager := memory.NewBackpressureManager(1000, 1) // 1MB limit

	// Memory usage should exceed limit (allocating 2MB)
	_ = make([]byte, 2*1024*1024)

	// Force garbage collection to ensure memory is counted
	manager.UpdateMemoryUsage()

	// Should reject when memory exceeded
	rejected := manager.ShouldReject(5)
	// We expect rejection due to memory limits
	assert.True(t, rejected || manager.IsMemoryExceeded())
}

// TestBackpressureManager_ShouldReject_Disabled
func TestBackpressureManager_ShouldReject_Disabled(t *testing.T) {
	manager := memory.NewBackpressureManager(5, 1)
	manager.Disable()

	// Even with queue full and memory exceeded, should not reject
	assert.False(t, manager.ShouldReject(100))
}

// TestBackpressureManager_IsMemoryExceeded
func TestBackpressureManager_IsMemoryExceeded(t *testing.T) {
	manager := memory.NewBackpressureManager(1000, 10000) // High limit

	// With high memory limit, should not exceed
	assert.False(t, manager.IsMemoryExceeded())

	// Create manager with very low limit
	lowMemManager := memory.NewBackpressureManager(1000, 1)
	lowMemManager.UpdateMemoryUsage()

	// Should exceed low limit
	assert.True(t, lowMemManager.IsMemoryExceeded())
}

// TestBackpressureManager_UpdateMemoryUsage
func TestBackpressureManager_UpdateMemoryUsage(t *testing.T) {
	manager := memory.NewBackpressureManager(1000, 1000)

	// Update memory usage
	mem1 := manager.UpdateMemoryUsage()
	assert.Greater(t, mem1, int64(0))

	// Allocate more memory
	_ = make([]byte, 10*1024*1024) // 10MB

	mem2 := manager.UpdateMemoryUsage()
	// Memory should have increased or stayed the same
	assert.GreaterOrEqual(t, mem2, mem1)
}

// TestBackpressureManager_GetCurrentMemoryMB
func TestBackpressureManager_GetCurrentMemoryMB(t *testing.T) {
	manager := memory.NewBackpressureManager(1000, 1000)

	// Initially should be 0 before update
	assert.Equal(t, int64(0), manager.GetCurrentMemoryMB())

	manager.UpdateMemoryUsage()
	mem := manager.GetCurrentMemoryMB()

	// After update, should be positive
	assert.GreaterOrEqual(t, mem, int64(0))
	assert.Less(t, mem, int64(10000)) // Should be less than 10GB
}

// TestBackpressureManager_Enable_Disable
func TestBackpressureManager_Enable_Disable(t *testing.T) {
	manager := memory.NewBackpressureManager(10, 512)

	// Initially enabled
	manager.UpdateMemoryUsage()
	assert.True(t, manager.ShouldReject(20)) // Reject when queue full

	// Disable
	manager.Disable()
	assert.False(t, manager.ShouldReject(20)) // Don't reject when disabled

	// Re-enable
	manager.Enable()
	assert.True(t, manager.ShouldReject(20)) // Reject again when enabled
}

// TestBackpressureManager_Concurrent_UpdateAndRead
func TestBackpressureManager_Concurrent_UpdateAndRead(t *testing.T) {
	manager := memory.NewBackpressureManager(1000, 10000)

	results := make([]int64, 100)
	var wg sync.WaitGroup

	// 50 goroutines updating memory
	for i := 0; i < 50; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			manager.UpdateMemoryUsage()
		}()
	}

	// 50 goroutines reading memory
	for i := 0; i < 50; i++ {
		wg.Add(1)
		idx := i
		go func() {
			defer wg.Done()
			results[idx] = manager.GetCurrentMemoryMB()
		}()
	}

	wg.Wait()

	// All reads should succeed without panic
	for _, mem := range results[:50] {
		assert.GreaterOrEqual(t, mem, int64(0))
	}
}

// TestBackpressureManager_Concurrent_ShouldReject
func TestBackpressureManager_Concurrent_ShouldReject(t *testing.T) {
	manager := memory.NewBackpressureManager(1000, 10000)

	var wg sync.WaitGroup
	var mu sync.Mutex
	rejectCount := 0
	queueSizes := []int{10, 500, 1000, 1500}

	for _, size := range queueSizes {
		for i := 0; i < 25; i++ {
			wg.Add(1)
			go func(qSize int) {
				defer wg.Done()
				if manager.ShouldReject(qSize) {
					mu.Lock()
					rejectCount++
					mu.Unlock()
				}
			}(size)
		}
	}

	wg.Wait()

	// Should have some rejects due to queue size
	assert.Greater(t, rejectCount, 0)
}

// TestBackpressureManager_Concurrent_UpdateMemory
func TestBackpressureManager_Concurrent_UpdateMemory(t *testing.T) {
	manager := memory.NewBackpressureManager(1000, 10000)

	var wg sync.WaitGroup
	var mu sync.Mutex
	memories := make([]int64, 100)

	for i := 0; i < 100; i++ {
		wg.Add(1)
		idx := i
		go func() {
			defer wg.Done()
			mem := manager.UpdateMemoryUsage()
			mu.Lock()
			memories[idx] = mem
			mu.Unlock()
		}()
	}

	wg.Wait()

	// All updates should succeed
	for _, mem := range memories {
		assert.GreaterOrEqual(t, mem, int64(0))
	}
}
