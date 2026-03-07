package entity

import (
	"errors"
	"testing"
	"time"

	"github.com/abhipray-cpu/morpheus/pkg/domain/valueobject"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// ============================================================================
// NewJob Tests
// ============================================================================

func TestJob_NewJob_InitializesCorrectly(t *testing.T) {
	jobID := "test-123"
	priority := PriorityHigh
	payload := map[string]any{"key": "value"}

	job := NewJob(jobID, priority, payload)

	assert.Equal(t, jobID, job.ID())
	assert.Equal(t, priority, job.Priority())
	assert.Equal(t, payload, job.Payload())
	assert.Equal(t, valueobject.StatusPending, job.Status())
	assert.NotZero(t, job.CreatedAt())
	assert.Zero(t, job.StartedAt())
	assert.Zero(t, job.CompletedAt())
	assert.Nil(t, job.Error())
}

func TestJob_NewJob_WithNilPayload(t *testing.T) {
	job := NewJob("test-nil", PriorityMedium, nil)

	assert.Equal(t, "test-nil", job.ID())
	assert.Nil(t, job.Payload())
	assert.Equal(t, valueobject.StatusPending, job.Status())
}

func TestJob_NewJob_WithDifferentPriorities(t *testing.T) {
	tests := []struct {
		name     string
		priority Priority
	}{
		{"Low Priority", PriorityLow},
		{"Medium Priority", PriorityMedium},
		{"High Priority", PriorityHigh},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			job := NewJob("test", tt.priority, "data")
			assert.Equal(t, tt.priority, job.Priority())
		})
	}
}

// ============================================================================
// MarkProcessing Tests
// ============================================================================

func TestJob_MarkProcessing_UpdatesStatus(t *testing.T) {
	job := NewJob("test-1", PriorityHigh, nil)
	require.Equal(t, valueobject.StatusPending, job.Status())

	job.MarkProcessing()

	assert.Equal(t, valueobject.StatusProcessing, job.Status())
	assert.NotZero(t, job.StartedAt())
}

func TestJob_MarkProcessing_SetsStartedAtTime(t *testing.T) {
	job := NewJob("test-1", PriorityHigh, nil)
	beforeMark := time.Now()

	job.MarkProcessing()

	assert.GreaterOrEqual(t, job.StartedAt(), beforeMark)
	assert.LessOrEqual(t, job.StartedAt(), time.Now())
}

func TestJob_MarkProcessing_CanBeCalledMultipleTimes(t *testing.T) {
	job := NewJob("test-1", PriorityHigh, nil)

	job.MarkProcessing()
	firstStart := job.StartedAt()
	time.Sleep(10 * time.Millisecond)
	job.MarkProcessing()
	secondStart := job.StartedAt()

	// Second call should update the time
	assert.Greater(t, secondStart, firstStart)
}

// ============================================================================
// MarkComplete Tests
// ============================================================================

func TestJob_MarkComplete_UpdatesStatusToSuccess(t *testing.T) {
	job := NewJob("test-1", PriorityHigh, nil)

	job.MarkComplete(nil)

	assert.Equal(t, valueobject.StatusSuccess, job.Status())
}

func TestJob_MarkComplete_SetsCompletedAt(t *testing.T) {
	job := NewJob("test-1", PriorityHigh, nil)
	beforeComplete := time.Now()

	job.MarkComplete(nil)

	assert.GreaterOrEqual(t, job.CompletedAt(), beforeComplete)
	assert.LessOrEqual(t, job.CompletedAt(), time.Now())
}

func TestJob_MarkComplete_WithResult(t *testing.T) {
	job := NewJob("test-1", PriorityHigh, nil)
	result := map[string]any{"success": true}

	job.MarkComplete(result)

	assert.Equal(t, valueobject.StatusSuccess, job.Status())
	assert.NotZero(t, job.CompletedAt())
}

// ============================================================================
// MarkFailed Tests
// ============================================================================

func TestJob_MarkFailed_UpdatesStatusToFailed(t *testing.T) {
	job := NewJob("test-1", PriorityHigh, nil)
	testErr := errors.New("test error")

	job.MarkFailed(testErr)

	assert.Equal(t, valueobject.StatusFailed, job.Status())
}

