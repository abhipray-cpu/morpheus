// test/integration/error_handling_integration_test.go
package integration

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/abhipray-cpu/morpheus/pkg/adapter/enrichment/shared"
	errorpkg "github.com/abhipray-cpu/morpheus/pkg/adapter/error"
	"github.com/abhipray-cpu/morpheus/pkg/adapter/storage/file"
	"github.com/abhipray-cpu/morpheus/pkg/domain/entity"
	"github.com/abhipray-cpu/morpheus/pkg/domain/port"
)

// TestErrorHandling_Integration_FullWorkflow tests the complete error handling workflow
// from initial failure through retry, circuit breaker, DLQ, and recovery
func TestErrorHandling_Integration_FullWorkflow(t *testing.T) {
	ctx := context.Background()

	// Setup storage for DLQ
	storage, cleanup := setupTestStorage(t)
	defer cleanup()

	// Setup components
	retry := errorpkg.NewRetryHandler(errorpkg.RetryConfig{
		MaxAttempts:  3,
		InitialDelay: 10 * time.Millisecond,
		MaxDelay:     100 * time.Millisecond,
		Multiplier:   2.0,
	})

	circuit := shared.NewCircuitBreaker(shared.CircuitBreakerConfig{
		FailureThreshold: 3,
		SuccessThreshold: 2,
		Timeout:          100 * time.Millisecond,
	})

	dlq, err := errorpkg.NewDeadLetterQueue(errorpkg.DLQConfig{
		Storage:     storage,
		RetryAfter:  50 * time.Millisecond,
		MaxAttempts: 5,
	})
	if err != nil {
		t.Fatalf("Failed to create DLQ: %v", err)
	}

	coordinator := errorpkg.NewCoordinator(
		errorpkg.DefaultCoordinatorConfig(),
		retry,
		circuit,
		dlq,
	)

	// Test job
	job := createTestJob(t, "test-job-1", entity.PriorityHigh)

	t.Run("Success_After_Transient_Failures", func(t *testing.T) {
		attempts := 0
		err := coordinator.Execute(ctx, job, func(ctx context.Context) error {
			attempts++
			if attempts < 3 {
				return errorpkg.NewRetryableError(errors.New("transient failure"))
			}
			return nil // Success on 3rd attempt
		})

		if err != nil {
			t.Errorf("Expected success after retries, got error: %v", err)
		}
		if attempts != 3 {
			t.Errorf("Expected 3 attempts, got %d", attempts)
		}

		// Verify not in DLQ
		count, _ := dlq.Count(ctx)
		if count != 0 {
			t.Errorf("Expected 0 jobs in DLQ, got %d", count)
		}
	})

	t.Run("Failure_Sends_To_DLQ", func(t *testing.T) {
		job2 := createTestJob(t, "test-job-2", entity.PriorityMedium)

		err := coordinator.Execute(ctx, job2, func(ctx context.Context) error {
			return errorpkg.NewRetryableError(errors.New("persistent failure"))
		})

		if err == nil {
			t.Error("Expected error for persistent failure")
		}

		// Verify job is in DLQ
		time.Sleep(10 * time.Millisecond) // Allow DLQ to process
		count, _ := dlq.Count(ctx)
		if count == 0 {
			t.Error("Expected job in DLQ")
		}

		// Verify we can retrieve from DLQ
		failed, err := dlq.GetFailed(ctx, 10)
		if err != nil {
			t.Fatalf("Failed to get DLQ entries: %v", err)
		}
		if len(failed) == 0 {
			t.Error("Expected failed jobs in DLQ")
		}
	})

	t.Run("DLQ_Retry_After_Cooldown", func(t *testing.T) {
		// Wait for cooldown
		time.Sleep(60 * time.Millisecond)

		// Get retryable jobs
		retryable, err := dlq.GetRetryable(ctx, 10)
		if err != nil {
			t.Fatalf("Failed to get retryable jobs: %v", err)
		}
		if len(retryable) == 0 {
			t.Error("Expected retryable jobs after cooldown")
		}

		// Retry a job
		retriedJob, err := dlq.Retry(ctx, retryable[0].ID())
		if err != nil {
			t.Errorf("Failed to retry job: %v", err)
		}
		if retriedJob == nil {
			t.Error("Expected retried job")
		}
	})

	t.Run("Circuit_Opens_After_Failures", func(t *testing.T) {
		// Create new circuit breaker for this test
		testCircuit := shared.NewCircuitBreaker(shared.CircuitBreakerConfig{
			FailureThreshold: 3,
			SuccessThreshold: 2,
			Timeout:          100 * time.Millisecond,
		})

		testCoordinator := errorpkg.NewCoordinator(
			errorpkg.DefaultCoordinatorConfig(),
			retry,
			testCircuit,
			dlq,
		)

		job3 := createTestJob(t, "test-job-3", entity.PriorityLow)

		// Trigger 3 failures to open circuit
		for i := 0; i < 3; i++ {
			_ = testCoordinator.Execute(ctx, job3, func(ctx context.Context) error {
				return errorpkg.NewRetryableError(errors.New("failure"))
			})
		}

		// Verify circuit is open
		state := testCoordinator.GetCircuitState()
		if state != shared.StateOpen {
			t.Errorf("Expected circuit to be open, got %v", state)
		}

		// Next call should fail immediately
		attempts := 0
		err := testCoordinator.Execute(ctx, job3, func(ctx context.Context) error {
			attempts++
			return nil
		})

		if err == nil {
			t.Error("Expected error when circuit is open")
		}
		if attempts > 0 {
			t.Error("Expected 0 attempts when circuit is open (fail fast)")
		}
	})
}

