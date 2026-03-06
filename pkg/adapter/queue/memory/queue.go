package memory

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/abhipray-cpu/morpheus/pkg/adapter/queue/shared"
	"github.com/abhipray-cpu/morpheus/pkg/domain/entity"
	"github.com/abhipray-cpu/morpheus/pkg/domain/port"
)

// MemoryQueue implements port.QueuePort with in-memory storage
// Uses three priority-based channels for job routing
type MemoryQueue struct {
	// Priority queues - one channel per priority level
	highQueue   chan *entity.Job
	mediumQueue chan *entity.Job
	lowQueue    chan *entity.Job

	// Statistics and state
	stats      *port.QueueStats
	statsMutex sync.RWMutex

	// Worker management
	workerPool *workerPool

	// Lifecycle
	ctx    context.Context
	cancel context.CancelFunc
	wg     sync.WaitGroup

	// Configuration
	config shared.QueueConfig

	// Router for complexity-based routing
	router *shared.PriorityRouter

	// Backpressure management
	backpressure *shared.BackpressureManager

	// Circuit breaker
	breaker *shared.CircuitBreaker
}

// NewMemoryQueue creates a new in-memory queue with default configuration
func NewMemoryQueue() *MemoryQueue {
	return NewMemoryQueueWithConfig(shared.QueueConfig{
		QueueCapacity:           1000,
		MinWorkers:              2,
		MaxWorkers:              100,
		EnableComplexityRouting: false,
		EnableBackpressure:      true,
		MaxMemoryMB:             512,
		EnableCircuitBreaker:    true,
		CircuitBreakerThreshold: 0.8,
	})
}

// NewMemoryQueueWithConfig creates a new in-memory queue with custom configuration
func NewMemoryQueueWithConfig(config shared.QueueConfig) *MemoryQueue {
	return &MemoryQueue{
		highQueue:   make(chan *entity.Job, config.QueueCapacity),
		mediumQueue: make(chan *entity.Job, config.QueueCapacity),
		lowQueue:    make(chan *entity.Job, config.QueueCapacity),
		stats: &port.QueueStats{
			HighDepth:      0,
			MediumDepth:    0,
			LowDepth:       0,
			ProcessedCount: 0,
			FailedCount:    0,
			AvgLatencyMs:   0.0,
			MemoryUsageMB:  0,
		},
		config:       config,
		router:       shared.NewPriorityRouter(config),
		backpressure: shared.NewBackpressureManager(config.QueueCapacity, config.MaxMemoryMB),
		breaker:      shared.NewCircuitBreaker(config.CircuitBreakerThreshold, 10, 5*time.Second),
	}
}

// Enqueue adds a job to the appropriate priority queue
// Returns error if context is cancelled or backpressure is engaged
func (q *MemoryQueue) Enqueue(ctx context.Context, job *entity.Job) error {
	// Check context cancellation
	select {
	case <-ctx.Done():
		return ctx.Err()
	default:
	}

	// Validate job
	if job == nil {
		return fmt.Errorf("job cannot be nil")
	}

	if !job.Priority().IsValid() {
		return fmt.Errorf("invalid job priority: %v", job.Priority())
	}

	// Check backpressure
	if q.config.EnableBackpressure {
		totalDepth := q.GetDepth(entity.PriorityHigh) +
			q.GetDepth(entity.PriorityMedium) +
			q.GetDepth(entity.PriorityLow)

		if q.backpressure.ShouldReject(totalDepth) {
			if q.backpressure.IsMemoryExceeded() {
				return port.ErrMemoryLimitExceeded
			}
			return port.ErrQueueFull
		}
	}

	// Check circuit breaker
	if q.config.EnableCircuitBreaker && q.breaker.IsOpen() {
		return port.ErrCircuitOpen
	}

	// Determine target priority (may use complexity routing)
	targetPriority := job.Priority()
	if q.router != nil && q.config.EnableComplexityRouting {
		targetPriority = q.router.Route(job)
	}

	// Route to appropriate queue
	switch targetPriority {
	case entity.PriorityHigh:
		select {
		case q.highQueue <- job:
			q.incrementDepth(entity.PriorityHigh)
			return nil
		case <-ctx.Done():
			return ctx.Err()
		default:
			return port.ErrQueueFull
		}

	case entity.PriorityMedium:
		select {
		case q.mediumQueue <- job:
			q.incrementDepth(entity.PriorityMedium)
			return nil
		case <-ctx.Done():
			return ctx.Err()
		default:
			return port.ErrQueueFull
		}

	case entity.PriorityLow:
		select {
		case q.lowQueue <- job:
			q.incrementDepth(entity.PriorityLow)
			return nil
		case <-ctx.Done():
			return ctx.Err()
		default:
			return port.ErrQueueFull
		}

	default:
		return fmt.Errorf("unknown priority: %v", targetPriority)
	}
}

