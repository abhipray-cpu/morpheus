// pkg/adapter/error/dlq.go
package error

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/abhipray-cpu/morpheus/pkg/domain/entity"
	"github.com/abhipray-cpu/morpheus/pkg/domain/port"
)

// Architecture: Secondary Adapter (uses StoragePort for persistence)
// - Dead Letter Queue for failed jobs
// - Persists failures for manual review and retry
// - Supports automatic retry after cooldown
// - Query interface for monitoring

// DLQEntry represents a failed job in the dead letter queue
type DLQEntry struct {
	JobID     string          `json:"job_id"`
	Priority  entity.Priority `json:"priority"`
	Payload   any     `json:"payload"`
	Error     string          `json:"error"`
	Timestamp time.Time       `json:"timestamp"`
	Attempts  int             `json:"attempts"`
	NextRetry *time.Time      `json:"next_retry,omitempty"`
}

// DeadLetterQueue manages failed jobs
type DeadLetterQueue struct {
	storage     port.StoragePort
	retryAfter  time.Duration
	maxAttempts int
}

// DLQConfig holds DLQ configuration
type DLQConfig struct {
	// Storage is the persistence adapter for failed jobs
	Storage port.StoragePort
	// RetryAfter is the cooldown period before retry (default: 5 minutes)
	RetryAfter time.Duration
	// MaxAttempts is max retry attempts for DLQ entries (default: 3)
	MaxAttempts int
}

// NewDeadLetterQueue creates a new dead letter queue
func NewDeadLetterQueue(config DLQConfig) (*DeadLetterQueue, error) {
	if config.Storage == nil {
		return nil, fmt.Errorf("storage is required")
	}

	if config.RetryAfter <= 0 {
		config.RetryAfter = 5 * time.Minute
	}

	if config.MaxAttempts <= 0 {
		config.MaxAttempts = 3
	}

	return &DeadLetterQueue{
		storage:     config.Storage,
		retryAfter:  config.RetryAfter,
		maxAttempts: config.MaxAttempts,
	}, nil
}

// Add adds a failed job to the DLQ
func (dlq *DeadLetterQueue) Add(ctx context.Context, job *entity.Job, err error) error {
	if job == nil {
		return fmt.Errorf("job cannot be nil")
	}

	if err == nil {
		return fmt.Errorf("error cannot be nil")
	}

	// Create DLQ entry
	nextRetry := time.Now().Add(dlq.retryAfter)
	entry := &DLQEntry{
		JobID:     job.ID(),
		Priority:  job.Priority(),
		Payload:   job.Payload(),
		Error:     err.Error(),
		Timestamp: time.Now(),
		Attempts:  1,
		NextRetry: &nextRetry,
	}

	// Check if job already exists in DLQ (for retry tracking)
	key := dlq.buildKey(job.ID())
	existing, loadErr := dlq.storage.Load(ctx, key)
	if loadErr == nil && existing != nil {
		// Update existing entry
		var existingEntry DLQEntry
		if jsonData, ok := existing.([]byte); ok {
			if unmarshalErr := json.Unmarshal(jsonData, &existingEntry); unmarshalErr == nil {
				entry.Attempts = existingEntry.Attempts + 1

				// If max attempts reached, don't schedule next retry
				if entry.Attempts >= dlq.maxAttempts {
					entry.NextRetry = nil
				}
			}
		}
	}

	// Save to storage
	return dlq.storage.Save(ctx, key, entry)
}

