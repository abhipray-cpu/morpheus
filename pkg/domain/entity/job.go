package entity

import (
	"encoding/json"
	"time"

	"sync"

	"github.com/abhipray-cpu/morpheus/pkg/domain/valueobject"
)

// Job represents a unit of work in the queue with immutable creation semantics
// and mutable state management for lifecycle tracking.
//
// Job uses value semantics for its exported getters (all return copies/values)
// and internal mutation methods that modify its own state. This pattern allows
// safe concurrent reads after creation while supporting the necessary state
// transitions for job lifecycle management (Pending → Processing → Success/Failed).
type Job struct {
	id          string
	priority    Priority
	payload     any
	status      valueobject.Status
	error       error
	createdAt   time.Time
	startedAt   time.Time
	completedAt time.Time
	mu          sync.RWMutex // Protects all fields for concurrent access
}

// NewJob creates a new job with the given ID, priority, and payload.
// The job starts in StatusPending state with CreatedAt set to current time.
// All time fields except CreatedAt are zero-valued initially.
//
// Example:
//
//	job := NewJob("transform-123", PriorityHigh, data)
//	job.MarkProcessing()
//	// ... do work ...
//	job.MarkComplete(result)
func NewJob(id string, priority Priority, payload any) *Job {
	return &Job{
		id:        id,
		priority:  priority,
		payload:   payload,
		status:    valueobject.StatusPending,
		createdAt: time.Now(),
	}
}

// ID returns the job's unique identifier.
func (j *Job) ID() string {
	j.mu.RLock()
	defer j.mu.RUnlock()
	return j.id
}

// Priority returns the job's priority level.
func (j *Job) Priority() Priority {
	j.mu.RLock()
	defer j.mu.RUnlock()
	return j.priority
}

// Payload returns the job's data payload.
func (j *Job) Payload() any {
	j.mu.RLock()
	defer j.mu.RUnlock()
	return j.payload
}

// Status returns the current job status.
func (j *Job) Status() valueobject.Status {
	j.mu.RLock()
	defer j.mu.RUnlock()
	return j.status
}

// Error returns any error that occurred during processing.
// Returns nil if job succeeded or hasn't completed yet.
func (j *Job) Error() error {
	j.mu.RLock()
	defer j.mu.RUnlock()
	return j.error
}

// CreatedAt returns the time the job was created.
func (j *Job) CreatedAt() time.Time {
	j.mu.RLock()
	defer j.mu.RUnlock()
	return j.createdAt
}

// StartedAt returns the time job processing started.
// Returns zero time if job hasn't started processing.
func (j *Job) StartedAt() time.Time {
	j.mu.RLock()
	defer j.mu.RUnlock()
	return j.startedAt
}

// CompletedAt returns the time job processing completed (success or failure).
// Returns zero time if job hasn't completed.
func (j *Job) CompletedAt() time.Time {
	j.mu.RLock()
	defer j.mu.RUnlock()
	return j.completedAt
}

// MarkProcessing updates the job status to StatusProcessing and sets StartedAt
// to the current time. Can be called multiple times; each call updates StartedAt.
//
// This method should be called when the job begins execution.
func (j *Job) MarkProcessing() {
	j.mu.Lock()
	defer j.mu.Unlock()
	j.status = valueobject.StatusProcessing
	j.startedAt = time.Now()
}

// MarkComplete updates the job status to StatusSuccess and sets CompletedAt
// to the current time. The result parameter is for future use (metadata).
//
// This method should be called when job processing completes successfully.
func (j *Job) MarkComplete(result any) {
	j.mu.Lock()
	defer j.mu.Unlock()
	j.status = valueobject.StatusSuccess
	j.completedAt = time.Now()
}

// MarkFailed updates the job status to StatusFailed, stores the error,
// and sets CompletedAt to the current time.
//
// This method should be called when job processing encounters an error.
// The error parameter can be nil.
func (j *Job) MarkFailed(err error) {
	j.mu.Lock()
	defer j.mu.Unlock()
	j.status = valueobject.StatusFailed
	j.error = err
	j.completedAt = time.Now()
}

// EstimateComplexity returns a time duration estimate for processing this job
// based on the payload size using simple heuristics:
//   - < 1KB: 5ms
//   - 1KB to 1MB: 50ms
//   - > 1MB: 500ms
//
// This is used for queue scheduling and not for actual processing.
func (j *Job) EstimateComplexity() time.Duration {
	j.mu.RLock()
	payload := j.payload
	j.mu.RUnlock()

	size := j.estimatePayloadSize(payload)

	switch {
	case size < 1024:
		return 5 * time.Millisecond
	case size < 1024*1024:
		return 50 * time.Millisecond
	default:
		return 500 * time.Millisecond
	}
} // estimatePayloadSize returns an estimated size in bytes of the job's payload.
// Used internally for complexity estimation.
func (j *Job) estimatePayloadSize(payload any) int {
	switch v := payload.(type) {
	case string:
		return len(v)
	case []byte:
		return len(v)
	case map[string]any:
		// Rough estimate: ~100 bytes per entry
		return len(v) * 100
	default:
		// Default conservative estimate
		return 100
	}
}

// MarshalJSON implements custom JSON marshaling for Job
func (j *Job) MarshalJSON() ([]byte, error) {
	j.mu.RLock()
	defer j.mu.RUnlock()

	type Alias struct {
		ID          string      `json:"id"`
		Priority    Priority    `json:"priority"`
		Payload     any `json:"payload"`
		Status      string      `json:"status"`
		Error       string      `json:"error,omitempty"`
		CreatedAt   time.Time   `json:"createdAt"`
		StartedAt   time.Time   `json:"startedAt,omitempty"`
		CompletedAt time.Time   `json:"completedAt,omitempty"`
	}

	errStr := ""
	if j.error != nil {
		errStr = j.error.Error()
	}

	return marshalJSONStruct(Alias{
		ID:          j.id,
		Priority:    j.priority,
		Payload:     j.payload,
		Status:      j.status.String(),
		Error:       errStr,
		CreatedAt:   j.createdAt,
		StartedAt:   j.startedAt,
		CompletedAt: j.completedAt,
	})
}

// marshalJSONStruct is a helper to properly marshal the alias struct
func marshalJSONStruct(v any) ([]byte, error) {
	return json.Marshal(v)
}

// UnmarshalJSON implements custom JSON unmarshaling for Job
func (j *Job) UnmarshalJSON(data []byte) error {
	j.mu.Lock()
	defer j.mu.Unlock()

	type Alias struct {
		ID          string      `json:"id"`
		Priority    Priority    `json:"priority"`
		Payload     any `json:"payload"`
		Status      string      `json:"status"`
		Error       string      `json:"error"`
		CreatedAt   time.Time   `json:"createdAt"`
		StartedAt   time.Time   `json:"startedAt"`
		CompletedAt time.Time   `json:"completedAt"`
	}

	aux := &Alias{}
	if err := json.Unmarshal(data, &aux); err != nil {
		return err
	}

	j.id = aux.ID
	j.priority = aux.Priority
	j.payload = aux.Payload
	j.createdAt = aux.CreatedAt
	j.startedAt = aux.StartedAt
	j.completedAt = aux.CompletedAt

	if aux.Status != "" {
		// Parse status from string - defaulting to Pending if unknown
		j.status = valueobject.StatusPending
		switch aux.Status {
		case "processing":
			j.status = valueobject.StatusProcessing
		case "success":
			j.status = valueobject.StatusSuccess
		case "failed":
			j.status = valueobject.StatusFailed
		}
	}

	return nil
}