// Dequeue retrieves and removes the next job from specified priority queue
// Returns port.ErrQueueEmpty if no jobs are available within timeout
func (q *MemoryQueue) Dequeue(ctx context.Context, priority entity.Priority) (*entity.Job, error) {
	// Validate priority
	if !priority.IsValid() {
		return nil, fmt.Errorf("invalid priority: %v", priority)
	}

	// Select appropriate queue
	var queue chan *entity.Job
	switch priority {
	case entity.PriorityHigh:
		queue = q.highQueue
	case entity.PriorityMedium:
		queue = q.mediumQueue
	case entity.PriorityLow:
		queue = q.lowQueue
	default:
		return nil, fmt.Errorf("unknown priority: %v", priority)
	}

	// Try to dequeue with timeout
	select {
	case job := <-queue:
		q.decrementDepth(priority)
		return job, nil
	case <-ctx.Done():
		return nil, ctx.Err()
	case <-time.After(100 * time.Millisecond):
		// Timeout - no jobs available
		return nil, port.ErrQueueEmpty
	}
}

// GetDepth returns the current queue length for a specific priority
func (q *MemoryQueue) GetDepth(priority entity.Priority) int {
	q.statsMutex.RLock()
	defer q.statsMutex.RUnlock()

	switch priority {
	case entity.PriorityHigh:
		return q.stats.HighDepth
	case entity.PriorityMedium:
		return q.stats.MediumDepth
	case entity.PriorityLow:
		return q.stats.LowDepth
	default:
		return 0
	}
}

// GetStats returns a copy of current queue statistics
func (q *MemoryQueue) GetStats() *port.QueueStats {
	q.statsMutex.RLock()
	defer q.statsMutex.RUnlock()

	// Return a copy to prevent external modification
	statsCopy := *q.stats
	return &statsCopy
}

// Start begins processing jobs with worker pool
// Initializes workers and starts monitoring/scaling routines
func (q *MemoryQueue) Start(ctx context.Context) error {
	q.ctx, q.cancel = context.WithCancel(ctx)

	// Initialize worker pool
	q.workerPool = newWorkerPool(q.config.MinWorkers, q.config.MaxWorkers, q)
	if err := q.workerPool.start(q.ctx); err != nil {
		return fmt.Errorf("failed to start worker pool: %w", err)
	}

	// Start monitoring goroutine
	q.wg.Add(1)
	go q.monitor()

	return nil
}

// Stop gracefully shuts down the queue and all workers
// Waits for in-flight jobs to complete within timeout
func (q *MemoryQueue) Stop(ctx context.Context) error {
	if q.cancel != nil {
		q.cancel()
	}

	// Wait for all workers to finish with timeout
	done := make(chan struct{})
	go func() {
		q.wg.Wait()
		close(done)
	}()

	select {
	case <-done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	case <-time.After(30 * time.Second):
		return fmt.Errorf("shutdown timeout exceeded")
	}
}

// monitor periodically updates stats and performs housekeeping
func (q *MemoryQueue) monitor() {
	defer q.wg.Done()

	ticker := time.NewTicker(1 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-q.ctx.Done():
			return
		case <-ticker.C:
			q.updateMemoryStats()
		}
	}
}

// updateMemoryStats updates memory usage statistics
func (q *MemoryQueue) updateMemoryStats() {
	q.statsMutex.Lock()
	defer q.statsMutex.Unlock()

	// Simple memory estimation (actual implementation would be more sophisticated)
	q.stats.MemoryUsageMB = int64(len(q.highQueue)*8+len(q.mediumQueue)*8+len(q.lowQueue)*8) / (1024 * 1024)
}

// incrementDepth safely increments queue depth for a priority
func (q *MemoryQueue) incrementDepth(priority entity.Priority) {
	q.statsMutex.Lock()
	defer q.statsMutex.Unlock()

	switch priority {
	case entity.PriorityHigh:
		q.stats.HighDepth++
	case entity.PriorityMedium:
		q.stats.MediumDepth++
	case entity.PriorityLow:
		q.stats.LowDepth++
	}
}

// decrementDepth safely decrements queue depth for a priority
func (q *MemoryQueue) decrementDepth(priority entity.Priority) {
	q.statsMutex.Lock()
	defer q.statsMutex.Unlock()

	switch priority {
	case entity.PriorityHigh:
		if q.stats.HighDepth > 0 {
			q.stats.HighDepth--
		}
	case entity.PriorityMedium:
		if q.stats.MediumDepth > 0 {
			q.stats.MediumDepth--
		}
	case entity.PriorityLow:
		if q.stats.LowDepth > 0 {
			q.stats.LowDepth--
		}
	}
}

// updateStats updates processed/failed counts and average latency
func (q *MemoryQueue) updateStats(duration time.Duration, success bool) {
	q.statsMutex.Lock()
	defer q.statsMutex.Unlock()

	if success {
		q.stats.ProcessedCount++
	} else {
		q.stats.FailedCount++
	}

	// Update average latency using exponential moving average
	latencyMs := float64(duration.Milliseconds())
	if q.stats.ProcessedCount+q.stats.FailedCount == 1 {
		q.stats.AvgLatencyMs = latencyMs
	} else {
		q.stats.AvgLatencyMs = (q.stats.AvgLatencyMs * 0.9) + (latencyMs * 0.1)
	}
}

// GetWorkerCount returns the current number of active workers
func (q *MemoryQueue) GetWorkerCount() int {
	if q.workerPool == nil {
		return 0
	}
	return q.workerPool.getWorkerCount()
}

// IsCircuitOpen checks if circuit breaker is open
func (q *MemoryQueue) IsCircuitOpen() bool {
	if q.breaker == nil {
		return false
	}
	return q.breaker.IsOpen()
}
