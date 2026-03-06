// pkg/adapter/error/retry.go
package error

import (
	"context"
	"errors"
	"fmt"
	"time"
)

// Architecture: Secondary Adapter (implements error handling patterns)
// - Retry logic with exponential backoff
// - Configurable retry policies
// - Context-aware cancellation
// - Distinguishes retriable vs non-retriable errors

// RetryConfig holds retry configuration
type RetryConfig struct {
	// MaxAttempts is the maximum number of retry attempts (including initial attempt)
	MaxAttempts int
	// InitialDelay is the initial backoff duration
	InitialDelay time.Duration
	// MaxDelay is the maximum backoff duration (cap)
	MaxDelay time.Duration
	// Multiplier is the backoff multiplier for exponential backoff
	Multiplier float64
	// JitterEnabled adds randomness to backoff to prevent thundering herd
	JitterEnabled bool
}

// DefaultRetryConfig returns a sensible default configuration
func DefaultRetryConfig() RetryConfig {
	return RetryConfig{
		MaxAttempts:   3,
		InitialDelay:  100 * time.Millisecond,
		MaxDelay:      30 * time.Second,
		Multiplier:    2.0,
		JitterEnabled: true,
	}
}

// RetryHandler handles retry logic with exponential backoff
type RetryHandler struct {
	config  RetryConfig
	backoff *Backoff
	policy  *RetryPolicy
}

// NewRetryHandler creates a new retry handler
func NewRetryHandler(config RetryConfig) *RetryHandler {
	if config.MaxAttempts <= 0 {
		config.MaxAttempts = 3
	}
	if config.InitialDelay <= 0 {
		config.InitialDelay = 100 * time.Millisecond
	}
	if config.MaxDelay <= 0 {
		config.MaxDelay = 30 * time.Second
	}
	if config.Multiplier <= 1.0 {
		config.Multiplier = 2.0
	}

	backoffConfig := BackoffConfig{
		InitialDelay:  config.InitialDelay,
		MaxDelay:      config.MaxDelay,
		Multiplier:    config.Multiplier,
		JitterEnabled: config.JitterEnabled,
	}

	return &RetryHandler{
		config:  config,
		backoff: NewBackoff(backoffConfig),
		policy:  NewRetryPolicy(),
	}
}

// Do executes the function with retry logic
func (rh *RetryHandler) Do(ctx context.Context, fn func() error) error {
	var lastErr error

	for attempt := 0; attempt < rh.config.MaxAttempts; attempt++ {
		// Check context cancellation before attempting
		if err := ctx.Err(); err != nil {
			return fmt.Errorf("context cancelled before attempt %d: %w", attempt+1, err)
		}

		// Execute the function
		lastErr = fn()

		// Success!
		if lastErr == nil {
			return nil
		}

		// Check if error is retriable
		if !rh.policy.IsRetriable(lastErr) {
			return fmt.Errorf("non-retriable error on attempt %d: %w", attempt+1, lastErr)
		}

		// Don't backoff after the last attempt
		if attempt < rh.config.MaxAttempts-1 {
			delay := rh.backoff.Next(attempt)

			select {
			case <-time.After(delay):
				// Continue to next attempt
			case <-ctx.Done():
				return fmt.Errorf("context cancelled during backoff after attempt %d: %w", attempt+1, ctx.Err())
			}
		}
	}

	return fmt.Errorf("max attempts (%d) exceeded: %w", rh.config.MaxAttempts, lastErr)
}

// DoWithResult executes a function that returns a result and error, with retry logic
func (rh *RetryHandler) DoWithResult(ctx context.Context, fn func() (any, error)) (any, error) {
	var lastErr error
	var result any

	for attempt := 0; attempt < rh.config.MaxAttempts; attempt++ {
		// Check context cancellation
		if err := ctx.Err(); err != nil {
			return nil, fmt.Errorf("context cancelled before attempt %d: %w", attempt+1, err)
		}

		// Execute the function
		result, lastErr = fn()

		// Success!
		if lastErr == nil {
			return result, nil
		}

		// Check if error is retriable
		if !rh.policy.IsRetriable(lastErr) {
			return nil, fmt.Errorf("non-retriable error on attempt %d: %w", attempt+1, lastErr)
		}

		// Don't backoff after the last attempt
		if attempt < rh.config.MaxAttempts-1 {
			delay := rh.backoff.Next(attempt)

			select {
			case <-time.After(delay):
				// Continue to next attempt
			case <-ctx.Done():
				return nil, fmt.Errorf("context cancelled during backoff after attempt %d: %w", attempt+1, ctx.Err())
			}
		}
	}

	return nil, fmt.Errorf("max attempts (%d) exceeded: %w", rh.config.MaxAttempts, lastErr)
}

// SetPolicy sets a custom retry policy
func (rh *RetryHandler) SetPolicy(policy *RetryPolicy) {
	rh.policy = policy
}

// RetryableError is an error type that can be retried
type RetryableError struct {
	Err error
}

func (e *RetryableError) Error() string {
	return fmt.Sprintf("retriable error: %v", e.Err)
}

func (e *RetryableError) Unwrap() error {
	return e.Err
}

// IsRetryable checks if the error is retriable
func IsRetryable(err error) bool {
	var retriable *RetryableError
	return errors.As(err, &retriable)
}

// NewRetryableError wraps an error as retriable
func NewRetryableError(err error) error {
	if err == nil {
		return nil
	}
	return &RetryableError{Err: err}
}

// NonRetryableError is an error type that should not be retried
type NonRetryableError struct {
	Err error
}

func (e *NonRetryableError) Error() string {
	return fmt.Sprintf("non-retriable error: %v", e.Err)
}

func (e *NonRetryableError) Unwrap() error {
	return e.Err
}

// IsNonRetryable checks if the error is non-retriable
func IsNonRetryable(err error) bool {
	var nonRetriable *NonRetryableError
	return errors.As(err, &nonRetriable)
}

// NewNonRetryableError wraps an error as non-retriable
func NewNonRetryableError(err error) error {
	if err == nil {
		return nil
	}
	return &NonRetryableError{Err: err}
}
