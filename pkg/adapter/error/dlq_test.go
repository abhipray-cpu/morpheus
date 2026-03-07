// pkg/adapter/error/dlq_test.go
package error

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/abhipray-cpu/morpheus/pkg/adapter/storage/file"
	"github.com/abhipray-cpu/morpheus/pkg/domain/entity"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func setupTestDLQ(t *testing.T) *DeadLetterQueue {
	storage, err := file.NewStorage(t.TempDir())
	require.NoError(t, err)

	config := DLQConfig{
		Storage:     storage,
		RetryAfter:  100 * time.Millisecond,
		MaxAttempts: 3,
	}

	dlq, err := NewDeadLetterQueue(config)
	require.NoError(t, err)
	return dlq
}

func TestNewDeadLetterQueue(t *testing.T) {
	t.Run("Valid config", func(t *testing.T) {
		storage, err := file.NewStorage(t.TempDir())
		require.NoError(t, err)

		config := DLQConfig{
			Storage:     storage,
			RetryAfter:  5 * time.Minute,
			MaxAttempts: 3,
		}

		dlq, err := NewDeadLetterQueue(config)
		assert.NoError(t, err)
		assert.NotNil(t, dlq)
		assert.Equal(t, 5*time.Minute, dlq.retryAfter)
		assert.Equal(t, 3, dlq.maxAttempts)
	})

	t.Run("Missing storage returns error", func(t *testing.T) {
		config := DLQConfig{
			RetryAfter:  5 * time.Minute,
			MaxAttempts: 3,
		}

		dlq, err := NewDeadLetterQueue(config)
		assert.Error(t, err)
		assert.Nil(t, dlq)
		assert.Contains(t, err.Error(), "storage is required")
	})

	t.Run("Default values applied", func(t *testing.T) {
		storage, err := file.NewStorage(t.TempDir())
		require.NoError(t, err)

		config := DLQConfig{
			Storage: storage,
			// RetryAfter and MaxAttempts not set
		}

		dlq, err := NewDeadLetterQueue(config)
		assert.NoError(t, err)
		assert.NotNil(t, dlq)
		assert.Equal(t, 5*time.Minute, dlq.retryAfter)
		assert.Equal(t, 3, dlq.maxAttempts)
	})
}

func TestDLQ_Add(t *testing.T) {
	dlq := setupTestDLQ(t)
	ctx := context.Background()

	t.Run("Add failed job", func(t *testing.T) {
		job := entity.NewJob("job-1", entity.PriorityHigh, map[string]string{"key": "value"})
		testErr := errors.New("job failed")

		err := dlq.Add(ctx, job, testErr)
		assert.NoError(t, err)

		// Verify job was added
		count, err := dlq.Count(ctx)
		assert.NoError(t, err)
		assert.Equal(t, 1, count)
	})

	t.Run("Add nil job returns error", func(t *testing.T) {
		testErr := errors.New("job failed")

		err := dlq.Add(ctx, nil, testErr)
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "job cannot be nil")
	})

	t.Run("Add with nil error returns error", func(t *testing.T) {
		job := entity.NewJob("job-2", entity.PriorityMedium, "data")

		err := dlq.Add(ctx, job, nil)
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "error cannot be nil")
	})

	t.Run("Add same job multiple times increments attempts", func(t *testing.T) {
		job := entity.NewJob("job-3", entity.PriorityLow, "data")
		testErr := errors.New("persistent failure")

		// First failure
		err := dlq.Add(ctx, job, testErr)
		assert.NoError(t, err)

		// Second failure
		err = dlq.Add(ctx, job, testErr)
		assert.NoError(t, err)

		// Third failure
		err = dlq.Add(ctx, job, testErr)
		assert.NoError(t, err)

		// Get the entry and verify attempts
		entries, err := dlq.GetFailed(ctx, 10)
		assert.NoError(t, err)

		found := false
		for _, entry := range entries {
			if entry.JobID == "job-3" {
				found = true
				assert.Equal(t, 3, entry.Attempts)
				assert.Nil(t, entry.NextRetry, "NextRetry should be nil after max attempts")
				break
			}
		}
		assert.True(t, found, "Job should be in DLQ")
	})
}

