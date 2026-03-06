// pkg/adapter/error/retry_test.go
package error

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestNewRetryHandler(t *testing.T) {
	tests := []struct {
		name   string
		config RetryConfig
	}{
		{
			name:   "Default config",
			config: DefaultRetryConfig(),
		},
		{
			name: "Custom config",
			config: RetryConfig{
				MaxAttempts:   5,
				InitialDelay:  200 * time.Millisecond,
				MaxDelay:      1 * time.Minute,
				Multiplier:    3.0,
				JitterEnabled: false,
			},
		},
		{
			name: "Invalid config (should use defaults)",
			config: RetryConfig{
				MaxAttempts:  0,
				InitialDelay: 0,
				MaxDelay:     0,
				Multiplier:   0,
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			handler := NewRetryHandler(tt.config)
			assert.NotNil(t, handler)
			assert.NotNil(t, handler.backoff)
			assert.NotNil(t, handler.policy)
			assert.Greater(t, handler.config.MaxAttempts, 0)
			assert.Greater(t, handler.config.InitialDelay, time.Duration(0))
		})
	}
}

func TestRetryHandler_Do_Success(t *testing.T) {
	handler := NewRetryHandler(DefaultRetryConfig())
	ctx := context.Background()

	attempts := 0
	err := handler.Do(ctx, func() error {
		attempts++
		return nil
	})

	assert.NoError(t, err)
	assert.Equal(t, 1, attempts, "Should succeed on first attempt")
}

func TestRetryHandler_Do_SuccessAfterRetries(t *testing.T) {
	config := RetryConfig{
		MaxAttempts:   3,
		InitialDelay:  10 * time.Millisecond,
		MaxDelay:      100 * time.Millisecond,
		Multiplier:    2.0,
		JitterEnabled: false,
	}
	handler := NewRetryHandler(config)
	ctx := context.Background()

	attempts := 0
	err := handler.Do(ctx, func() error {
		attempts++
		if attempts < 3 {
			return NewRetryableError(errors.New("temporary failure"))
		}
		return nil
	})

	assert.NoError(t, err)
	assert.Equal(t, 3, attempts, "Should succeed on third attempt")
}

func TestRetryHandler_Do_MaxAttemptsExceeded(t *testing.T) {
	config := RetryConfig{
		MaxAttempts:   3,
		InitialDelay:  10 * time.Millisecond,
		MaxDelay:      100 * time.Millisecond,
		Multiplier:    2.0,
		JitterEnabled: false,
	}
	handler := NewRetryHandler(config)
	ctx := context.Background()

	attempts := 0
	testErr := errors.New("persistent failure")

	err := handler.Do(ctx, func() error {
		attempts++
		return NewRetryableError(testErr)
	})

	assert.Error(t, err)
	assert.Contains(t, err.Error(), "max attempts")
	assert.Equal(t, 3, attempts, "Should attempt exactly MaxAttempts times")
}

func TestRetryHandler_Do_NonRetriableError(t *testing.T) {
	handler := NewRetryHandler(DefaultRetryConfig())
	ctx := context.Background()

	attempts := 0
	testErr := errors.New("validation error")

	err := handler.Do(ctx, func() error {
		attempts++
		return NewNonRetryableError(testErr)
	})

	assert.Error(t, err)
	assert.Contains(t, err.Error(), "non-retriable error")
	assert.Equal(t, 1, attempts, "Should not retry non-retriable errors")
}

func TestRetryHandler_Do_ContextCancellation(t *testing.T) {
	config := RetryConfig{
		MaxAttempts:   5,
		InitialDelay:  50 * time.Millisecond,
		MaxDelay:      500 * time.Millisecond,
		Multiplier:    2.0,
		JitterEnabled: false,
	}
	handler := NewRetryHandler(config)

	ctx, cancel := context.WithCancel(context.Background())
	attempts := 0

	// Cancel context after first failure
	go func() {
		time.Sleep(100 * time.Millisecond)
		cancel()
	}()

	err := handler.Do(ctx, func() error {
		attempts++
		return NewRetryableError(errors.New("failure"))
	})

	assert.Error(t, err)
	assert.Contains(t, err.Error(), "context cancelled")
	assert.Less(t, attempts, 5, "Should stop retrying after context cancellation")
}

func TestRetryHandler_Do_ContextTimeout(t *testing.T) {
	config := RetryConfig{
		MaxAttempts:   10,
		InitialDelay:  50 * time.Millisecond,
		MaxDelay:      500 * time.Millisecond,
		Multiplier:    2.0,
		JitterEnabled: false,
	}
	handler := NewRetryHandler(config)

	ctx, cancel := context.WithTimeout(context.Background(), 150*time.Millisecond)
	defer cancel()

	attempts := 0
	err := handler.Do(ctx, func() error {
		attempts++
		return NewRetryableError(errors.New("failure"))
	})

	assert.Error(t, err)
	assert.Contains(t, err.Error(), "context")
	assert.Less(t, attempts, 10, "Should stop retrying after context timeout")
}

func TestRetryHandler_DoWithResult_Success(t *testing.T) {
	handler := NewRetryHandler(DefaultRetryConfig())
	ctx := context.Background()

	attempts := 0
	result, err := handler.DoWithResult(ctx, func() (any, error) {
		attempts++
		return "success", nil
	})

	assert.NoError(t, err)
	assert.Equal(t, "success", result)
	assert.Equal(t, 1, attempts)
}