// TestErrorHandling_Integration_CircuitBreakerRecovery tests circuit breaker
// recovery through half-open state
func TestErrorHandling_Integration_CircuitBreakerRecovery(t *testing.T) {
	ctx := context.Background()

	storage, cleanup := setupTestStorage(t)
	defer cleanup()

	retry := errorpkg.NewRetryHandler(errorpkg.RetryConfig{
		MaxAttempts:  2,
		InitialDelay: 10 * time.Millisecond,
	})

	circuit := shared.NewCircuitBreaker(shared.CircuitBreakerConfig{
		FailureThreshold: 2,
		SuccessThreshold: 2,
		Timeout:          50 * time.Millisecond,
	})

	dlq, _ := errorpkg.NewDeadLetterQueue(errorpkg.DLQConfig{
		Storage:     storage,
		RetryAfter:  100 * time.Millisecond,
		MaxAttempts: 5,
	})

	coordinator := errorpkg.NewCoordinator(
		errorpkg.DefaultCoordinatorConfig(),
		retry,
		circuit,
		dlq,
	)

	job := createTestJob(t, "recovery-job", entity.PriorityHigh)

	// Open the circuit
	for i := 0; i < 2; i++ {
		_ = coordinator.Execute(ctx, job, func(ctx context.Context) error {
			return errors.New("failure")
		})
	}

	if state := coordinator.GetCircuitState(); state != shared.StateOpen {
		t.Fatalf("Expected circuit to be open, got %v", state)
	}

	// Wait for circuit to enter half-open state
	time.Sleep(60 * time.Millisecond)

	// Verify half-open state (may already be closed if timeout passed)
	state := coordinator.GetCircuitState()
	if state != shared.StateHalfOpen && state != shared.StateClosed {
		t.Logf("Circuit state: %v (expected half-open or closed)", state)
	}

	// Successful calls should close the circuit
	successCount := 0
	for i := 0; i < 3; i++ {
		err := coordinator.Execute(ctx, job, func(ctx context.Context) error {
			return nil // Success
		})
		if err == nil {
			successCount++
		}
		time.Sleep(10 * time.Millisecond)
	}

	if successCount < 2 {
		t.Errorf("Expected at least 2 successful calls, got %d", successCount)
	}

	// Circuit should be closed now
	state = coordinator.GetCircuitState()
	if state != shared.StateClosed {
		t.Errorf("Expected circuit to be closed after successes, got %v", state)
	}
}