func TestDLQ_Retry(t *testing.T) {
	t.Run("Retry existing job", func(t *testing.T) {
		dlq := setupTestDLQ(t)
		ctx := context.Background()

		job := entity.NewJob("job-retry-1", entity.PriorityHigh, "data")
		testErr := errors.New("temporary failure")

		// Add to DLQ
		err := dlq.Add(ctx, job, testErr)
		require.NoError(t, err)

		// Wait for retry window
		time.Sleep(150 * time.Millisecond)

		// Retry
		retrievedJob, err := dlq.Retry(ctx, "job-retry-1")
		assert.NoError(t, err)
		assert.NotNil(t, retrievedJob)
		assert.Equal(t, "job-retry-1", retrievedJob.ID())

		// Verify removed from DLQ
		count, err := dlq.Count(ctx)
		assert.NoError(t, err)
		assert.Equal(t, 0, count)
	})

	t.Run("Retry before cooldown returns error", func(t *testing.T) {
		dlq := setupTestDLQ(t)
		ctx := context.Background()

		job := entity.NewJob("job-retry-2", entity.PriorityMedium, "data")
		testErr := errors.New("temporary failure")

		// Add to DLQ
		err := dlq.Add(ctx, job, testErr)
		require.NoError(t, err)

		// Immediate retry (before cooldown)
		retrievedJob, err := dlq.Retry(ctx, "job-retry-2")
		assert.Error(t, err)
		assert.Nil(t, retrievedJob)
		assert.Contains(t, err.Error(), "retry not allowed yet")
	})

	t.Run("Retry non-existent job returns error", func(t *testing.T) {
		dlq := setupTestDLQ(t)
		ctx := context.Background()

		retrievedJob, err := dlq.Retry(ctx, "non-existent")
		assert.Error(t, err)
		assert.Nil(t, retrievedJob)
	})

	t.Run("Retry after max attempts returns error", func(t *testing.T) {
		dlq := setupTestDLQ(t)
		ctx := context.Background()

		job := entity.NewJob("job-retry-3", entity.PriorityLow, "data")
		testErr := errors.New("persistent failure")

		// Add job 3 times to reach max attempts
		for i := 0; i < 3; i++ {
			err := dlq.Add(ctx, job, testErr)
			require.NoError(t, err)
		}

		// Wait for retry window
		time.Sleep(150 * time.Millisecond)

		// Retry should fail (max attempts reached)
		retrievedJob, err := dlq.Retry(ctx, "job-retry-3")
		assert.Error(t, err)
		assert.Nil(t, retrievedJob)
		assert.Contains(t, err.Error(), "max retry attempts")
	})
}

func TestDLQ_GetFailed(t *testing.T) {
	dlq := setupTestDLQ(t)
	ctx := context.Background()

	t.Run("Get failed jobs", func(t *testing.T) {
		// Add multiple failed jobs
		jobs := []*entity.Job{
			entity.NewJob("job-get-1", entity.PriorityHigh, "data1"),
			entity.NewJob("job-get-2", entity.PriorityMedium, "data2"),
			entity.NewJob("job-get-3", entity.PriorityLow, "data3"),
		}

		for _, job := range jobs {
			err := dlq.Add(ctx, job, errors.New("failed"))
			require.NoError(t, err)
		}

		// Get all failed
		entries, err := dlq.GetFailed(ctx, 0)
		assert.NoError(t, err)
		assert.Len(t, entries, 3)

		// Verify all jobs are present
		jobIDs := make(map[string]bool)
		for _, entry := range entries {
			jobIDs[entry.JobID] = true
			assert.NotNil(t, entry.Timestamp)
			assert.NotEmpty(t, entry.Error)
			assert.Greater(t, entry.Attempts, 0)
		}

		assert.True(t, jobIDs["job-get-1"])
		assert.True(t, jobIDs["job-get-2"])
		assert.True(t, jobIDs["job-get-3"])
	})

	t.Run("Get failed with limit", func(t *testing.T) {
		dlq2 := setupTestDLQ(t)

		// Add 5 jobs
		for i := 0; i < 5; i++ {
			job := entity.NewJob(string(rune('a'+i)), entity.PriorityMedium, "data")
			err := dlq2.Add(ctx, job, errors.New("failed"))
			require.NoError(t, err)
		}

		// Get only 3
		entries, err := dlq2.GetFailed(ctx, 3)
		assert.NoError(t, err)
		assert.Len(t, entries, 3)
	})

	t.Run("Get failed from empty DLQ", func(t *testing.T) {
		dlq3 := setupTestDLQ(t)

		entries, err := dlq3.GetFailed(ctx, 10)
		assert.NoError(t, err)
		assert.Empty(t, entries)
	})
}

