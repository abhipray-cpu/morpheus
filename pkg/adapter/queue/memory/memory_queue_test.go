package memory_test

import (
	"context"
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/abhipray-cpu/morpheus/pkg/adapter/queue/memory"
	"github.com/abhipray-cpu/morpheus/pkg/domain/entity"
	"github.com/abhipray-cpu/morpheus/pkg/domain/port"
)

// TestMemoryQueue_ImplementsQueuePort verifies the interface contract
func TestMemoryQueue_ImplementsQueuePort(t *testing.T) {
	queue := memory.NewMemoryQueue()
	require.NotNil(t, queue)

	// Verify it implements the interface
	var _ port.QueuePort = queue
}

// TestMemoryQueue_Enqueue_AddsJobToHighPriorityQueue
func TestMemoryQueue_Enqueue_AddsJobToHighPriorityQueue(t *testing.T) {
	queue := memory.NewMemoryQueue()
	ctx := context.Background()

	job := entity.NewJob("test-high-1", entity.PriorityHigh, map[string]string{"key": "value"})
	require.NotNil(t, job)

	err := queue.Enqueue(ctx, job)

	require.NoError(t, err)
	assert.Equal(t, 1, queue.GetDepth(entity.PriorityHigh))
	assert.Equal(t, 0, queue.GetDepth(entity.PriorityMedium))
	assert.Equal(t, 0, queue.GetDepth(entity.PriorityLow))
}

// TestMemoryQueue_Enqueue_AddsJobToMediumPriorityQueue
func TestMemoryQueue_Enqueue_AddsJobToMediumPriorityQueue(t *testing.T) {
	queue := memory.NewMemoryQueue()
	ctx := context.Background()

	job := entity.NewJob("test-med-1", entity.PriorityMedium, nil)

	err := queue.Enqueue(ctx, job)

	require.NoError(t, err)
	assert.Equal(t, 0, queue.GetDepth(entity.PriorityHigh))
	assert.Equal(t, 1, queue.GetDepth(entity.PriorityMedium))
	assert.Equal(t, 0, queue.GetDepth(entity.PriorityLow))
}

// TestMemoryQueue_Enqueue_AddsJobToLowPriorityQueue
func TestMemoryQueue_Enqueue_AddsJobToLowPriorityQueue(t *testing.T) {
	queue := memory.NewMemoryQueue()
	ctx := context.Background()

	job := entity.NewJob("test-low-1", entity.PriorityLow, nil)

	err := queue.Enqueue(ctx, job)

	require.NoError(t, err)
	assert.Equal(t, 0, queue.GetDepth(entity.PriorityHigh))
	assert.Equal(t, 0, queue.GetDepth(entity.PriorityMedium))
	assert.Equal(t, 1, queue.GetDepth(entity.PriorityLow))
}

// TestMemoryQueue_Enqueue_MultipleJobs
func TestMemoryQueue_Enqueue_MultipleJobs(t *testing.T) {
	queue := memory.NewMemoryQueue()
	ctx := context.Background()

	for i := 0; i < 10; i++ {
		job := entity.NewJob(fmt.Sprintf("job-%d", i), entity.PriorityHigh, nil)
		err := queue.Enqueue(ctx, job)
		require.NoError(t, err)
	}

	assert.Equal(t, 10, queue.GetDepth(entity.PriorityHigh))
}

// TestMemoryQueue_Dequeue_ReturnsJobInPriorityOrder
func TestMemoryQueue_Dequeue_ReturnsJobInPriorityOrder(t *testing.T) {
	queue := memory.NewMemoryQueue()
	ctx := context.Background()

	// Add jobs with different priorities
	jobHigh := entity.NewJob("high-1", entity.PriorityHigh, nil)
	jobMed := entity.NewJob("med-1", entity.PriorityMedium, nil)
	jobLow := entity.NewJob("low-1", entity.PriorityLow, nil)

	// Enqueue in wrong order
	err := queue.Enqueue(ctx, jobLow)
	require.NoError(t, err)

	err = queue.Enqueue(ctx, jobHigh)
	require.NoError(t, err)

	err = queue.Enqueue(ctx, jobMed)
	require.NoError(t, err)

	// Should dequeue HIGH first
	retrieved, err := queue.Dequeue(ctx, entity.PriorityHigh)
	require.NoError(t, err)
	require.NotNil(t, retrieved)
	assert.Equal(t, "high-1", retrieved.ID())

	// Verify depth decreased
	assert.Equal(t, 0, queue.GetDepth(entity.PriorityHigh))
}