func TestJob_MarkFailed_SetsError(t *testing.T) {
	job := NewJob("test-1", PriorityHigh, nil)
	testErr := errors.New("test error")

	job.MarkFailed(testErr)

	assert.Equal(t, testErr, job.Error())
}

func TestJob_MarkFailed_SetsCompletedAt(t *testing.T) {
	job := NewJob("test-1", PriorityHigh, nil)

	job.MarkFailed(errors.New("test error"))

	assert.NotZero(t, job.CompletedAt())
}

func TestJob_MarkFailed_WithNilError(t *testing.T) {
	job := NewJob("test-1", PriorityHigh, nil)

	job.MarkFailed(nil)

	assert.Equal(t, valueobject.StatusFailed, job.Status())
	assert.Nil(t, job.Error())
	assert.NotZero(t, job.CompletedAt())
}

// ============================================================================
// EstimateComplexity Tests
// ============================================================================

func TestJob_EstimateComplexity_SmallPayload(t *testing.T) {
	job := NewJob("test", PriorityHigh, "small")

	complexity := job.EstimateComplexity()

	assert.Equal(t, 5*time.Millisecond, complexity)
}

func TestJob_EstimateComplexity_MediumPayload(t *testing.T) {
	payload := make([]byte, 1024)
	job := NewJob("test", PriorityHigh, payload)

	complexity := job.EstimateComplexity()

	assert.Equal(t, 50*time.Millisecond, complexity)
}

func TestJob_EstimateComplexity_LargePayload(t *testing.T) {
	payload := make([]byte, 1024*1024)
	job := NewJob("test", PriorityHigh, payload)

	complexity := job.EstimateComplexity()

	assert.Equal(t, 500*time.Millisecond, complexity)
}

func TestJob_EstimateComplexity_VariousPayloadSizes(t *testing.T) {
	tests := []struct {
		name        string
		payload     any
		expectedMin time.Duration
		expectedMax time.Duration
	}{
		{"Empty string", "", 0, 10 * time.Millisecond},
		{"Small byte array", make([]byte, 512), 0, 10 * time.Millisecond},
		{"Medium byte array", make([]byte, 2048), 40 * time.Millisecond, 60 * time.Millisecond},
		{"Large byte array", make([]byte, 2*1024*1024), 400 * time.Millisecond, 600 * time.Millisecond},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			job := NewJob("test", PriorityHigh, tt.payload)
			complexity := job.EstimateComplexity()

			assert.GreaterOrEqual(t, complexity, tt.expectedMin)
			assert.LessOrEqual(t, complexity, tt.expectedMax)
		})
	}
}

// ============================================================================
// State Transition Tests
// ============================================================================

func TestJob_StateTransition_PendingToProcessing(t *testing.T) {
	job := NewJob("test-1", PriorityHigh, nil)
	assert.Equal(t, valueobject.StatusPending, job.Status())

	job.MarkProcessing()
	assert.Equal(t, valueobject.StatusProcessing, job.Status())
}

func TestJob_StateTransition_ProcessingToSuccess(t *testing.T) {
	job := NewJob("test-1", PriorityHigh, nil)
	job.MarkProcessing()
	assert.Equal(t, valueobject.StatusProcessing, job.Status())

	job.MarkComplete(nil)
	assert.Equal(t, valueobject.StatusSuccess, job.Status())
}

func TestJob_StateTransition_ProcessingToFailed(t *testing.T) {
	job := NewJob("test-1", PriorityHigh, nil)
	job.MarkProcessing()
	assert.Equal(t, valueobject.StatusProcessing, job.Status())

	job.MarkFailed(errors.New("error"))
	assert.Equal(t, valueobject.StatusFailed, job.Status())
}