func TestDLQ_GetRetryable(t *testing.T) {
	t.Run("Get retryable jobs after cooldown", func(t *testing.T) {
		dlq := setupTestDLQ(t)
		ctx := context.Background()

		// Add jobs
		job1 := entity.NewJob("job-retryable-1", entity.PriorityHigh, "data1")
		job2 := entity.NewJob("job-retryable-2", entity.PriorityMedium, "data2")

		err := dlq.Add(ctx, job1, errors.New("failed"))
		require.NoError(t, err)
		err = dlq.Add(ctx, job2, errors.New("failed"))
		require.NoError(t, err)

		// Wait for retry window
		time.Sleep(150 * time.Millisecond)

		// Get retryable
		jobs, err := dlq.GetRetryable(ctx, 0)
		assert.NoError(t, err)
		assert.Len(t, jobs, 2)
	})

	t.Run("No retryable jobs before cooldown", func(t *testing.T) {
		dlq := setupTestDLQ(t)
		ctx := context.Background()

		job := entity.NewJob("job-retryable-3", entity.PriorityHigh, "data")
		err := dlq.Add(ctx, job, errors.New("failed"))
		require.NoError(t, err)

		// Immediate check (before cooldown)
		jobs, err := dlq.GetRetryable(ctx, 0)
		assert.NoError(t, err)
		assert.Empty(t, jobs)
	})

	t.Run("Get retryable with limit", func(t *testing.T) {
		dlq := setupTestDLQ(t)
		ctx := context.Background()

		// Add 5 jobs — use safe alphanumeric IDs (avoid | and other chars invalid on Windows)
		for i := 0; i < 5; i++ {
			job := entity.NewJob(fmt.Sprintf("retryable-limit-%d", i), entity.PriorityMedium, "data")
			err := dlq.Add(ctx, job, errors.New("failed"))
			require.NoError(t, err)
		}

		// Wait for retry window
		time.Sleep(150 * time.Millisecond)

		// Get only 3
		jobs, err := dlq.GetRetryable(ctx, 3)
		assert.NoError(t, err)
		assert.Len(t, jobs, 3)
	})
}

func TestDLQ_Remove(t *testing.T) {
	dlq := setupTestDLQ(t)
	ctx := context.Background()

	t.Run("Remove existing job", func(t *testing.T) {
		job := entity.NewJob("job-remove-1", entity.PriorityHigh, "data")
		err := dlq.Add(ctx, job, errors.New("failed"))
		require.NoError(t, err)

		// Remove
		err = dlq.Remove(ctx, "job-remove-1")
		assert.NoError(t, err)

		// Verify removed
		count, err := dlq.Count(ctx)
		assert.NoError(t, err)
		assert.Equal(t, 0, count)
	})

	t.Run("Remove non-existent job returns error", func(t *testing.T) {
		err := dlq.Remove(ctx, "non-existent")
		assert.Error(t, err)
	})
}

func TestDLQ_Count(t *testing.T) {
	dlq := setupTestDLQ(t)
	ctx := context.Background()

	t.Run("Count empty DLQ", func(t *testing.T) {
		count, err := dlq.Count(ctx)
		assert.NoError(t, err)
		assert.Equal(t, 0, count)
	})

	t.Run("Count after adding jobs", func(t *testing.T) {
		for i := 0; i < 5; i++ {
			job := entity.NewJob(string(rune('c'+i)), entity.PriorityMedium, "data")
			err := dlq.Add(ctx, job, errors.New("failed"))
			require.NoError(t, err)
		}

		count, err := dlq.Count(ctx)
		assert.NoError(t, err)
		assert.Equal(t, 5, count)
	})
}