// TestMemoryQueue_Dequeue_Empty_ReturnsError
func TestMemoryQueue_Dequeue_Empty_ReturnsError(t *testing.T) {
	queue := memory.NewMemoryQueue()
	ctx := context.Background()

	job, err := queue.Dequeue(ctx, entity.PriorityHigh)

	assert.Error(t, err)
	assert.Nil(t, job)
}

// TestMemoryQueue_GetStats_InitialState
func TestMemoryQueue_GetStats_InitialState(t *testing.T) {
	queue := memory.NewMemoryQueue()

	stats := queue.GetStats()

	require.NotNil(t, stats)
	assert.Equal(t, 0, stats.HighDepth)
	assert.Equal(t, 0, stats.MediumDepth)
	assert.Equal(t, 0, stats.LowDepth)
	assert.Equal(t, int64(0), stats.ProcessedCount)
	assert.Equal(t, int64(0), stats.FailedCount)
}

// TestMemoryQueue_GetStats_AfterEnqueue
func TestMemoryQueue_GetStats_AfterEnqueue(t *testing.T) {
	queue := memory.NewMemoryQueue()
	ctx := context.Background()

	for i := 0; i < 5; i++ {
		job := entity.NewJob(fmt.Sprintf("job-%d", i), entity.PriorityHigh, nil)
		_ = queue.Enqueue(ctx, job)
	}

	stats := queue.GetStats()

	require.NotNil(t, stats)
	assert.Equal(t, 5, stats.HighDepth)
}

// TestMemoryQueue_GetStats_ReturnsIndependentCopy
func TestMemoryQueue_GetStats_ReturnsIndependentCopy(t *testing.T) {
	queue := memory.NewMemoryQueue()
	ctx := context.Background()

	job := entity.NewJob("test-1", entity.PriorityHigh, nil)
	_ = queue.Enqueue(ctx, job)

	stats1 := queue.GetStats()
	stats2 := queue.GetStats()

	// Modify stats1 should not affect stats2
	stats1.HighDepth = 999

	assert.Equal(t, 999, stats1.HighDepth)
	assert.Equal(t, 1, stats2.HighDepth)
}

// TestMemoryQueue_EnqueueWithContext_Cancelled
func TestMemoryQueue_EnqueueWithContext_Cancelled(t *testing.T) {
	queue := memory.NewMemoryQueue()
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	job := entity.NewJob("test-1", entity.PriorityHigh, nil)
	err := queue.Enqueue(ctx, job)

	assert.Error(t, err)
	assert.ErrorIs(t, err, context.Canceled)
}

// TestMemoryQueue_Enqueue_ManyJobs_Concurrent
func TestMemoryQueue_Enqueue_ManyJobs_Concurrent(t *testing.T) {
	queue := memory.NewMemoryQueue()
	ctx := context.Background()

	// Enqueue 100 jobs concurrently
	done := make(chan error, 100)

	for i := 0; i < 100; i++ {
		go func(idx int) {
			job := entity.NewJob(fmt.Sprintf("job-%d", idx), entity.PriorityHigh, nil)
			done <- queue.Enqueue(ctx, job)
		}(i)
	}

	// Wait for all to complete
	for i := 0; i < 100; i++ {
		err := <-done
		require.NoError(t, err)
	}

	// All should be enqueued
	assert.Equal(t, 100, queue.GetDepth(entity.PriorityHigh))
}