func TestRetryHandler_DoWithResult_SuccessAfterRetries(t *testing.T) {
	config := RetryConfig{
		MaxAttempts:   3,
		InitialDelay:  10 * time.Millisecond,
		MaxDelay:      100 * time.Millisecond,
		Multiplier:    2.0,
		JitterEnabled: false,
	}
	handler := NewRetryHandler(config)
	ctx := context.Background()

	attempts := 0
	result, err := handler.DoWithResult(ctx, func() (any, error) {
		attempts++
		if attempts < 3 {
			return nil, NewRetryableError(errors.New("temporary failure"))
		}
		return map[string]int{"count": 42}, nil
	})

	assert.NoError(t, err)
	assert.NotNil(t, result)
	assert.Equal(t, 3, attempts)

	resultMap := result.(map[string]int)
	assert.Equal(t, 42, resultMap["count"])
}

func TestRetryHandler_DoWithResult_MaxAttemptsExceeded(t *testing.T) {
	config := RetryConfig{
		MaxAttempts:   2,
		InitialDelay:  10 * time.Millisecond,
		MaxDelay:      100 * time.Millisecond,
		Multiplier:    2.0,
		JitterEnabled: false,
	}
	handler := NewRetryHandler(config)
	ctx := context.Background()

	attempts := 0
	result, err := handler.DoWithResult(ctx, func() (any, error) {
		attempts++
		return nil, NewRetryableError(errors.New("persistent failure"))
	})

	assert.Error(t, err)
	assert.Contains(t, err.Error(), "max attempts")
	assert.Nil(t, result)
	assert.Equal(t, 2, attempts)
}

func TestRetryHandler_SetPolicy(t *testing.T) {
	handler := NewRetryHandler(DefaultRetryConfig())
	ctx := context.Background()

	customPolicy := NewRetryPolicy()
	customErr := errors.New("custom retriable error")
	customPolicy.AddRetriableError(customErr)
	handler.SetPolicy(customPolicy)

	attempts := 0
	err := handler.Do(ctx, func() error {
		attempts++
		if attempts < 2 {
			return customErr
		}
		return nil
	})

	assert.NoError(t, err)
	assert.Equal(t, 2, attempts)
}

func TestRetryableError(t *testing.T) {
	t.Run("NewRetryableError", func(t *testing.T) {
		baseErr := errors.New("base error")
		err := NewRetryableError(baseErr)

		assert.Error(t, err)
		assert.Contains(t, err.Error(), "retriable error")
		assert.True(t, IsRetryable(err))
		assert.False(t, IsNonRetryable(err))
	})

	t.Run("NewRetryableError with nil", func(t *testing.T) {
		err := NewRetryableError(nil)
		assert.Nil(t, err)
	})

	t.Run("Unwrap RetryableError", func(t *testing.T) {
		baseErr := errors.New("base error")
		err := NewRetryableError(baseErr)

		unwrapped := errors.Unwrap(err)
		assert.Equal(t, baseErr, unwrapped)
	})
}

func TestNonRetryableError(t *testing.T) {
	t.Run("NewNonRetryableError", func(t *testing.T) {
		baseErr := errors.New("base error")
		err := NewNonRetryableError(baseErr)

		assert.Error(t, err)
		assert.Contains(t, err.Error(), "non-retriable error")
		assert.True(t, IsNonRetryable(err))
		assert.False(t, IsRetryable(err))
	})

	t.Run("NewNonRetryableError with nil", func(t *testing.T) {
		err := NewNonRetryableError(nil)
		assert.Nil(t, err)
	})

	t.Run("Unwrap NonRetryableError", func(t *testing.T) {
		baseErr := errors.New("base error")
		err := NewNonRetryableError(baseErr)

		unwrapped := errors.Unwrap(err)
		assert.Equal(t, baseErr, unwrapped)
	})
}

func TestDefaultRetryConfig(t *testing.T) {
	config := DefaultRetryConfig()

	assert.Equal(t, 3, config.MaxAttempts)
	assert.Equal(t, 100*time.Millisecond, config.InitialDelay)
	assert.Equal(t, 30*time.Second, config.MaxDelay)
	assert.Equal(t, 2.0, config.Multiplier)
	assert.True(t, config.JitterEnabled)
}

func BenchmarkRetryHandler_Do_Success(b *testing.B) {
	handler := NewRetryHandler(DefaultRetryConfig())
	ctx := context.Background()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = handler.Do(ctx, func() error {
			return nil
		})
	}
}

func BenchmarkRetryHandler_Do_WithRetries(b *testing.B) {
	config := RetryConfig{
		MaxAttempts:   3,
		InitialDelay:  1 * time.Millisecond,
		MaxDelay:      10 * time.Millisecond,
		Multiplier:    2.0,
		JitterEnabled: false,
	}
	handler := NewRetryHandler(config)
	ctx := context.Background()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		attempts := 0
		_ = handler.Do(ctx, func() error {
			attempts++
			if attempts < 2 {
				return NewRetryableError(errors.New("temp"))
			}
			return nil
		})
	}
}
