// pkg/adapter/error/coordinator_test.go
package error

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/abhipray-cpu/morpheus/pkg/adapter/enrichment/shared"
	"github.com/abhipray-cpu/morpheus/pkg/adapter/storage/file"
	"github.com/abhipray-cpu/morpheus/pkg/domain/entity"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestCoordinator_Execute_Success tests successful execution on first attempt
func TestCoordinator_Execute_Success(t *testing.T) {
	// Arrange: Setup coordinator with all components
	storage, err := file.NewStorage(t.TempDir())
	require.NoError(t, err)

	dlq, err := NewDeadLetterQueue(DLQConfig{
		Storage:     storage,
		RetryAfter:  1 * time.Minute,
		MaxAttempts: 3,
	})
	require.NoError(t, err)

	retry := NewRetryHandler(RetryConfig{
		MaxAttempts:   3,
		InitialDelay:  10 * time.Millisecond,
		MaxDelay:      100 * time.Millisecond,
		Multiplier:    2.0,
		JitterEnabled: false,
	})

	circuit := shared.NewCircuitBreaker(shared.CircuitBreakerConfig{
		FailureThreshold: 5,
		SuccessThreshold: 2,
		Timeout:          30 * time.Second,
		Name:             "test-circuit",
	})

	coordinator := NewCoordinator(CoordinatorConfig{
		EnableRetry:   true,
		EnableCircuit: true,
		EnableDLQ:     true,
	}, retry, circuit, dlq)

	// Act: Execute a function that succeeds immediately
	job := entity.NewJob("test-success-1", entity.PriorityHigh, map[string]string{"key": "value"})
	attempts := 0

	err = coordinator.Execute(context.Background(), job, func(ctx context.Context) error {
		attempts++
		return nil // Success on first try
	})

	// Assert: Should succeed without retries or DLQ
	assert.NoError(t, err)
	assert.Equal(t, 1, attempts, "Should only execute once")

	// Verify no DLQ entry
	count, err := dlq.Count(context.Background())
	require.NoError(t, err)
	assert.Equal(t, 0, count, "Should not add successful job to DLQ")
}

// TestCoordinator_Execute_SuccessAfterRetry tests retry on transient failure
func TestCoordinator_Execute_SuccessAfterRetry(t *testing.T) {
	// Arrange
	storage, _ := file.NewStorage(t.TempDir())
	dlq, _ := NewDeadLetterQueue(DLQConfig{Storage: storage})
	retry := NewRetryHandler(RetryConfig{
		MaxAttempts:   3,
		InitialDelay:  10 * time.Millisecond,
		MaxDelay:      100 * time.Millisecond,
		Multiplier:    2.0,
		JitterEnabled: false,
	})
	circuit := shared.NewCircuitBreaker(shared.DefaultCircuitBreakerConfig("test"))

	coordinator := NewCoordinator(CoordinatorConfig{
		EnableRetry:   true,
		EnableCircuit: true,
		EnableDLQ:     true,
	}, retry, circuit, dlq)

	// Act: Fail twice, succeed on third attempt
	job := entity.NewJob("test-retry-1", entity.PriorityMedium, "data")
	attempts := 0

	err := coordinator.Execute(context.Background(), job, func(ctx context.Context) error {
		attempts++
		if attempts < 3 {
			return NewRetryableError(errors.New("transient failure"))
		}
		return nil // Success on third attempt
	})

	// Assert: Should succeed after retries
	assert.NoError(t, err)
	assert.Equal(t, 3, attempts, "Should retry twice then succeed")

	// Verify no DLQ entry (job eventually succeeded)
	count, _ := dlq.Count(context.Background())
	assert.Equal(t, 0, count)
}

