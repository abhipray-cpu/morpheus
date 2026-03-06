// pkg/domain/port/queue_port.go
package port

import (
	"context"

	"github.com/abhipray-cpu/morpheus/pkg/domain/entity"
)

// QueuePort defines the interface for queue implementations
// This is the PRIMARY external dependency interface
type QueuePort interface {
	// Enqueue adds a job to the appropriate priority queue
	Enqueue(ctx context.Context, job *entity.Job) error

	// Dequeue retrieves and removes the next job from specified priority
	Dequeue(ctx context.Context, priority entity.Priority) (*entity.Job, error)

	// GetDepth returns queue length for priority
	GetDepth(priority entity.Priority) int

	// GetStats returns queue statistics
	GetStats() *QueueStats

	// Start begins processing jobs
	Start(ctx context.Context) error

	// Stop gracefully shuts down the queue
	Stop(ctx context.Context) error
}

// QueueStats holds queue metrics
type QueueStats struct {
	HighDepth      int
	MediumDepth    int
	LowDepth       int
	ProcessedCount int64
	FailedCount    int64
	AvgLatencyMs   float64
	MemoryUsageMB  int64
}