func TestDLQ_Clear(t *testing.T) {
	dlq := setupTestDLQ(t)
	ctx := context.Background()

	t.Run("Clear DLQ", func(t *testing.T) {
		// Add jobs
		for i := 0; i < 3; i++ {
			job := entity.NewJob(string(rune('d'+i)), entity.PriorityMedium, "data")
			err := dlq.Add(ctx, job, errors.New("failed"))
			require.NoError(t, err)
		}

		// Clear
		err := dlq.Clear(ctx)
		assert.NoError(t, err)

		// Verify empty
		count, err := dlq.Count(ctx)
		assert.NoError(t, err)
		assert.Equal(t, 0, count)
	})

	t.Run("Clear empty DLQ", func(t *testing.T) {
		dlq2 := setupTestDLQ(t)

		err := dlq2.Clear(ctx)
		assert.NoError(t, err)
	})
}

func TestDLQ_IntegrationWithRetry(t *testing.T) {
	t.Run("Full retry workflow", func(t *testing.T) {
		dlq := setupTestDLQ(t)
		ctx := context.Background()

		// Simulate job failure
		job := entity.NewJob("job-workflow-1", entity.PriorityHigh, map[string]string{
			"user":   "alice",
			"action": "transform",
		})
		originalErr := errors.New("database connection timeout")

		// Add to DLQ
		err := dlq.Add(ctx, job, originalErr)
		require.NoError(t, err)

		// Verify in DLQ
		count, err := dlq.Count(ctx)
		require.NoError(t, err)
		assert.Equal(t, 1, count)

		// Get failed jobs for monitoring
		entries, err := dlq.GetFailed(ctx, 10)
		require.NoError(t, err)
		require.Len(t, entries, 1)
		assert.Equal(t, "job-workflow-1", entries[0].JobID)
		assert.Equal(t, "database connection timeout", entries[0].Error)
		assert.Equal(t, 1, entries[0].Attempts)

		// Wait for retry window
		time.Sleep(150 * time.Millisecond)

		// Check retryable
		retryable, err := dlq.GetRetryable(ctx, 10)
		require.NoError(t, err)
		assert.Len(t, retryable, 1)

		// Retry the job
		retriedJob, err := dlq.Retry(ctx, "job-workflow-1")
		require.NoError(t, err)
		assert.NotNil(t, retriedJob)
		assert.Equal(t, job.ID(), retriedJob.ID())

		// Verify removed from DLQ
		count, err = dlq.Count(ctx)
		require.NoError(t, err)
		assert.Equal(t, 0, count)
	})
}

func BenchmarkDLQ_Add(b *testing.B) {
	storage, _ := file.NewStorage(b.TempDir())
	dlq, _ := NewDeadLetterQueue(DLQConfig{
		Storage:     storage,
		RetryAfter:  5 * time.Minute,
		MaxAttempts: 3,
	})

	ctx := context.Background()
	testErr := errors.New("benchmark error")

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		job := entity.NewJob(string(rune('a'+(i%26))), entity.PriorityMedium, "data")
		_ = dlq.Add(ctx, job, testErr)
	}
}

func BenchmarkDLQ_GetFailed(b *testing.B) {
	storage, _ := file.NewStorage(b.TempDir())
	dlq, _ := NewDeadLetterQueue(DLQConfig{
		Storage:     storage,
		RetryAfter:  5 * time.Minute,
		MaxAttempts: 3,
	})

	ctx := context.Background()

	// Pre-populate with 100 jobs
	for i := 0; i < 100; i++ {
		job := entity.NewJob(string(rune('a'+(i%26)))+string(rune('0'+(i/26))), entity.PriorityMedium, "data")
		_ = dlq.Add(ctx, job, errors.New("failed"))
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = dlq.GetFailed(ctx, 10)
	}
}