// TestCoordinator_Execute_SendsToDLQ tests DLQ integration
func TestCoordinator_Execute_SendsToDLQ(t *testing.T) {
	// Arrange
	storage, _ := file.NewStorage(t.TempDir())
	dlq, _ := NewDeadLetterQueue(DLQConfig{Storage: storage})
	retry := NewRetryHandler(RetryConfig{
		MaxAttempts:   3,
		InitialDelay:  10 * time.Millisecond,
		MaxDelay:      100 * time.Millisecond,
		Multiplier:    2.0,
		JitterEnabled: false,
	})
	circuit := shared.NewCircuitBreaker(shared.DefaultCircuitBreakerConfig("test"))

	coordinator := NewCoordinator(CoordinatorConfig{
		EnableRetry:   true,
		EnableCircuit: true,
		EnableDLQ:     true,
	}, retry, circuit, dlq)

	// Act: Fail all retry attempts
	job := entity.NewJob("test-dlq-1", entity.PriorityLow, "data")
	persistentErr := errors.New("persistent failure")
	attempts := 0

	err := coordinator.Execute(context.Background(), job, func(ctx context.Context) error {
		attempts++
		return NewRetryableError(persistentErr)
	})

	// Assert: Should fail after all retries
	assert.Error(t, err)
	assert.Equal(t, 3, attempts, "Should attempt max retries")

	// Verify job was added to DLQ
	count, _ := dlq.Count(context.Background())
	assert.Equal(t, 1, count, "Should add failed job to DLQ")

	// Verify DLQ entry details
	entries, _ := dlq.GetFailed(context.Background(), 10)
	require.Len(t, entries, 1)
	assert.Equal(t, "test-dlq-1", entries[0].JobID)
	assert.Contains(t, entries[0].Error, "persistent failure")
}

// TestCoordinator_Execute_CircuitOpen tests circuit breaker preventing execution
func TestCoordinator_Execute_CircuitOpen(t *testing.T) {
	// Arrange: Open the circuit by exceeding failure threshold
	storage, _ := file.NewStorage(t.TempDir())
	dlq, _ := NewDeadLetterQueue(DLQConfig{Storage: storage})
	retry := NewRetryHandler(RetryConfig{
		MaxAttempts:   1, // Only 1 attempt per circuit call
		InitialDelay:  10 * time.Millisecond,
		MaxDelay:      100 * time.Millisecond,
		Multiplier:    2.0,
		JitterEnabled: false,
	})
	circuit := shared.NewCircuitBreaker(shared.CircuitBreakerConfig{
		FailureThreshold: 3,
		SuccessThreshold: 2,
		Timeout:          100 * time.Millisecond,
		Name:             "test-open-circuit",
	})

	coordinator := NewCoordinator(CoordinatorConfig{
		EnableRetry:   true,
		EnableCircuit: true,
		EnableDLQ:     true,
	}, retry, circuit, dlq)

	ctx := context.Background()

	// Open the circuit by failing 3 times
	for i := 0; i < 3; i++ {
		job := entity.NewJob("open-circuit-"+string(rune('a'+i)), entity.PriorityHigh, "data")
		_ = coordinator.Execute(ctx, job, func(ctx context.Context) error {
			return NewRetryableError(errors.New("failure"))
		})
	}

	// Act: Try to execute with circuit open
	job := entity.NewJob("test-circuit-open", entity.PriorityHigh, "data")
	attempts := 0

	err := coordinator.Execute(ctx, job, func(ctx context.Context) error {
		attempts++
		return nil // Would succeed if called
	})

	// Assert: Should fail immediately due to open circuit
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "circuit open")
	assert.Equal(t, 0, attempts, "Should not execute when circuit is open")

	// Job should still be added to DLQ
	entries, _ := dlq.GetFailed(ctx, 10)
	found := false
	for _, entry := range entries {
		if entry.JobID == "test-circuit-open" {
			found = true
			break
		}
	}
	assert.True(t, found, "Should add to DLQ even when circuit is open")
}

