package enrichment

import (
	"time"

	"github.com/abhipray-cpu/morpheus/pkg/adapter/enrichment/shared"
	errorpkg "github.com/abhipray-cpu/morpheus/pkg/adapter/error"
	"github.com/abhipray-cpu/morpheus/pkg/domain/port"
)

// ErrorHandlerConfig configures error handling for enrichment operations.
// This follows the hexagonal architecture principle of configuration as a value object.
type ErrorHandlerConfig struct {
	// EnableRetry determines if automatic retry is enabled for transient failures
	EnableRetry bool

	// EnableCircuit determines if circuit breaker is enabled to prevent cascading failures
	EnableCircuit bool

	// EnableDLQ determines if failed jobs should be sent to Dead Letter Queue
	EnableDLQ bool

	// MaxRetries is the maximum number of retry attempts for retriable errors
	MaxRetries int

	// InitialDelay is the initial delay before the first retry attempt
	InitialDelay time.Duration

	// CircuitThreshold is the number of consecutive failures before opening the circuit
	CircuitThreshold int

	// DLQStorage is the storage adapter for Dead Letter Queue (optional, can be nil)
	DLQStorage port.StoragePort
}

// DefaultErrorHandlerConfig returns sensible default configuration for enrichment error handling.
// These defaults are optimized for typical enrichment operations that interact with external services.
//
// Defaults:
//   - Retry: Enabled (external services may have transient failures)
//   - Circuit Breaker: Enabled (protect against cascading failures)
//   - DLQ: Enabled (capture permanent failures for analysis)
//   - Max Retries: 3 (balance between resilience and latency)
//   - Initial Delay: 100ms (reasonable for most external services)
//   - Circuit Threshold: 5 (allow some failures before opening circuit)
func DefaultErrorHandlerConfig() ErrorHandlerConfig {
	return ErrorHandlerConfig{
		EnableRetry:      true,
		EnableCircuit:    true,
		EnableDLQ:        true,
		MaxRetries:       3,
		InitialDelay:     100 * time.Millisecond,
		CircuitThreshold: 5,
		DLQStorage:       nil, // Must be set by caller if DLQ is enabled
	}
}

// CreateCoordinator creates an error handling coordinator for enrichment operations.
// This factory function assembles the coordinator with appropriate error handling strategies
// based on the provided configuration.
//
// The coordinator integrates:
//   - Retry handler: For transient failures (network timeouts, temporary unavailability)
//   - Circuit breaker: To prevent cascading failures and give failing services time to recover
//   - Dead Letter Queue: To capture and store permanently failed jobs for later analysis
//
// Parameters:
//   - config: Configuration for error handling behavior
//
// Returns:
//   - *errorpkg.Coordinator: Configured coordinator ready for use
//
// Example usage:
//
//	config := DefaultErrorHandlerConfig()
//	config.DLQStorage = myStorage
//	coordinator := CreateCoordinator(config)
//
//	err := coordinator.Execute(ctx, job, func(ctx context.Context) error {
//	    return enrichmentOperation(ctx)
//	})
//
// Note: This follows hexagonal architecture by:
//   - Depending on domain ports (StoragePort) not concrete implementations
//   - Returning domain entities (Coordinator)
//   - Configuration is a pure value object with no infrastructure dependencies
func CreateCoordinator(config ErrorHandlerConfig) *errorpkg.Coordinator {
	// Create retry handler with exponential backoff
	retry := errorpkg.NewRetryHandler(errorpkg.RetryConfig{
		MaxAttempts:  config.MaxRetries,
		InitialDelay: config.InitialDelay,
		MaxDelay:     5 * time.Second, // Reasonable upper bound for enrichment operations
		Multiplier:   2.0,             // Standard exponential backoff multiplier
	})

	// Create circuit breaker with enrichment-appropriate thresholds
	circuit := shared.NewCircuitBreaker(shared.CircuitBreakerConfig{
		FailureThreshold: config.CircuitThreshold,
		SuccessThreshold: 2,                // Require 2 successes to close circuit (conservative)
		Timeout:          30 * time.Second, // Allow 30s for service recovery
	})

	// Create DLQ if storage is provided and DLQ is enabled
	var dlq *errorpkg.DeadLetterQueue
	if config.EnableDLQ && config.DLQStorage != nil {
		// Ignore error during creation - coordinator will handle nil DLQ gracefully
		dlq, _ = errorpkg.NewDeadLetterQueue(errorpkg.DLQConfig{
			Storage:     config.DLQStorage,
			RetryAfter:  5 * time.Minute, // Reasonable cooldown for enrichment retry
			MaxAttempts: 3,               // Give failed jobs 3 chances to succeed
		})
	}

	// Assemble coordinator with configured components
	return errorpkg.NewCoordinator(
		errorpkg.CoordinatorConfig{
			EnableRetry:   config.EnableRetry,
			EnableCircuit: config.EnableCircuit,
			EnableDLQ:     config.EnableDLQ,
		},
		retry,
		circuit,
		dlq,
	)
}