// TestMemoryQueue_Dequeue_ManyJobs_Concurrent
func TestMemoryQueue_Dequeue_ManyJobs_Concurrent(t *testing.T) {
	queue := memory.NewMemoryQueue()
	ctx := context.Background()

	// Enqueue 100 jobs
	for i := 0; i < 100; i++ {
		job := entity.NewJob(fmt.Sprintf("job-%d", i), entity.PriorityHigh, nil)
		_ = queue.Enqueue(ctx, job)
	}

	// Dequeue 100 jobs concurrently
	done := make(chan error, 100)
	dequeued := make(chan string, 100)

	for i := 0; i < 100; i++ {
		go func() {
			job, err := queue.Dequeue(ctx, entity.PriorityHigh)
			if err == nil {
				dequeued <- job.ID()
			}
			done <- err
		}()
	}

	// Wait for all to complete
	successCount := 0
	for i := 0; i < 100; i++ {
		err := <-done
		if err == nil {
			successCount++
		}
	}

	assert.Equal(t, 100, successCount)
	assert.Equal(t, 100, len(dequeued))
}

// TestMemoryQueue_MixedPriorities_ConcurrentOperations
func TestMemoryQueue_MixedPriorities_ConcurrentOperations(t *testing.T) {
	queue := memory.NewMemoryQueue()
	ctx := context.Background()

	// Enqueue jobs with different priorities
	for i := 0; i < 100; i++ {
		priority := entity.Priority(i % 3)
		job := entity.NewJob(fmt.Sprintf("job-%d", i), priority, nil)
		err := queue.Enqueue(ctx, job)
		require.NoError(t, err)
	}

	// Verify distribution
	high := queue.GetDepth(entity.PriorityHigh)
	med := queue.GetDepth(entity.PriorityMedium)
	low := queue.GetDepth(entity.PriorityLow)

	assert.Equal(t, 100, high+med+low)
	assert.Greater(t, high, 0)
	assert.Greater(t, med, 0)
	assert.Greater(t, low, 0)
}

// TestMemoryQueue_ComplexityRouting_SimpleJob
func TestMemoryQueue_ComplexityRouting_SimpleJob(t *testing.T) {
	config := memory.QueueConfig{
		QueueCapacity:           100,
		MinWorkers:              1,
		MaxWorkers:              1,
		EnableComplexityRouting: true,
		SimpleJobThresholdMs:    20,
		MediumJobThresholdMs:    100,
	}
	queue := memory.NewMemoryQueueWithConfig(config)
	ctx := context.Background()

	// Small payload should be routed to high priority
	simpleJob := entity.NewJob("simple-job", entity.PriorityLow, "small")
	err := queue.Enqueue(ctx, simpleJob)
	require.NoError(t, err)

	// Should be in high priority queue due to complexity routing
	assert.Equal(t, 1, queue.GetDepth(entity.PriorityHigh))
	assert.Equal(t, 0, queue.GetDepth(entity.PriorityMedium))
	assert.Equal(t, 0, queue.GetDepth(entity.PriorityLow))
}

// TestMemoryQueue_ComplexityRouting_MediumJob
func TestMemoryQueue_ComplexityRouting_MediumJob(t *testing.T) {
	config := memory.QueueConfig{
		QueueCapacity:           100,
		MinWorkers:              1,
		MaxWorkers:              1,
		EnableComplexityRouting: true,
		SimpleJobThresholdMs:    20,
		MediumJobThresholdMs:    100,
	}
	queue := memory.NewMemoryQueueWithConfig(config)
	ctx := context.Background()

	// Medium payload should be routed to medium priority
	mediumPayload := string(make([]byte, 500)) // Medium complexity
	mediumJob := entity.NewJob("medium-job", entity.PriorityLow, mediumPayload)
	err := queue.Enqueue(ctx, mediumJob)
	require.NoError(t, err)

	// Should be in medium priority queue due to complexity routing
	assert.Equal(t, 0, queue.GetDepth(entity.PriorityHigh))
	assert.Equal(t, 1, queue.GetDepth(entity.PriorityMedium))
	assert.Equal(t, 0, queue.GetDepth(entity.PriorityLow))
}