// TestCoordinator_Execute_CircuitHalfOpen tests half-open circuit recovery
func TestCoordinator_Execute_CircuitHalfOpen(t *testing.T) {
	// Arrange: Create circuit that opens quickly
	storage, _ := file.NewStorage(t.TempDir())
	dlq, _ := NewDeadLetterQueue(DLQConfig{Storage: storage})
	retry := NewRetryHandler(RetryConfig{
		MaxAttempts:   1,
		InitialDelay:  10 * time.Millisecond,
		MaxDelay:      100 * time.Millisecond,
		Multiplier:    2.0,
		JitterEnabled: false,
	})
	circuit := shared.NewCircuitBreaker(shared.CircuitBreakerConfig{
		FailureThreshold: 2,
		SuccessThreshold: 1,                     // Only need 1 success to close
		Timeout:          50 * time.Millisecond, // Short timeout for half-open
		Name:             "test-half-open",
	})

	coordinator := NewCoordinator(CoordinatorConfig{
		EnableRetry:   true,
		EnableCircuit: true,
		EnableDLQ:     false, // Disable DLQ for this test
	}, retry, circuit, dlq)

	ctx := context.Background()

	// Open the circuit
	for i := 0; i < 2; i++ {
		job := entity.NewJob("open-"+string(rune('a'+i)), entity.PriorityHigh, "data")
		_ = coordinator.Execute(ctx, job, func(ctx context.Context) error {
			return NewRetryableError(errors.New("failure"))
		})
	}

	// Wait for circuit to enter half-open state
	time.Sleep(100 * time.Millisecond)

	// Act: Execute successful function in half-open state
	job := entity.NewJob("test-half-open", entity.PriorityHigh, "data")
	attempts := 0

	err := coordinator.Execute(ctx, job, func(ctx context.Context) error {
		attempts++
		return nil // Success
	})

	// Assert: Should succeed and close circuit
	assert.NoError(t, err)
	assert.Equal(t, 1, attempts, "Should execute once in half-open state")
}

// TestCoordinator_Execute_NonRetriableError tests non-retriable error handling
func TestCoordinator_Execute_NonRetriableError(t *testing.T) {
	// Arrange
	storage, _ := file.NewStorage(t.TempDir())
	dlq, _ := NewDeadLetterQueue(DLQConfig{Storage: storage})
	retry := NewRetryHandler(DefaultRetryConfig())
	circuit := shared.NewCircuitBreaker(shared.DefaultCircuitBreakerConfig("test"))

	coordinator := NewCoordinator(CoordinatorConfig{
		EnableRetry:   true,
		EnableCircuit: true,
		EnableDLQ:     true,
	}, retry, circuit, dlq)

	// Act: Execute function that returns non-retriable error
	job := entity.NewJob("test-non-retriable", entity.PriorityHigh, "data")
	attempts := 0

	err := coordinator.Execute(context.Background(), job, func(ctx context.Context) error {
		attempts++
		return NewNonRetryableError(errors.New("validation error"))
	})

	// Assert: Should fail immediately without retries
	assert.Error(t, err)
	assert.Equal(t, 1, attempts, "Should not retry non-retriable errors")
	assert.Contains(t, err.Error(), "non-retriable")

	// Should still add to DLQ for visibility
	count, _ := dlq.Count(context.Background())
	assert.Equal(t, 1, count)
}

// TestCoordinator_Execute_WithoutRetry tests coordinator with retry disabled
func TestCoordinator_Execute_WithoutRetry(t *testing.T) {
	// Arrange
	storage, _ := file.NewStorage(t.TempDir())
	dlq, _ := NewDeadLetterQueue(DLQConfig{Storage: storage})
	retry := NewRetryHandler(DefaultRetryConfig())
	circuit := shared.NewCircuitBreaker(shared.DefaultCircuitBreakerConfig("test"))

	coordinator := NewCoordinator(CoordinatorConfig{
		EnableRetry:   false, // Retry disabled
		EnableCircuit: true,
		EnableDLQ:     true,
	}, retry, circuit, dlq)

	// Act: Execute function that would succeed after retry
	job := entity.NewJob("test-no-retry", entity.PriorityHigh, "data")
	attempts := 0

	err := coordinator.Execute(context.Background(), job, func(ctx context.Context) error {
		attempts++
		return NewRetryableError(errors.New("failure"))
	})

	// Assert: Should fail on first attempt (no retry)
	assert.Error(t, err)
	assert.Equal(t, 1, attempts, "Should only attempt once when retry disabled")
}

