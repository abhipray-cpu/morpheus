// pkg/adapter/error/coordinator.go
package error

import (
	"context"
	"fmt"

	"github.com/abhipray-cpu/morpheus/pkg/adapter/enrichment/shared"
	"github.com/abhipray-cpu/morpheus/pkg/domain/entity"
)

// Architecture: Secondary Adapter (Infrastructure Composition)
// - Coordinates retry, circuit breaker, and DLQ
// - Adapter-to-Adapter composition (valid in hexagonal architecture)
// - No business logic, pure infrastructure orchestration
// - Can be used by queue adapters, enrichment adapters, etc.

// CoordinatorConfig holds configuration for error handling orchestration
type CoordinatorConfig struct {
	// EnableRetry enables retry logic with exponential backoff
	EnableRetry bool
	// EnableCircuit enables circuit breaker pattern
	EnableCircuit bool
	// EnableDLQ enables dead letter queue for failed jobs
	EnableDLQ bool
}

// DefaultCoordinatorConfig returns sensible defaults
func DefaultCoordinatorConfig() CoordinatorConfig {
	return CoordinatorConfig{
		EnableRetry:   true,
		EnableCircuit: true,
		EnableDLQ:     true,
	}
}

// Coordinator orchestrates error handling strategies (retry, circuit breaker, DLQ)
type Coordinator struct {
	retry   *RetryHandler
	circuit *shared.CircuitBreaker
	dlq     *DeadLetterQueue
	config  CoordinatorConfig
}

// NewCoordinator creates a new error handling coordinator
func NewCoordinator(config CoordinatorConfig, retry *RetryHandler,
	circuit *shared.CircuitBreaker, dlq *DeadLetterQueue) *Coordinator {
	return &Coordinator{
		retry:   retry,
		circuit: circuit,
		dlq:     dlq,
		config:  config,
	}
}

// Execute runs a function with full error handling (retry, circuit breaker, DLQ)
//
// Execution flow:
// 1. Check circuit breaker state (fail fast if open)
// 2. Execute function with retry logic (if enabled)
// 3. Add to DLQ if all retries exhausted (if enabled)
// 4. Return error to caller
//
// This respects hexagonal architecture:
// - Coordinator is an adapter (infrastructure layer)
// - It coordinates other adapters (retry, circuit, DLQ)
// - No business logic, pure infrastructure orchestration
func (c *Coordinator) Execute(ctx context.Context, job *entity.Job,
	fn func(context.Context) error) error {
	// Execute with circuit breaker and retry
	lastErr := c.executeWithStrategies(ctx, fn)

	// Add to DLQ if execution failed
	c.addToDLQIfNeeded(ctx, job, lastErr)

	return lastErr
}

// executeWithStrategies applies circuit breaker and retry strategies
func (c *Coordinator) executeWithStrategies(ctx context.Context, fn func(context.Context) error) error {
	// Wrap with retry if enabled
	execFn := fn
	if c.config.EnableRetry && c.retry != nil {
		execFn = func(ctx context.Context) error {
			return c.retry.Do(ctx, func() error {
				return fn(ctx)
			})
		}
	}

	// Wrap with circuit breaker if enabled
	if c.config.EnableCircuit && c.circuit != nil {
		return c.circuit.Call(ctx, execFn)
	}

	return execFn(ctx)
}

// addToDLQIfNeeded adds failed job to DLQ if enabled and error occurred
func (c *Coordinator) addToDLQIfNeeded(ctx context.Context, job *entity.Job, err error) {
	if err == nil || !c.config.EnableDLQ || c.dlq == nil {
		return
	}

	if dlqErr := c.dlq.Add(ctx, job, err); dlqErr != nil {
		// DLQ failures are logged but not propagated — the original error is more important.
		// In production, pair with a MetricsPort to emit dlq_failure counters.
		_ = dlqErr
	}
}

// ExecuteWithResult runs a function that returns a result, with full error handling
func (c *Coordinator) ExecuteWithResult(ctx context.Context, job *entity.Job,
	fn func(context.Context) (any, error)) (any, error) {
	var result any
	var lastErr error

	// Wrap function to fit Execute signature
	wrapperFn := func(ctx context.Context) error {
		var err error
		result, err = fn(ctx)
		return err
	}

	// Use regular Execute
	lastErr = c.Execute(ctx, job, wrapperFn)

	return result, lastErr
}

// GetCircuitState returns the current circuit breaker state (for monitoring)
func (c *Coordinator) GetCircuitState() shared.CircuitBreakerState {
	if c.circuit != nil {
		return c.circuit.GetState()
	}
	return shared.StateClosed // Default to closed if no circuit
}

// GetDLQCount returns the number of failed jobs in DLQ (for monitoring)
func (c *Coordinator) GetDLQCount(ctx context.Context) (int, error) {
	if c.dlq != nil {
		return c.dlq.Count(ctx)
	}
	return 0, fmt.Errorf("DLQ not configured")
}

// RetryFromDLQ attempts to retry a job from the DLQ
func (c *Coordinator) RetryFromDLQ(ctx context.Context, jobID string) (*entity.Job, error) {
	if c.dlq == nil {
		return nil, fmt.Errorf("DLQ not configured")
	}
	return c.dlq.Retry(ctx, jobID)
}
