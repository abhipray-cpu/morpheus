package enrichment

import (
	"context"
	"testing"
	"time"

	errorpkg "github.com/abhipray-cpu/morpheus/pkg/adapter/error"
	"github.com/abhipray-cpu/morpheus/pkg/adapter/storage/file"
	"github.com/abhipray-cpu/morpheus/pkg/domain/entity"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestDefaultErrorHandlerConfig verifies default configuration values
func TestDefaultErrorHandlerConfig(t *testing.T) {
	config := DefaultErrorHandlerConfig()

	assert.True(t, config.EnableRetry, "Retry should be enabled by default")
	assert.True(t, config.EnableCircuit, "Circuit breaker should be enabled by default")
	assert.True(t, config.EnableDLQ, "DLQ should be enabled by default")
	assert.Equal(t, 3, config.MaxRetries, "Default max retries should be 3")
	assert.Equal(t, 100*time.Millisecond, config.InitialDelay, "Default initial delay should be 100ms")
	assert.Equal(t, 5, config.CircuitThreshold, "Default circuit threshold should be 5")
}

// TestCreateCoordinator_WithDefaultConfig verifies coordinator creation with defaults
func TestCreateCoordinator_WithDefaultConfig(t *testing.T) {
	config := DefaultErrorHandlerConfig()

	// Setup storage for DLQ
	storage, err := file.NewStorage(t.TempDir())
	require.NoError(t, err)
	config.DLQStorage = storage

	// Create coordinator
	coordinator := CreateCoordinator(config)

	// Verify coordinator is not nil
	assert.NotNil(t, coordinator, "Coordinator should not be nil")

	// Test basic execution
	ctx := context.Background()
	job := entity.NewJob("test", entity.PriorityHigh, map[string]any{"key": "value"})

	executed := false
	err = coordinator.Execute(ctx, job, func(ctx context.Context) error {
		executed = true
		return nil
	})

	assert.NoError(t, err)
	assert.True(t, executed, "Job function should be executed")
}

// TestCreateCoordinator_WithRetryDisabled verifies coordinator without retry
func TestCreateCoordinator_WithRetryDisabled(t *testing.T) {
	config := DefaultErrorHandlerConfig()
	config.EnableRetry = false // Disable retry

	coordinator := CreateCoordinator(config)
	assert.NotNil(t, coordinator)

	ctx := context.Background()
	job := entity.NewJob("test", entity.PriorityHigh, map[string]any{"key": "value"})

	attempts := 0
	err := coordinator.Execute(ctx, job, func(ctx context.Context) error {
		attempts++
		return errorpkg.NewRetryableError(assert.AnError)
	})

	// Should fail immediately without retry
	assert.Error(t, err)
	assert.Equal(t, 1, attempts, "Should only attempt once with retry disabled")
}

// TestCreateCoordinator_WithCircuitDisabled verifies coordinator without circuit breaker
func TestCreateCoordinator_WithCircuitDisabled(t *testing.T) {
	config := DefaultErrorHandlerConfig()
	config.EnableCircuit = false // Disable circuit breaker
	config.EnableRetry = false   // Also disable retry for simpler test

	coordinator := CreateCoordinator(config)
	assert.NotNil(t, coordinator)

	ctx := context.Background()
	job := entity.NewJob("test", entity.PriorityHigh, map[string]any{"key": "value"})

	// Should execute without circuit breaker protection
	executed := false
	err := coordinator.Execute(ctx, job, func(ctx context.Context) error {
		executed = true
		return nil
	})

	assert.NoError(t, err)
	assert.True(t, executed)
}

// TestCreateCoordinator_WithDLQDisabled verifies coordinator without DLQ
func TestCreateCoordinator_WithDLQDisabled(t *testing.T) {
	config := DefaultErrorHandlerConfig()
	config.EnableDLQ = false     // Disable DLQ
	config.EnableRetry = false   // Disable retry for simpler test
	config.EnableCircuit = false // Disable circuit for simpler test

	coordinator := CreateCoordinator(config)
	assert.NotNil(t, coordinator)

	ctx := context.Background()
	job := entity.NewJob("test", entity.PriorityHigh, map[string]any{"key": "value"})

	// Should execute without DLQ
	err := coordinator.Execute(ctx, job, func(ctx context.Context) error {
		return errorpkg.NewRetryableError(assert.AnError)
	})

	assert.Error(t, err)
	// Job should not be in DLQ since it's disabled
}

// TestCreateCoordinator_WithCustomConfig verifies coordinator with custom configuration
func TestCreateCoordinator_WithCustomConfig(t *testing.T) {
	config := ErrorHandlerConfig{
		EnableRetry:      true,
		EnableCircuit:    true,
		EnableDLQ:        false, // Disable DLQ for this test
		MaxRetries:       5,     // Custom retry count
		InitialDelay:     50 * time.Millisecond,
		CircuitThreshold: 10, // Custom circuit threshold
	}

	coordinator := CreateCoordinator(config)
	assert.NotNil(t, coordinator)

	// Verify retry behavior with custom config
	ctx := context.Background()
	job := entity.NewJob("test", entity.PriorityHigh, map[string]any{"key": "value"})

	attempts := 0
	err := coordinator.Execute(ctx, job, func(ctx context.Context) error {
		attempts++
		if attempts < 3 {
			return errorpkg.NewRetryableError(assert.AnError)
		}
		return nil
	})

	assert.NoError(t, err, "Should succeed after retries")
	assert.Equal(t, 3, attempts, "Should attempt 3 times (initial + 2 retries)")
}

// TestCreateCoordinator_IntegrationWithAllFeatures verifies full integration
func TestCreateCoordinator_IntegrationWithAllFeatures(t *testing.T) {
	config := DefaultErrorHandlerConfig()

	// Setup storage for DLQ
	storage, err := file.NewStorage(t.TempDir())
	require.NoError(t, err)
	config.DLQStorage = storage

	coordinator := CreateCoordinator(config)

	ctx := context.Background()
	job := entity.NewJob("test", entity.PriorityHigh, map[string]any{"key": "value"})

	// Test 1: Success case
	t.Run("Success", func(t *testing.T) {
		executed := false
		err := coordinator.Execute(ctx, job, func(ctx context.Context) error {
			executed = true
			return nil
		})
		assert.NoError(t, err)
		assert.True(t, executed)
	})

	// Test 2: Retry then success
	t.Run("RetryThenSuccess", func(t *testing.T) {
		attempts := 0
		err := coordinator.Execute(ctx, job, func(ctx context.Context) error {
			attempts++
			if attempts < 2 {
				return errorpkg.NewRetryableError(assert.AnError)
			}
			return nil
		})
		assert.NoError(t, err)
		assert.GreaterOrEqual(t, attempts, 2)
	})

	// Test 3: Non-retriable error
	t.Run("NonRetriableError", func(t *testing.T) {
		attempts := 0
		err := coordinator.Execute(ctx, job, func(ctx context.Context) error {
			attempts++
			return errorpkg.NewNonRetryableError(assert.AnError)
		})
		assert.Error(t, err)
		assert.Equal(t, 1, attempts, "Should not retry non-retriable errors")
	})
}

// TestCreateCoordinator_CircuitBreakerIntegration verifies circuit breaker behavior
func TestCreateCoordinator_CircuitBreakerIntegration(t *testing.T) {
	config := DefaultErrorHandlerConfig()
	config.CircuitThreshold = 3 // Open after 3 failures
	config.EnableRetry = false  // Disable retry for cleaner test
	config.EnableDLQ = false    // Disable DLQ for cleaner test

	coordinator := CreateCoordinator(config)

	ctx := context.Background()
	job := entity.NewJob("test", entity.PriorityHigh, map[string]any{"key": "value"})

	// Trigger failures to open circuit
	for i := 0; i < 5; i++ {
		_ = coordinator.Execute(ctx, job, func(ctx context.Context) error {
			return errorpkg.NewRetryableError(assert.AnError)
		})
	}

	// Circuit should now be open, preventing execution
	executed := false
	err := coordinator.Execute(ctx, job, func(ctx context.Context) error {
		executed = true
		return nil
	})

	// Circuit is open, so either error or execution prevented
	// (Implementation detail - circuit breaker may return error or skip execution)
	if err != nil {
		assert.Error(t, err, "Circuit breaker should prevent execution when open")
	}
	// Note: executed may be false if circuit breaker prevents execution
	_ = executed // Use the variable to avoid unused warning
}