// TestCoordinator_Execute_ContextCancellation tests context cancellation
func TestCoordinator_Execute_ContextCancellation(t *testing.T) {
	// Arrange
	storage, _ := file.NewStorage(t.TempDir())
	dlq, _ := NewDeadLetterQueue(DLQConfig{Storage: storage})
	retry := NewRetryHandler(RetryConfig{
		MaxAttempts:   10,
		InitialDelay:  50 * time.Millisecond,
		MaxDelay:      500 * time.Millisecond,
		Multiplier:    2.0,
		JitterEnabled: false,
	})
	circuit := shared.NewCircuitBreaker(shared.DefaultCircuitBreakerConfig("test"))

	coordinator := NewCoordinator(CoordinatorConfig{
		EnableRetry:   true,
		EnableCircuit: true,
		EnableDLQ:     true,
	}, retry, circuit, dlq)

	// Act: Cancel context during retry
	ctx, cancel := context.WithCancel(context.Background())
	job := entity.NewJob("test-cancel", entity.PriorityHigh, "data")
	attempts := 0

	go func() {
		time.Sleep(100 * time.Millisecond)
		cancel()
	}()

	err := coordinator.Execute(ctx, job, func(ctx context.Context) error {
		attempts++
		return NewRetryableError(errors.New("failure"))
	})

	// Assert: Should stop on context cancellation
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "context")
	assert.Less(t, attempts, 10, "Should stop retrying after context cancellation")
}

// TestNewCoordinator tests coordinator creation
func TestNewCoordinator(t *testing.T) {
	tests := []struct {
		name   string
		config CoordinatorConfig
	}{
		{
			name: "All features enabled",
			config: CoordinatorConfig{
				EnableRetry:   true,
				EnableCircuit: true,
				EnableDLQ:     true,
			},
		},
		{
			name: "Only retry enabled",
			config: CoordinatorConfig{
				EnableRetry:   true,
				EnableCircuit: false,
				EnableDLQ:     false,
			},
		},
		{
			name: "All features disabled",
			config: CoordinatorConfig{
				EnableRetry:   false,
				EnableCircuit: false,
				EnableDLQ:     false,
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			storage, _ := file.NewStorage(t.TempDir())
			dlq, _ := NewDeadLetterQueue(DLQConfig{Storage: storage})
			retry := NewRetryHandler(DefaultRetryConfig())
			circuit := shared.NewCircuitBreaker(shared.DefaultCircuitBreakerConfig("test"))

			coordinator := NewCoordinator(tt.config, retry, circuit, dlq)

			assert.NotNil(t, coordinator)
			assert.Equal(t, tt.config.EnableRetry, coordinator.config.EnableRetry)
			assert.Equal(t, tt.config.EnableCircuit, coordinator.config.EnableCircuit)
			assert.Equal(t, tt.config.EnableDLQ, coordinator.config.EnableDLQ)
		})
	}
}

// BenchmarkCoordinator_Execute benchmarks coordinator overhead
func BenchmarkCoordinator_Execute(b *testing.B) {
	storage, _ := file.NewStorage(b.TempDir())
	dlq, _ := NewDeadLetterQueue(DLQConfig{Storage: storage})
	retry := NewRetryHandler(DefaultRetryConfig())
	circuit := shared.NewCircuitBreaker(shared.DefaultCircuitBreakerConfig("bench"))

	coordinator := NewCoordinator(CoordinatorConfig{
		EnableRetry:   true,
		EnableCircuit: true,
		EnableDLQ:     false, // Disable DLQ for pure overhead measurement
	}, retry, circuit, dlq)

	ctx := context.Background()
	job := entity.NewJob("bench", entity.PriorityMedium, "data")

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = coordinator.Execute(ctx, job, func(ctx context.Context) error {
			return nil // Success
		})
	}
}
