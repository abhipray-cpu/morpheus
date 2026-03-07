package local

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestLocalFunctionExecutor_Start(t *testing.T) {
	executor := NewLocalFunctionExecutor(5)
	err := executor.Start(context.Background())
	assert.NoError(t, err)
	assert.True(t, executor.IsHealthy(context.Background()))
}

func TestLocalFunctionExecutor_Stop(t *testing.T) {
	executor := NewLocalFunctionExecutor(5)
	executor.Start(context.Background())

	handler := func(ctx context.Context, input any) (any, error) {
		return "result", nil
	}
	executor.RegisterFunction("test", handler)

	err := executor.Stop(context.Background())
	assert.NoError(t, err)
	assert.False(t, executor.IsHealthy(context.Background()))
	assert.Len(t, executor.ListFunctions(), 0)
}

func TestRegisterFunction_Success(t *testing.T) {
	executor := NewLocalFunctionExecutor(5)
	executor.Start(context.Background())

	handler := func(ctx context.Context, input any) (any, error) {
		return "result", nil
	}

	err := executor.RegisterFunction("test_func", handler)
	assert.NoError(t, err)

	// Verify metadata
	metadata, _ := executor.GetMetadata("test_func")
	assert.NotNil(t, metadata)
	assert.Equal(t, "test_func", metadata.Name)
	assert.True(t, metadata.Local)
	assert.Equal(t, 30, metadata.Timeout)
	assert.Equal(t, 1, metadata.Retries)
}

func TestRegisterFunction_DuplicateName(t *testing.T) {
	executor := NewLocalFunctionExecutor(5)

	handler := func(ctx context.Context, input any) (any, error) {
		return "result", nil
	}

	executor.RegisterFunction("duplicate", handler)
	err := executor.RegisterFunction("duplicate", handler)

	assert.Error(t, err)
	assert.Contains(t, err.Error(), "already registered")
}

func TestRegisterFunction_NilHandler(t *testing.T) {
	executor := NewLocalFunctionExecutor(5)
	err := executor.RegisterFunction("test", nil)

	assert.Error(t, err)
	assert.Contains(t, err.Error(), "handler cannot be nil")
}

func TestRegisterFunction_EmptyName(t *testing.T) {
	executor := NewLocalFunctionExecutor(5)

	handler := func(ctx context.Context, input any) (any, error) {
		return "result", nil
	}

	err := executor.RegisterFunction("", handler)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "name cannot be empty")
}

func TestDeregisterFunction_Success(t *testing.T) {
	executor := NewLocalFunctionExecutor(5)

	handler := func(ctx context.Context, input any) (any, error) {
		return "result", nil
	}

	executor.RegisterFunction("test", handler)
	err := executor.DeregisterFunction("test")

	assert.NoError(t, err)
	assert.Len(t, executor.ListFunctions(), 0)
}

func TestDeregisterFunction_NotFound(t *testing.T) {
	executor := NewLocalFunctionExecutor(5)
	err := executor.DeregisterFunction("nonexistent")

	assert.Error(t, err)
	assert.Contains(t, err.Error(), "not registered")
}

func TestExecute_Success(t *testing.T) {
	executor := NewLocalFunctionExecutor(5)
	executor.Start(context.Background())

	handler := func(ctx context.Context, input any) (any, error) {
		return "success_result", nil
	}

	executor.RegisterFunction("test", handler)

	result, err := executor.Execute(context.Background(), "test", "input_value")
	assert.NoError(t, err)
	assert.NotNil(t, result)
	assert.Equal(t, "success_result", result)
}

func TestExecute_FunctionNotRegistered(t *testing.T) {
	executor := NewLocalFunctionExecutor(5)
	executor.Start(context.Background())

	result, err := executor.Execute(context.Background(), "nonexistent", "input_value")
	assert.Error(t, err)
	assert.Nil(t, result)
	assert.Contains(t, err.Error(), "not registered")
}

func TestExecute_ExecutorNotHealthy(t *testing.T) {
	executor := NewLocalFunctionExecutor(5)
	// Don't call Start - not healthy

	handler := func(ctx context.Context, input any) (any, error) {
		return "result", nil
	}
	executor.RegisterFunction("test", handler)

	result, err := executor.Execute(context.Background(), "test", "input")
	assert.Error(t, err)
	assert.Nil(t, result)
	assert.Contains(t, err.Error(), "not healthy")
}

func TestExecute_WithError(t *testing.T) {
	executor := NewLocalFunctionExecutor(5)
	executor.Start(context.Background())

	handler := func(ctx context.Context, input any) (any, error) {
		return nil, errors.New("execution failed")
	}

	executor.RegisterFunction("failing", handler)

	result, err := executor.Execute(context.Background(), "failing", "input")
	assert.Error(t, err)
	assert.Nil(t, result)
	assert.Equal(t, "execution failed", err.Error())
}