// TestErrorHandling_Integration_ConcurrentOperations tests coordinator behavior
// under concurrent load
func TestErrorHandling_Integration_ConcurrentOperations(t *testing.T) {
	ctx := context.Background()

	storage, cleanup := setupTestStorage(t)
	defer cleanup()

	retry := errorpkg.NewRetryHandler(errorpkg.RetryConfig{
		MaxAttempts:  3,
		InitialDelay: 5 * time.Millisecond,
	})

	circuit := shared.NewCircuitBreaker(shared.CircuitBreakerConfig{
		FailureThreshold: 10,
		SuccessThreshold: 5,
		Timeout:          100 * time.Millisecond,
	})

	dlq, _ := errorpkg.NewDeadLetterQueue(errorpkg.DLQConfig{
		Storage:     storage,
		MaxAttempts: 5,
		RetryAfter:  50 * time.Millisecond,
	})

	coordinator := errorpkg.NewCoordinator(
		errorpkg.DefaultCoordinatorConfig(),
		retry,
		circuit,
		dlq,
	)

	const concurrency = 20
	const jobsPerWorker = 10

	var wg sync.WaitGroup
	var successCount, failureCount int64

	for i := 0; i < concurrency; i++ {
		wg.Add(1)
		go func(workerID int) {
			defer wg.Done()

			for j := 0; j < jobsPerWorker; j++ {
				job := createTestJob(t, fmt.Sprintf("concurrent-job-%d-%d", workerID, j), entity.PriorityMedium)

				err := coordinator.Execute(ctx, job, func(ctx context.Context) error {
					// 70% success rate
					if (workerID+j)%10 < 7 {
						return nil
					}
					return errorpkg.NewRetryableError(errors.New("random failure"))
				})

				if err == nil {
					atomic.AddInt64(&successCount, 1)
				} else {
					atomic.AddInt64(&failureCount, 1)
				}
			}
		}(i)
	}

	wg.Wait()

	totalOps := int64(concurrency * jobsPerWorker)
	t.Logf("Concurrent operations: %d total, %d success, %d failure",
		totalOps, successCount, failureCount)

	if successCount == 0 {
		t.Error("Expected some successful operations")
	}

	// Verify DLQ has failed jobs
	time.Sleep(50 * time.Millisecond) // Allow DLQ to process
	dlqCount, _ := dlq.Count(ctx)
	if dlqCount == 0 && failureCount > 0 {
		t.Error("Expected failed jobs in DLQ")
	}
	t.Logf("DLQ contains %d failed jobs", dlqCount)
}

// TestErrorHandling_Integration_ContextCancellation tests proper context handling
func TestErrorHandling_Integration_ContextCancellation(t *testing.T) {
	storage, cleanup := setupTestStorage(t)
	defer cleanup()

	retry := errorpkg.NewRetryHandler(errorpkg.RetryConfig{
		MaxAttempts:  10, // Many retries
		InitialDelay: 50 * time.Millisecond,
	})

	circuit := shared.NewCircuitBreaker(shared.CircuitBreakerConfig{
		FailureThreshold: 10,
		SuccessThreshold: 5,
		Timeout:          1 * time.Second,
	})

	dlq, _ := errorpkg.NewDeadLetterQueue(errorpkg.DLQConfig{
		Storage:     storage,
		MaxAttempts: 5,
		RetryAfter:  100 * time.Millisecond,
	})

	coordinator := errorpkg.NewCoordinator(
		errorpkg.DefaultCoordinatorConfig(),
		retry,
		circuit,
		dlq,
	)

	job := createTestJob(t, "cancellation-job", entity.PriorityHigh)

	// Create context with timeout
	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()

	attempts := int64(0)
	start := time.Now()

	err := coordinator.Execute(ctx, job, func(ctx context.Context) error {
		atomic.AddInt64(&attempts, 1)
		return errorpkg.NewRetryableError(errors.New("always fails"))
	})

	duration := time.Since(start)

	if err == nil {
		t.Error("Expected error due to context cancellation")
	}

	if !errors.Is(err, context.DeadlineExceeded) && ctx.Err() == nil {
		t.Logf("Error: %v (expected context deadline exceeded)", err)
	}

	// Should stop retrying when context is cancelled
	if duration > 150*time.Millisecond {
		t.Errorf("Execution took too long (%v), should stop on context cancellation", duration)
	}

	t.Logf("Attempts made before cancellation: %d (duration: %v)", attempts, duration)
}