// TestMemoryQueue_ComplexityRouting_ComplexJob
func TestMemoryQueue_ComplexityRouting_ComplexJob(t *testing.T) {
	config := memory.QueueConfig{
		QueueCapacity:           100,
		MinWorkers:              1,
		MaxWorkers:              1,
		EnableComplexityRouting: true,
		SimpleJobThresholdMs:    20,
		MediumJobThresholdMs:    100,
	}
	queue := memory.NewMemoryQueueWithConfig(config)
	ctx := context.Background()

	// Large payload should be routed to low priority
	largePayload := string(make([]byte, 2000)) // High complexity
	complexJob := entity.NewJob("complex-job", entity.PriorityHigh, largePayload)
	err := queue.Enqueue(ctx, complexJob)
	require.NoError(t, err)

	// Should be in low priority queue due to complexity routing
	assert.Equal(t, 0, queue.GetDepth(entity.PriorityHigh))
	assert.Equal(t, 0, queue.GetDepth(entity.PriorityMedium))
	assert.Equal(t, 1, queue.GetDepth(entity.PriorityLow))
}

// TestMemoryQueue_ComplexityRouting_Disabled
func TestMemoryQueue_ComplexityRouting_Disabled(t *testing.T) {
	config := memory.QueueConfig{
		QueueCapacity:           100,
		MinWorkers:              1,
		MaxWorkers:              1,
		EnableComplexityRouting: false, // Disabled
	}
	queue := memory.NewMemoryQueueWithConfig(config)
	ctx := context.Background()

	// Job with explicit low priority should stay low priority
	job := entity.NewJob("test-job", entity.PriorityLow, string(make([]byte, 2000)))
	err := queue.Enqueue(ctx, job)
	require.NoError(t, err)

	// Should respect explicit priority when routing is disabled
	assert.Equal(t, 0, queue.GetDepth(entity.PriorityHigh))
	assert.Equal(t, 0, queue.GetDepth(entity.PriorityMedium))
	assert.Equal(t, 1, queue.GetDepth(entity.PriorityLow))
}

// TestMemoryQueue_Backpressure_MemoryLimit
func TestMemoryQueue_Backpressure_MemoryLimit(t *testing.T) {
	config := memory.QueueConfig{
		QueueCapacity:      100,
		MinWorkers:         1,
		MaxWorkers:         1,
		EnableBackpressure: true,
		MaxMemoryMB:        1, // Very low limit
	}
	queue := memory.NewMemoryQueueWithConfig(config)
	ctx := context.Background()

	// Large payload that exceeds memory limit
	largePayload := make([]byte, 2*1024*1024) // 2MB
	job := entity.NewJob("large-job", entity.PriorityHigh, largePayload)

	err := queue.Enqueue(ctx, job)
	assert.Equal(t, port.ErrMemoryLimitExceeded, err)
}

// TestMemoryQueue_Backpressure_QueueSize
func TestMemoryQueue_Backpressure_QueueSize(t *testing.T) {
	config := memory.QueueConfig{
		QueueCapacity:      2, // Very small capacity
		MinWorkers:         1,
		MaxWorkers:         1,
		EnableBackpressure: true,
		MaxMemoryMB:        1000, // High memory limit
	}
	queue := memory.NewMemoryQueueWithConfig(config)
	ctx := context.Background()

	// Fill the queue
	job1 := entity.NewJob("job-1", entity.PriorityHigh, "payload1")
	job2 := entity.NewJob("job-2", entity.PriorityHigh, "payload2")
	job3 := entity.NewJob("job-3", entity.PriorityHigh, "payload3")

	err := queue.Enqueue(ctx, job1)
	require.NoError(t, err)
	err = queue.Enqueue(ctx, job2)
	require.NoError(t, err)

	// Third job should be rejected due to queue size
	err = queue.Enqueue(ctx, job3)
	assert.Equal(t, port.ErrQueueFull, err)
}