func TestExecute_WithTimeout(t *testing.T) {
	executor := NewLocalFunctionExecutor(5)
	executor.Start(context.Background())

	handler := func(ctx context.Context, input any) (any, error) {
		<-ctx.Done()
		return nil, ctx.Err()
	}

	executor.RegisterFunction("slow", handler)

	// Set short timeout via metadata
	metadata, _ := executor.GetMetadata("slow")
	metadata.Timeout = 1 // 1 second

	result, err := executor.Execute(context.Background(), "slow", "input")
	assert.Error(t, err)
	assert.Nil(t, result)
}

func TestExecute_WithContextCancellation(t *testing.T) {
	executor := NewLocalFunctionExecutor(5)
	executor.Start(context.Background())

	handler := func(ctx context.Context, input any) (any, error) {
		<-ctx.Done()
		return nil, ctx.Err()
	}

	executor.RegisterFunction("canceled", handler)

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	result, err := executor.Execute(ctx, "canceled", "input")
	assert.Error(t, err)
	assert.Nil(t, result)
}

func TestExecuteAsync_Success(t *testing.T) {
	executor := NewLocalFunctionExecutor(5)
	executor.Start(context.Background())

	handler := func(ctx context.Context, input any) (any, error) {
		time.Sleep(50 * time.Millisecond)
		return "async_result", nil
	}

	executor.RegisterFunction("async_test", handler)

	jobID, err := executor.ExecuteAsync(context.Background(), "async_test", "input_value")
	assert.NoError(t, err)
	assert.NotEmpty(t, jobID)

	// Wait for completion
	time.Sleep(200 * time.Millisecond)

	result, err := executor.GetResult(context.Background(), jobID)
	assert.NoError(t, err)
	assert.NotNil(t, result)

	// Check result structure
	resultMap, ok := result.(map[string]any)
	assert.True(t, ok)
	assert.Equal(t, "completed", resultMap["status"])
	assert.Equal(t, "async_result", resultMap["result"])
}

func TestExecuteAsync_FunctionNotRegistered(t *testing.T) {
	executor := NewLocalFunctionExecutor(5)
	executor.Start(context.Background())

	jobID, err := executor.ExecuteAsync(context.Background(), "nonexistent", "input")
	assert.Error(t, err)
	assert.Empty(t, jobID)
	assert.Contains(t, err.Error(), "not registered")
}

func TestExecuteAsync_WithError(t *testing.T) {
	executor := NewLocalFunctionExecutor(5)
	executor.Start(context.Background())

	handler := func(ctx context.Context, input any) (any, error) {
		return nil, errors.New("async error")
	}

	executor.RegisterFunction("async_failing", handler)

	jobID, err := executor.ExecuteAsync(context.Background(), "async_failing", "input")
	assert.NoError(t, err)
	assert.NotEmpty(t, jobID)

	// Wait for completion
	time.Sleep(100 * time.Millisecond)

	result, err := executor.GetResult(context.Background(), jobID)
	assert.NoError(t, err)
	assert.NotNil(t, result)

	resultMap, ok := result.(map[string]any)
	assert.True(t, ok)
	assert.Equal(t, "failed", resultMap["status"])
	assert.Contains(t, resultMap, "error")
}

func TestGetResult_NotFound(t *testing.T) {
	executor := NewLocalFunctionExecutor(5)

	result, err := executor.GetResult(context.Background(), "invalid_job_id")
	assert.Error(t, err)
	assert.Nil(t, result)
	assert.Contains(t, err.Error(), "not found")
}

func TestIsHealthy_NotStarted(t *testing.T) {
	executor := NewLocalFunctionExecutor(5)
	assert.False(t, executor.IsHealthy(context.Background()))
}

func TestIsHealthy_Started(t *testing.T) {
	executor := NewLocalFunctionExecutor(5)
	executor.Start(context.Background())
	assert.True(t, executor.IsHealthy(context.Background()))
}

func TestGetMetrics_Success(t *testing.T) {
	executor := NewLocalFunctionExecutor(5)
	executor.Start(context.Background())

	handler := func(ctx context.Context, input any) (any, error) {
		// Small sleep ensures measurable latency on all platforms (incl. Windows low-resolution clock)
		time.Sleep(time.Millisecond)
		return "result", nil
	}

	executor.RegisterFunction("test", handler)
	executor.Execute(context.Background(), "test", "input")

	metrics, err := executor.GetMetrics("test")
	assert.NoError(t, err)
	assert.NotNil(t, metrics)
	assert.Equal(t, int64(1), metrics.TotalExecutions)
	assert.Equal(t, int64(1), metrics.SuccessfulCalls)
	assert.Equal(t, int64(0), metrics.FailedCalls)
	assert.NotZero(t, metrics.AverageLatency)
	assert.True(t, !metrics.LastExecutedAt.IsZero())
}

func TestGetMetrics_MultipleExecutions(t *testing.T) {
	executor := NewLocalFunctionExecutor(5)
	executor.Start(context.Background())

	handler := func(ctx context.Context, input any) (any, error) {
		return "result", nil
	}

	executor.RegisterFunction("test", handler)

	// Execute multiple times
	for i := 0; i < 5; i++ {
		executor.Execute(context.Background(), "test", "input")
	}

	metrics, _ := executor.GetMetrics("test")
	assert.Equal(t, int64(5), metrics.TotalExecutions)
	assert.Equal(t, int64(5), metrics.SuccessfulCalls)
	assert.Equal(t, int64(0), metrics.FailedCalls)
}