// TestErrorHandling_Integration_NonRetriableErrors tests that non-retriable errors
// skip retry logic but still go to DLQ
func TestErrorHandling_Integration_NonRetriableErrors(t *testing.T) {
	ctx := context.Background()

	storage, cleanup := setupTestStorage(t)
	defer cleanup()

	retry := errorpkg.NewRetryHandler(errorpkg.RetryConfig{
		MaxAttempts:  5,
		InitialDelay: 10 * time.Millisecond,
	})

	circuit := shared.NewCircuitBreaker(shared.CircuitBreakerConfig{
		FailureThreshold: 10,
		SuccessThreshold: 5,
		Timeout:          100 * time.Millisecond,
	})

	dlq, _ := errorpkg.NewDeadLetterQueue(errorpkg.DLQConfig{
		Storage:     storage,
		MaxAttempts: 5,
		RetryAfter:  50 * time.Millisecond,
	})

	coordinator := errorpkg.NewCoordinator(
		errorpkg.DefaultCoordinatorConfig(),
		retry,
		circuit,
		dlq,
	)

	job := createTestJob(t, "non-retriable-job", entity.PriorityHigh)

	attempts := 0
	start := time.Now()

	err := coordinator.Execute(ctx, job, func(ctx context.Context) error {
		attempts++
		return errorpkg.NewNonRetryableError(errors.New("validation error"))
	})

	duration := time.Since(start)

	if err == nil {
		t.Error("Expected error for non-retriable failure")
	}

	// Should not retry
	if attempts != 1 {
		t.Errorf("Expected 1 attempt (no retries), got %d", attempts)
	}

	// Should fail fast (no retry delays)
	if duration > 50*time.Millisecond {
		t.Errorf("Non-retriable error took too long (%v), should fail fast", duration)
	}

	// Should still go to DLQ
	time.Sleep(10 * time.Millisecond)
	count, _ := dlq.Count(ctx)
	if count == 0 {
		t.Error("Expected non-retriable failure in DLQ")
	}
}