// Retry attempts to retry a failed job
func (dlq *DeadLetterQueue) Retry(ctx context.Context, jobID string) (*entity.Job, error) {
	key := dlq.buildKey(jobID)

	// Load entry
	data, err := dlq.storage.Load(ctx, key)
	if err != nil {
		return nil, fmt.Errorf("failed to load DLQ entry: %w", err)
	}

	// Unmarshal entry
	var entry DLQEntry
	jsonData, ok := data.([]byte)
	if !ok {
		return nil, fmt.Errorf("invalid data type in storage")
	}

	if err := json.Unmarshal(jsonData, &entry); err != nil {
		return nil, fmt.Errorf("failed to unmarshal DLQ entry: %w", err)
	}

	// Check if retry is allowed
	if entry.NextRetry != nil && time.Now().Before(*entry.NextRetry) {
		return nil, fmt.Errorf("retry not allowed yet (next retry: %v)", entry.NextRetry)
	}

	if entry.Attempts >= dlq.maxAttempts {
		return nil, fmt.Errorf("max retry attempts (%d) exceeded", dlq.maxAttempts)
	}

	// Remove from DLQ (it will be re-added if it fails again)
	if err := dlq.storage.Delete(ctx, key); err != nil {
		return nil, fmt.Errorf("failed to remove from DLQ: %w", err)
	}

	// Reconstruct the job from DLQ entry
	job := entity.NewJob(entry.JobID, entry.Priority, entry.Payload)
	return job, nil
}

// GetFailed retrieves failed jobs from the DLQ
func (dlq *DeadLetterQueue) GetFailed(ctx context.Context, limit int) ([]*DLQEntry, error) {
	// List all DLQ entries
	keys, err := dlq.storage.List(ctx, "dlq/")
	if err != nil {
		return nil, fmt.Errorf("failed to list DLQ entries: %w", err)
	}

	// Apply limit
	if limit > 0 && len(keys) > limit {
		keys = keys[:limit]
	}

	// Load entries
	entries := make([]*DLQEntry, 0, len(keys))
	for _, key := range keys {
		data, err := dlq.storage.Load(ctx, key)
		if err != nil {
			continue // Skip entries that fail to load
		}

		var entry DLQEntry
		if jsonData, ok := data.([]byte); ok {
			if err := json.Unmarshal(jsonData, &entry); err != nil {
				continue // Skip entries that fail to unmarshal
			}
			entries = append(entries, &entry)
		}
	}

	return entries, nil
}

// GetRetryable retrieves jobs that are ready for retry
func (dlq *DeadLetterQueue) GetRetryable(ctx context.Context, limit int) ([]*entity.Job, error) {
	entries, err := dlq.GetFailed(ctx, 0) // Get all
	if err != nil {
		return nil, err
	}

	now := time.Now()
	jobs := make([]*entity.Job, 0)

	for _, entry := range entries {
		// Check if ready for retry
		if entry.NextRetry != nil && entry.NextRetry.Before(now) && entry.Attempts < dlq.maxAttempts {
			// Reconstruct job
			job := entity.NewJob(entry.JobID, entry.Priority, entry.Payload)
			jobs = append(jobs, job)

			if limit > 0 && len(jobs) >= limit {
				break
			}
		}
	}

	return jobs, nil
}

// Remove removes a job from the DLQ
func (dlq *DeadLetterQueue) Remove(ctx context.Context, jobID string) error {
	key := dlq.buildKey(jobID)
	return dlq.storage.Delete(ctx, key)
}

// Count returns the number of failed jobs in the DLQ
func (dlq *DeadLetterQueue) Count(ctx context.Context) (int, error) {
	keys, err := dlq.storage.List(ctx, "dlq/")
	if err != nil {
		return 0, fmt.Errorf("failed to count DLQ entries: %w", err)
	}
	return len(keys), nil
}

// Clear removes all entries from the DLQ
func (dlq *DeadLetterQueue) Clear(ctx context.Context) error {
	keys, err := dlq.storage.List(ctx, "dlq/")
	if err != nil {
		return fmt.Errorf("failed to list DLQ entries: %w", err)
	}

	for _, key := range keys {
		if err := dlq.storage.Delete(ctx, key); err != nil {
			// Continue deleting other entries even if one fails
			continue
		}
	}

	return nil
}

// buildKey builds a storage key for a job ID
func (dlq *DeadLetterQueue) buildKey(jobID string) string {
	return fmt.Sprintf("dlq/%s", jobID)
}