func TestGetMetrics_WithFailures(t *testing.T) {
	executor := NewLocalFunctionExecutor(5)
	executor.Start(context.Background())

	handler := func(ctx context.Context, input any) (any, error) {
		return nil, errors.New("error")
	}

	executor.RegisterFunction("failing", handler)

	// Execute multiple times
	for i := 0; i < 3; i++ {
		executor.Execute(context.Background(), "failing", "input")
	}

	metrics, _ := executor.GetMetrics("failing")
	assert.Equal(t, int64(3), metrics.TotalExecutions)
	assert.Equal(t, int64(0), metrics.SuccessfulCalls)
	assert.Equal(t, int64(3), metrics.FailedCalls)
}

func TestListFunctions(t *testing.T) {
	executor := NewLocalFunctionExecutor(5)
	executor.Start(context.Background())

	handler := func(ctx context.Context, input any) (any, error) {
		return nil, nil
	}

	executor.RegisterFunction("func1", handler)
	executor.RegisterFunction("func2", handler)
	executor.RegisterFunction("func3", handler)

	functions := executor.ListFunctions()
	assert.Len(t, functions, 3)
	assert.Contains(t, functions, "func1")
	assert.Contains(t, functions, "func2")
	assert.Contains(t, functions, "func3")
}

func TestConcurrentExecution(t *testing.T) {
	executor := NewLocalFunctionExecutor(3)
	executor.Start(context.Background())

	handler := func(ctx context.Context, input any) (any, error) {
		time.Sleep(10 * time.Millisecond)
		return "result", nil
	}

	executor.RegisterFunction("concurrent", handler)

	// Execute concurrently with limited concurrency
	done := make(chan bool, 10)
	for i := 0; i < 10; i++ {
		go func() {
			_, _ = executor.Execute(context.Background(), "concurrent", "input")
			done <- true
		}()
	}

	for i := 0; i < 10; i++ {
		<-done
	}

	metrics, _ := executor.GetMetrics("concurrent")
	assert.Equal(t, int64(10), metrics.TotalExecutions)
	assert.Equal(t, int64(10), metrics.SuccessfulCalls)
}

func TestRetryLogic_Success(t *testing.T) {
	executor := NewLocalFunctionExecutor(5)
	executor.Start(context.Background())

	attempt := 0
	handler := func(ctx context.Context, input any) (any, error) {
		attempt++
		if attempt < 3 {
			return nil, errors.New("temporary error")
		}
		return "success", nil
	}

	executor.RegisterFunction("retry_test", handler)

	// Set retry count
	metadata, _ := executor.GetMetadata("retry_test")
	metadata.Retries = 3

	result, err := executor.Execute(context.Background(), "retry_test", "input")
	assert.NoError(t, err)
	assert.Equal(t, "success", result)
	assert.Equal(t, 3, attempt)
}

func TestRetryLogic_Failure(t *testing.T) {
	executor := NewLocalFunctionExecutor(5)
	executor.Start(context.Background())

	handler := func(ctx context.Context, input any) (any, error) {
		return nil, errors.New("persistent error")
	}

	executor.RegisterFunction("retry_fail", handler)

	metadata, _ := executor.GetMetadata("retry_fail")
	metadata.Retries = 3

	result, err := executor.Execute(context.Background(), "retry_fail", "input")
	assert.Error(t, err)
	assert.Nil(t, result)
	assert.Equal(t, "persistent error", err.Error())
}

func TestDeregisterAndReregister(t *testing.T) {
	executor := NewLocalFunctionExecutor(5)
	executor.Start(context.Background())

	handler := func(ctx context.Context, input any) (any, error) {
		return "result", nil
	}

	executor.RegisterFunction("test", handler)
	executor.DeregisterFunction("test")

	// Should be able to register again
	err := executor.RegisterFunction("test", handler)
	assert.NoError(t, err)
}

func TestGetMetadata_NotFound(t *testing.T) {
	executor := NewLocalFunctionExecutor(5)

	metadata, err := executor.GetMetadata("nonexistent")
	assert.Error(t, err)
	assert.Nil(t, metadata)
	assert.Contains(t, err.Error(), "not found")
}

func TestExecuteMultipleTimes(t *testing.T) {
	executor := NewLocalFunctionExecutor(5)
	executor.Start(context.Background())

	callCount := 0
	handler := func(ctx context.Context, input any) (any, error) {
		callCount++
		return callCount, nil
	}

	executor.RegisterFunction("counter", handler)

	// Execute same function multiple times
	for i := 1; i <= 3; i++ {
		result, err := executor.Execute(context.Background(), "counter", nil)
		assert.NoError(t, err)
		assert.Equal(t, i, result)
	}
}