func TestJob_StateTransition_FullLifecycle(t *testing.T) {
	job := NewJob("test-1", PriorityHigh, nil)

	// Pending
	assert.Equal(t, valueobject.StatusPending, job.Status())
	createdAt := job.CreatedAt()

	// Processing — sleep to ensure time advances on low-resolution clocks (e.g. Windows)
	time.Sleep(time.Millisecond)
	job.MarkProcessing()
	assert.Equal(t, valueobject.StatusProcessing, job.Status())
	assert.Greater(t, job.StartedAt(), createdAt)

	// Success
	time.Sleep(time.Millisecond)
	job.MarkComplete(nil)
	assert.Equal(t, valueobject.StatusSuccess, job.Status())
	assert.Greater(t, job.CompletedAt(), job.StartedAt())
}

// ============================================================================
// Getter Tests
// ============================================================================

func TestJob_Getters_ReturnCorrectValues(t *testing.T) {
	jobID := "test-123"
	priority := PriorityMedium
	payload := map[string]any{"key": "value"}
	job := NewJob(jobID, priority, payload)

	assert.Equal(t, jobID, job.ID())
	assert.Equal(t, priority, job.Priority())
	assert.Equal(t, payload, job.Payload())
	assert.Equal(t, valueobject.StatusPending, job.Status())
	assert.NotNil(t, job.CreatedAt())
}

func TestJob_CreatedAt_IsSetToCurrentTime(t *testing.T) {
	before := time.Now()
	job := NewJob("test", PriorityHigh, nil)
	after := time.Now()

	assert.GreaterOrEqual(t, job.CreatedAt(), before)
	assert.LessOrEqual(t, job.CreatedAt(), after)
}

// ============================================================================
// Concurrent Access Tests
// ============================================================================

func TestJob_ConcurrentReads_NoRaceCondition(t *testing.T) {
	job := NewJob("test", PriorityHigh, map[string]string{"data": "value"})
	done := make(chan bool, 10)

	for i := 0; i < 10; i++ {
		go func() {
			_ = job.ID()
			_ = job.Priority()
			_ = job.Payload()
			_ = job.Status()
			_ = job.CreatedAt()
			done <- true
		}()
	}

	for i := 0; i < 10; i++ {
		<-done
	}
}

func TestJob_ConcurrentWriteRead_NoRaceCondition(t *testing.T) {
	job := NewJob("test", PriorityHigh, nil)
	done := make(chan bool, 2)

	// Write goroutine
	go func() {
		job.MarkProcessing()
		time.Sleep(10 * time.Millisecond)
		job.MarkComplete(nil)
		done <- true
	}()

	// Read goroutine
	go func() {
		for i := 0; i < 100; i++ {
			_ = job.Status()
			_ = job.StartedAt()
			_ = job.CompletedAt()
			time.Sleep(1 * time.Millisecond)
		}
		done <- true
	}()

	<-done
	<-done
}

// ============================================================================
// Edge Case Tests
// ============================================================================

func TestJob_NewJob_WithEmptyID(t *testing.T) {
	job := NewJob("", PriorityHigh, nil)
	assert.Equal(t, "", job.ID())
}

func TestJob_NewJob_WithComplexPayload(t *testing.T) {
	payload := struct {
		Name string
		Data map[string]any
	}{
		Name: "test",
		Data: map[string]any{"nested": true},
	}

	job := NewJob("test", PriorityHigh, payload)
	assert.Equal(t, payload, job.Payload())
}

func TestJob_TimestampProgression(t *testing.T) {
	job := NewJob("test", PriorityHigh, nil)
	createdAt := job.CreatedAt()

	time.Sleep(5 * time.Millisecond)
	job.MarkProcessing()
	startedAt := job.StartedAt()

	time.Sleep(5 * time.Millisecond)
	job.MarkComplete(nil)
	completedAt := job.CompletedAt()

	// Verify temporal ordering
	assert.Less(t, createdAt.UnixNano(), startedAt.UnixNano())
	assert.Less(t, startedAt.UnixNano(), completedAt.UnixNano())
}

func TestJob_MarkComplete_ThenMarkFailed_LastStateWins(t *testing.T) {
	job := NewJob("test", PriorityHigh, nil)

	job.MarkComplete(nil)
	assert.Equal(t, valueobject.StatusSuccess, job.Status())

	// Call MarkFailed after MarkComplete
	job.MarkFailed(errors.New("error"))
	assert.Equal(t, valueobject.StatusFailed, job.Status())
	assert.NotNil(t, job.Error())
}