// TestErrorHandling_Integration_PartiallyDisabledFeatures tests coordinator with
// some features disabled
func TestErrorHandling_Integration_PartiallyDisabledFeatures(t *testing.T) {
	ctx := context.Background()

	storage, cleanup := setupTestStorage(t)
	defer cleanup()

	retry := errorpkg.NewRetryHandler(errorpkg.RetryConfig{
		MaxAttempts:  3,
		InitialDelay: 10 * time.Millisecond,
	})

	circuit := shared.NewCircuitBreaker(shared.CircuitBreakerConfig{
		FailureThreshold: 5,
		SuccessThreshold: 2,
		Timeout:          100 * time.Millisecond,
	})

	dlq, _ := errorpkg.NewDeadLetterQueue(errorpkg.DLQConfig{
		Storage:     storage,
		MaxAttempts: 5,
		RetryAfter:  50 * time.Millisecond,
	})

	t.Run("Only_Retry_Enabled", func(t *testing.T) {
		config := errorpkg.CoordinatorConfig{
			EnableRetry:   true,
			EnableCircuit: false,
			EnableDLQ:     false,
		}
		coordinator := errorpkg.NewCoordinator(config, retry, circuit, dlq)

		job := createTestJob(t, "retry-only-job", entity.PriorityHigh)
		attempts := 0

		err := coordinator.Execute(ctx, job, func(ctx context.Context) error {
			attempts++
			if attempts < 2 {
				return errorpkg.NewRetryableError(errors.New("transient"))
			}
			return nil
		})

		if err != nil {
			t.Errorf("Expected success after retry, got error: %v", err)
		}
		if attempts != 2 {
			t.Errorf("Expected 2 attempts, got %d", attempts)
		}
	})

	t.Run("Only_Circuit_Enabled", func(t *testing.T) {
		config := errorpkg.CoordinatorConfig{
			EnableRetry:   false,
			EnableCircuit: true,
			EnableDLQ:     false,
		}

		testCircuit := shared.NewCircuitBreaker(shared.CircuitBreakerConfig{
			FailureThreshold: 2,
			SuccessThreshold: 2,
			Timeout:          50 * time.Millisecond,
		})

		coordinator := errorpkg.NewCoordinator(config, retry, testCircuit, dlq)

		job := createTestJob(t, "circuit-only-job", entity.PriorityHigh)

		// Should not retry (retry disabled)
		attempts := 0
		_ = coordinator.Execute(ctx, job, func(ctx context.Context) error {
			attempts++
			return errors.New("failure")
		})

		if attempts != 1 {
			t.Errorf("Expected 1 attempt (no retry), got %d", attempts)
		}
	})

	t.Run("Only_DLQ_Enabled", func(t *testing.T) {
		config := errorpkg.CoordinatorConfig{
			EnableRetry:   false,
			EnableCircuit: false,
			EnableDLQ:     true,
		}
		coordinator := errorpkg.NewCoordinator(config, retry, circuit, dlq)

		job := createTestJob(t, "dlq-only-job", entity.PriorityHigh)

		err := coordinator.Execute(ctx, job, func(ctx context.Context) error {
			return errors.New("failure")
		})

		if err == nil {
			t.Error("Expected error")
		}

		// Should go to DLQ
		time.Sleep(10 * time.Millisecond)
		count, _ := dlq.Count(ctx)
		if count == 0 {
			t.Error("Expected job in DLQ")
		}
	})

	t.Run("All_Disabled", func(t *testing.T) {
		config := errorpkg.CoordinatorConfig{
			EnableRetry:   false,
			EnableCircuit: false,
			EnableDLQ:     false,
		}
		coordinator := errorpkg.NewCoordinator(config, retry, circuit, dlq)

		job := createTestJob(t, "none-enabled-job", entity.PriorityHigh)
		attempts := 0

		err := coordinator.Execute(ctx, job, func(ctx context.Context) error {
			attempts++
			return errors.New("failure")
		})

		if err == nil {
			t.Error("Expected error")
		}
		if attempts != 1 {
			t.Errorf("Expected 1 attempt (direct execution), got %d", attempts)
		}
	})
}

// TestErrorHandling_Integration_ExecuteWithResult tests the ExecuteWithResult method
func TestErrorHandling_Integration_ExecuteWithResult(t *testing.T) {
	ctx := context.Background()

	storage, cleanup := setupTestStorage(t)
	defer cleanup()

	retry := errorpkg.NewRetryHandler(errorpkg.RetryConfig{
		MaxAttempts:  3,
		InitialDelay: 10 * time.Millisecond,
	})

	circuit := shared.NewCircuitBreaker(shared.CircuitBreakerConfig{
		FailureThreshold: 5,
		SuccessThreshold: 2,
		Timeout:          100 * time.Millisecond,
	})

	dlq, _ := errorpkg.NewDeadLetterQueue(errorpkg.DLQConfig{
		Storage:     storage,
		MaxAttempts: 5,
		RetryAfter:  50 * time.Millisecond,
	})

	coordinator := errorpkg.NewCoordinator(
		errorpkg.DefaultCoordinatorConfig(),
		retry,
		circuit,
		dlq,
	)

	job := createTestJob(t, "result-job", entity.PriorityHigh)

	t.Run("Success_Returns_Result", func(t *testing.T) {
		expectedResult := map[string]any{"data": "test", "count": 42}

		result, err := coordinator.ExecuteWithResult(ctx, job, func(ctx context.Context) (any, error) {
			return expectedResult, nil
		})

		if err != nil {
			t.Errorf("Expected success, got error: %v", err)
		}

		resultMap, ok := result.(map[string]any)
		if !ok {
			t.Fatalf("Expected map result, got %T", result)
		}

		if resultMap["data"] != "test" || resultMap["count"] != 42 {
			t.Errorf("Result mismatch: %v", resultMap)
		}
	})

	t.Run("Success_After_Retry_Returns_Result", func(t *testing.T) {
		attempts := 0

		result, err := coordinator.ExecuteWithResult(ctx, job, func(ctx context.Context) (any, error) {
			attempts++
			if attempts < 2 {
				return nil, errorpkg.NewRetryableError(errors.New("transient"))
			}
			return "success-value", nil
		})

		if err != nil {
			t.Errorf("Expected success after retry, got error: %v", err)
		}
		if result != "success-value" {
			t.Errorf("Expected 'success-value', got %v", result)
		}
		if attempts != 2 {
			t.Errorf("Expected 2 attempts, got %d", attempts)
		}
	})

	t.Run("Failure_Returns_Nil_Result", func(t *testing.T) {
		result, err := coordinator.ExecuteWithResult(ctx, job, func(ctx context.Context) (any, error) {
			return nil, errors.New("persistent failure")
		})

		if err == nil {
			t.Error("Expected error")
		}
		if result != nil {
			t.Errorf("Expected nil result on failure, got %v", result)
		}
	})
}

