package memory

import (
	"context"
	"sync"
	"time"

	"github.com/abhipray-cpu/morpheus/pkg/domain/entity"
)

// worker represents a single worker goroutine that processes jobs
type worker struct {
	id    int
	queue *MemoryQueue
	ctx   context.Context
	wg    *sync.WaitGroup
}

// workerPool manages a dynamic pool of workers with auto-scaling
type workerPool struct {
	workers       []*worker
	workersMutex  sync.RWMutex
	minWorkers    int
	maxWorkers    int
	queue         *MemoryQueue
	scaleInterval time.Duration
	idleTimeout   time.Duration
	scalingActive bool
}

// newWorkerPool creates a new worker pool with specified min/max workers
func newWorkerPool(minWorkers, maxWorkers int, queue *MemoryQueue) *workerPool {
	return &workerPool{
		workers:       make([]*worker, 0, minWorkers),
		minWorkers:    minWorkers,
		maxWorkers:    maxWorkers,
		queue:         queue,
		scaleInterval: 1 * time.Second,
		idleTimeout:   5 * time.Second,
		scalingActive: false,
	}
}

// start initializes the worker pool and starts scaling monitor
func (wp *workerPool) start(ctx context.Context) error {
	// Start minimum number of workers
	for i := 0; i < wp.minWorkers; i++ {
		if err := wp.addWorker(ctx); err != nil {
			return err
		}
	}

	// Start dynamic scaling monitor
	go wp.monitorAndScale(ctx)

	return nil
}

// addWorker creates and starts a new worker goroutine
func (wp *workerPool) addWorker(ctx context.Context) error {
	wp.workersMutex.Lock()

	// Check if we've reached max
	if len(wp.workers) >= wp.maxWorkers {
		wp.workersMutex.Unlock()
		return nil
	}

	id := len(wp.workers)
	wp.workersMutex.Unlock()

	w := &worker{
		id:    id,
		queue: wp.queue,
		ctx:   ctx,
		wg:    &wp.queue.wg,
	}

	// Add to workers list
	wp.workersMutex.Lock()
	wp.workers = append(wp.workers, w)
	wp.workersMutex.Unlock()

	// Start worker goroutine
	wp.queue.wg.Add(1)
	go w.run()

	return nil
}

// removeWorker stops and removes the last worker
func (wp *workerPool) removeWorker() {
	wp.workersMutex.Lock()
	defer wp.workersMutex.Unlock()

	if len(wp.workers) <= wp.minWorkers {
		return
	}

	// Remove last worker
	if len(wp.workers) > 0 {
		wp.workers = wp.workers[:len(wp.workers)-1]
	}
}

// getWorkerCount returns current number of active workers
func (wp *workerPool) getWorkerCount() int {
	wp.workersMutex.RLock()
	defer wp.workersMutex.RUnlock()
	return len(wp.workers)
}

// monitorAndScale periodically checks load and adjusts worker count
func (wp *workerPool) monitorAndScale(ctx context.Context) {
	ticker := time.NewTicker(wp.scaleInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			wp.scaleBasedOnLoad()
		}
	}
}

// scaleBasedOnLoad adjusts worker count based on queue depth
func (wp *workerPool) scaleBasedOnLoad() {
	stats := wp.queue.GetStats()
	totalDepth := stats.HighDepth + stats.MediumDepth + stats.LowDepth
	currentWorkers := wp.getWorkerCount()

	// Scale up if queue is backing up
	if totalDepth > currentWorkers*10 && currentWorkers < wp.maxWorkers {
		workersToAdd := minInt(totalDepth/10, wp.maxWorkers-currentWorkers)
		for i := 0; i < workersToAdd; i++ {
			_ = wp.addWorker(wp.queue.ctx)
		}
	}

	// Scale down if idle
	if totalDepth == 0 && currentWorkers > wp.minWorkers {
		wp.removeWorker()
	}
}

// run executes the worker's job processing loop
func (w *worker) run() {
	defer w.wg.Done()

	for {
		select {
		case <-w.ctx.Done():
			return
		default:
			w.processNextJob()
		}
	}
}

// processNextJob attempts to dequeue and process a job
func (w *worker) processNextJob() {
	// Try priorities in order: High, Medium, Low
	priorities := []entity.Priority{
		entity.PriorityHigh,
		entity.PriorityMedium,
		entity.PriorityLow,
	}

	for _, priority := range priorities {
		job, err := w.queue.Dequeue(w.ctx, priority)
		if err == nil {
			w.executeJob(job)
			return
		}
	}

	// If no jobs, sleep briefly to prevent busy-waiting
	time.Sleep(10 * time.Millisecond)
}

// executeJob processes a job and updates statistics
func (w *worker) executeJob(job *entity.Job) {
	startTime := time.Now()

	// Mark job as processing
	job.MarkProcessing()

	// Execute job processing based on payload size and complexity estimate
	// Phase 2 behavior: Simulate realistic work based on job complexity
	// Phase 3 will integrate with actual transformers
	complexity := job.EstimateComplexity()

	// Sleep proportional to estimated complexity to simulate work
	// This ensures realistic benchmarking and stress testing
	time.Sleep(complexity / 2) // Half the estimate for actual execution

	// Mark job complete with success
	// Note: In Phase 3, this will be replaced with actual transformer execution
	job.MarkComplete(nil)

	// Update stats with actual execution time
	duration := time.Since(startTime)
	w.queue.updateStats(duration, true)
}

// minInt returns the minimum of two integers
func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}