// TestErrorHandling_Integration_MonitoringMethods tests the coordinator's monitoring methods
func TestErrorHandling_Integration_MonitoringMethods(t *testing.T) {
	ctx := context.Background()

	storage, cleanup := setupTestStorage(t)
	defer cleanup()

	retry := errorpkg.NewRetryHandler(errorpkg.RetryConfig{
		MaxAttempts:  2,
		InitialDelay: 10 * time.Millisecond,
	})

	circuit := shared.NewCircuitBreaker(shared.CircuitBreakerConfig{
		FailureThreshold: 2,
		SuccessThreshold: 2,
		Timeout:          50 * time.Millisecond,
	})

	dlq, _ := errorpkg.NewDeadLetterQueue(errorpkg.DLQConfig{
		Storage:     storage,
		MaxAttempts: 5,
		RetryAfter:  50 * time.Millisecond,
	})

	coordinator := errorpkg.NewCoordinator(
		errorpkg.DefaultCoordinatorConfig(),
		retry,
		circuit,
		dlq,
	)

	job := createTestJob(t, "monitoring-job", entity.PriorityHigh)

	// Initial state
	state := coordinator.GetCircuitState()
	if state != shared.StateClosed {
		t.Errorf("Expected initial circuit state to be closed, got %v", state)
	}

	dlqCount, err := coordinator.GetDLQCount(ctx)
	if err != nil {
		t.Errorf("Failed to get DLQ count: %v", err)
	}
	if dlqCount != 0 {
		t.Errorf("Expected initial DLQ count to be 0, got %d", dlqCount)
	}

	// Add some failures
	for i := 0; i < 3; i++ {
		_ = coordinator.Execute(ctx, job, func(ctx context.Context) error {
			return errors.New("failure")
		})
	}

	// Check DLQ count increased
	time.Sleep(20 * time.Millisecond)
	dlqCount, _ = coordinator.GetDLQCount(ctx)
	if dlqCount == 0 {
		t.Error("Expected DLQ count > 0 after failures")
	}
	t.Logf("DLQ count after failures: %d", dlqCount)

	// Circuit should be open
	state = coordinator.GetCircuitState()
	if state != shared.StateOpen {
		t.Logf("Expected circuit to be open, got %v", state)
	}
}

// Helper functions

func setupTestStorage(t *testing.T) (port.StoragePort, func()) {
	t.Helper()

	tmpDir := t.TempDir()

	storage, err := file.NewStorage(tmpDir)
	if err != nil {
		t.Fatalf("Failed to create test storage: %v", err)
	}

	cleanup := func() {
		// Cleanup handled by t.TempDir()
	}

	return storage, cleanup
}

func createTestJob(t *testing.T, id string, priority entity.Priority) *entity.Job {
	t.Helper()

	job := entity.NewJob(id, priority, "test-payload")
	return job
}
