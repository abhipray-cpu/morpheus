package serverless

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

// MockServerlessProvider for testing
type MockServerlessProvider struct {
	invokeFunc    func(ctx context.Context, functionName string, payload any) (any, error)
	isHealthyFunc func(ctx context.Context) error
}

func (m *MockServerlessProvider) Invoke(ctx context.Context, functionName string, payload any) (any, error) {
	if m.invokeFunc != nil {
		return m.invokeFunc(ctx, functionName, payload)
	}
	return nil, nil
}

func (m *MockServerlessProvider) IsHealthy(ctx context.Context) error {
	if m.isHealthyFunc != nil {
		return m.isHealthyFunc(ctx)
	}
	return nil
}

func TestServerlessFunctionExecutor_Start(t *testing.T) {
	provider := &MockServerlessProvider{
		isHealthyFunc: func(ctx context.Context) error {
			return nil
		},
	}

	config := &ServerlessConfig{
		Provider:       ProviderAWS,
		Region:         "us-east-1",
		DefaultTimeout: 30 * time.Second,
		MaxConcurrent:  20,
	}

	executor := NewServerlessFunctionExecutor(config, provider)
	err := executor.Start(context.Background())

	assert.NoError(t, err)
	assert.True(t, executor.IsHealthy(context.Background()))
}

func TestServerlessFunctionExecutor_StartProviderFailure(t *testing.T) {
	provider := &MockServerlessProvider{
		isHealthyFunc: func(ctx context.Context) error {
			return errors.New("provider connection failed")
		},
	}

	config := &ServerlessConfig{
		Provider:       ProviderAWS,
		DefaultTimeout: 30 * time.Second,
		MaxConcurrent:  20,
	}

	executor := NewServerlessFunctionExecutor(config, provider)
	err := executor.Start(context.Background())

	assert.Error(t, err)
	assert.Contains(t, err.Error(), "provider health check failed")
}

func TestRegisterFunction_Success(t *testing.T) {
	provider := &MockServerlessProvider{}
	config := &ServerlessConfig{Provider: ProviderAWS}
	executor := NewServerlessFunctionExecutor(config, provider)
	executor.Start(context.Background())

	err := executor.RegisterFunction("my-function", nil)
	assert.NoError(t, err)

	functions := executor.ListFunctions()
	assert.Contains(t, functions, "my-function")

	metadata, _ := executor.GetMetadata("my-function")
	assert.NotNil(t, metadata)
	assert.Equal(t, "my-function", metadata.Name)
	assert.False(t, metadata.Local)
	assert.False(t, metadata.IsWarm) // Should not be warm initially

	// Verify circuit breaker exists
	state, err := executor.GetCircuitBreakerState("my-function")
	assert.NoError(t, err)
	assert.Equal(t, CircuitClosed, state)
}

func TestRegisterFunction_DuplicateName(t *testing.T) {
	provider := &MockServerlessProvider{}
	config := &ServerlessConfig{Provider: ProviderAWS}
	executor := NewServerlessFunctionExecutor(config, provider)

	executor.RegisterFunction("duplicate", nil)
	err := executor.RegisterFunction("duplicate", nil)

	assert.Error(t, err)
	assert.Contains(t, err.Error(), "already registered")
}

func TestRegisterFunction_EmptyName(t *testing.T) {
	provider := &MockServerlessProvider{}
	config := &ServerlessConfig{Provider: ProviderAWS}
	executor := NewServerlessFunctionExecutor(config, provider)

	err := executor.RegisterFunction("", nil)

	assert.Error(t, err)
	assert.Contains(t, err.Error(), "name cannot be empty")
}

func TestDeregisterFunction_Success(t *testing.T) {
	provider := &MockServerlessProvider{}
	config := &ServerlessConfig{Provider: ProviderAWS}
	executor := NewServerlessFunctionExecutor(config, provider)

	executor.RegisterFunction("to-delete", nil)
	err := executor.DeregisterFunction("to-delete")

	assert.NoError(t, err)
	functions := executor.ListFunctions()
	assert.NotContains(t, functions, "to-delete")
}

func TestExecute_Success(t *testing.T) {
	provider := &MockServerlessProvider{
		invokeFunc: func(ctx context.Context, functionName string, payload any) (any, error) {
			return "success_result", nil
		},
	}

	config := &ServerlessConfig{
		Provider:       ProviderAWS,
		DefaultTimeout: 30 * time.Second,
		MaxConcurrent:  20,
	}

	executor := NewServerlessFunctionExecutor(config, provider)
	executor.Start(context.Background())

	executor.RegisterFunction("test-func", nil)

	result, err := executor.Execute(context.Background(), "test-func", "input")
	assert.NoError(t, err)
	assert.NotNil(t, result)
	assert.Equal(t, "success_result", result)
}

func TestExecute_FunctionNotRegistered(t *testing.T) {
	provider := &MockServerlessProvider{}
	config := &ServerlessConfig{Provider: ProviderAWS}

	executor := NewServerlessFunctionExecutor(config, provider)
	executor.Start(context.Background())

	result, err := executor.Execute(context.Background(), "nonexistent", "input")
	assert.Error(t, err)
	assert.Nil(t, result)
	assert.Contains(t, err.Error(), "not registered")
}

func TestExecute_ExecutorNotHealthy(t *testing.T) {
	provider := &MockServerlessProvider{}
	config := &ServerlessConfig{Provider: ProviderAWS}

	executor := NewServerlessFunctionExecutor(config, provider)
	// Don't start - not healthy

	executor.RegisterFunction("test-func", nil)

	result, err := executor.Execute(context.Background(), "test-func", "input")
	assert.Error(t, err)
	assert.Nil(t, result)
	assert.Contains(t, err.Error(), "not healthy")
}

func TestExecute_InvocationError(t *testing.T) {
	provider := &MockServerlessProvider{
		invokeFunc: func(ctx context.Context, functionName string, payload any) (any, error) {
			return nil, errors.New("invocation failed")
		},
	}

	config := &ServerlessConfig{
		Provider:       ProviderAWS,
		DefaultTimeout: 30 * time.Second,
		MaxConcurrent:  20,
	}

	executor := NewServerlessFunctionExecutor(config, provider)
	executor.Start(context.Background())

	executor.RegisterFunction("failing-func", nil)

	result, err := executor.Execute(context.Background(), "failing-func", "input")
	assert.Error(t, err)
	assert.Nil(t, result)
}

func TestExecute_WithTimeout(t *testing.T) {
	provider := &MockServerlessProvider{
		invokeFunc: func(ctx context.Context, functionName string, payload any) (any, error) {
			<-ctx.Done()
			return nil, ctx.Err()
		},
	}

	config := &ServerlessConfig{
		Provider:       ProviderAWS,
		DefaultTimeout: 1 * time.Second,
		MaxConcurrent:  20,
	}

	executor := NewServerlessFunctionExecutor(config, provider)
	executor.Start(context.Background())

	executor.RegisterFunction("slow-func", nil)

	result, err := executor.Execute(context.Background(), "slow-func", "input")
	assert.Error(t, err)
	assert.Nil(t, result)
}

func TestExecuteAsync_Success(t *testing.T) {
	provider := &MockServerlessProvider{
		invokeFunc: func(ctx context.Context, functionName string, payload any) (any, error) {
			time.Sleep(50 * time.Millisecond)
			return "async-result", nil
		},
	}

	config := &ServerlessConfig{
		Provider:       ProviderAWS,
		DefaultTimeout: 30 * time.Second,
		MaxConcurrent:  20,
	}

	executor := NewServerlessFunctionExecutor(config, provider)
	executor.Start(context.Background())

	executor.RegisterFunction("async-func", nil)

	jobID, err := executor.ExecuteAsync(context.Background(), "async-func", "input")
	assert.NoError(t, err)
	assert.NotEmpty(t, jobID)

	// Wait for completion
	time.Sleep(200 * time.Millisecond)

	result, err := executor.GetResult(context.Background(), jobID)
	assert.NoError(t, err)
	assert.NotNil(t, result)

	resultMap, ok := result.(map[string]any)
	assert.True(t, ok)
	assert.Equal(t, "completed", resultMap["status"])
	assert.Equal(t, "async-result", resultMap["result"])
}

func TestExecuteAsync_FunctionNotRegistered(t *testing.T) {
	provider := &MockServerlessProvider{}
	config := &ServerlessConfig{Provider: ProviderAWS}

	executor := NewServerlessFunctionExecutor(config, provider)
	executor.Start(context.Background())

	jobID, err := executor.ExecuteAsync(context.Background(), "nonexistent", "input")
	assert.Error(t, err)
	assert.Empty(t, jobID)
}

func TestGetResult_NotFound(t *testing.T) {
	provider := &MockServerlessProvider{}
	config := &ServerlessConfig{Provider: ProviderAWS}

	executor := NewServerlessFunctionExecutor(config, provider)

	result, err := executor.GetResult(context.Background(), "invalid-id")
	assert.Error(t, err)
	assert.Nil(t, result)
	assert.Contains(t, err.Error(), "not found")
}

func TestGetMetadata_Success(t *testing.T) {
	provider := &MockServerlessProvider{}
	config := &ServerlessConfig{Provider: ProviderAWS}
	executor := NewServerlessFunctionExecutor(config, provider)

	executor.RegisterFunction("test-func", nil)

	retrieved, err := executor.GetMetadata("test-func")
	assert.NoError(t, err)
	assert.NotNil(t, retrieved)
	assert.Equal(t, "test-func", retrieved.Name)
	assert.False(t, retrieved.Local)
}

func TestGetMetrics_MultipleExecutions(t *testing.T) {
	provider := &MockServerlessProvider{
		invokeFunc: func(ctx context.Context, functionName string, payload any) (any, error) {
			return "result", nil
		},
	}

	config := &ServerlessConfig{
		Provider:       ProviderAWS,
		DefaultTimeout: 30 * time.Second,
		MaxConcurrent:  20,
	}

	executor := NewServerlessFunctionExecutor(config, provider)
	executor.Start(context.Background())

	executor.RegisterFunction("metric-func", nil)

	// Execute multiple times
	for i := 0; i < 3; i++ {
		executor.Execute(context.Background(), "metric-func", "input")
	}

	metrics, _ := executor.GetMetrics("metric-func")
	assert.Equal(t, int64(3), metrics.TotalExecutions)
	assert.Equal(t, int64(3), metrics.SuccessfulCalls)
	assert.Equal(t, int64(0), metrics.FailedCalls)
}

func TestListFunctions_Multiple(t *testing.T) {
	provider := &MockServerlessProvider{}
	config := &ServerlessConfig{Provider: ProviderAWS}
	executor := NewServerlessFunctionExecutor(config, provider)

	for i := 1; i <= 5; i++ {
		executor.RegisterFunction("func"+string(rune(48+i)), nil)
	}

	functions := executor.ListFunctions()
	assert.Len(t, functions, 5)
}

func TestIsHealthy_NotStarted(t *testing.T) {
	provider := &MockServerlessProvider{}
	config := &ServerlessConfig{Provider: ProviderAWS}
	executor := NewServerlessFunctionExecutor(config, provider)

	isHealthy := executor.IsHealthy(context.Background())
	assert.False(t, isHealthy)
}

func TestIsHealthy_Started(t *testing.T) {
	provider := &MockServerlessProvider{
		isHealthyFunc: func(ctx context.Context) error {
			return nil
		},
	}

	config := &ServerlessConfig{Provider: ProviderAWS}
	executor := NewServerlessFunctionExecutor(config, provider)
	executor.Start(context.Background())

	isHealthy := executor.IsHealthy(context.Background())
	assert.True(t, isHealthy)
}

func TestConcurrency_MaxConcurrentLimit(t *testing.T) {
	executedCount := 0
	maxConcurrent := 0
	var mu sync.Mutex

	provider := &MockServerlessProvider{
		invokeFunc: func(ctx context.Context, functionName string, payload any) (any, error) {
			mu.Lock()
			executedCount++
			if executedCount > maxConcurrent {
				maxConcurrent = executedCount
			}
			mu.Unlock()

			time.Sleep(50 * time.Millisecond)

			mu.Lock()
			executedCount--
			mu.Unlock()

			return "result", nil
		},
	}

	config := &ServerlessConfig{
		Provider:       ProviderAWS,
		DefaultTimeout: 30 * time.Second,
		MaxConcurrent:  3,
	}

	executor := NewServerlessFunctionExecutor(config, provider)
	executor.Start(context.Background())

	executor.RegisterFunction("concurrent-func", nil)

	// Execute 10 times concurrently
	done := make(chan bool, 10)
	for i := 0; i < 10; i++ {
		go func() {
			_, _ = executor.Execute(context.Background(), "concurrent-func", "input")
			done <- true
		}()
	}

	for i := 0; i < 10; i++ {
		<-done
	}

	assert.LessOrEqual(t, maxConcurrent, 3)
}

func TestRetryLogic_Success(t *testing.T) {
	attempt := 0
	provider := &MockServerlessProvider{
		invokeFunc: func(ctx context.Context, functionName string, payload any) (any, error) {
			attempt++
			if attempt < 3 {
				return nil, errors.New("temporary error")
			}
			return "success", nil
		},
	}

	config := &ServerlessConfig{
		Provider:          ProviderAWS,
		DefaultTimeout:    30 * time.Second,
		MaxConcurrent:     20,
		InitialBackoff:    10 * time.Millisecond,
		MaxBackoff:        100 * time.Millisecond,
		BackoffMultiplier: 2.0,
	}

	executor := NewServerlessFunctionExecutor(config, provider)
	executor.Start(context.Background())

	executor.RegisterFunction("retry-func", nil)
	metadata, _ := executor.GetMetadata("retry-func")
	metadata.Retries = 3

	result, err := executor.Execute(context.Background(), "retry-func", "input")
	assert.NoError(t, err)
	assert.Equal(t, "success", result)
	assert.Equal(t, 3, attempt)
}

func TestStop_CleansUp(t *testing.T) {
	provider := &MockServerlessProvider{}
	config := &ServerlessConfig{Provider: ProviderAWS}
	executor := NewServerlessFunctionExecutor(config, provider)

	executor.RegisterFunction("cleanup-func", nil)

	executor.Stop(context.Background())
	assert.False(t, executor.IsHealthy(context.Background()))

	functions := executor.ListFunctions()
	assert.Empty(t, functions)
}

func TestCircuitBreaker_OpenOnFailures(t *testing.T) {
	callCount := 0
	provider := &MockServerlessProvider{
		invokeFunc: func(ctx context.Context, functionName string, payload any) (any, error) {
			callCount++
			return nil, fmt.Errorf("simulated failure")
		},
	}

	config := &ServerlessConfig{
		Provider:                ProviderAWS,
		DefaultTimeout:          30 * time.Second,
		MaxConcurrent:           20,
		CircuitBreakerThreshold: 0.5, // 50% failure rate
		CircuitBreakerTimeout:   1 * time.Second,
	}

	executor := NewServerlessFunctionExecutor(config, provider)
	executor.Start(context.Background())
	executor.RegisterFunction("circuit-func", nil)

	// Execute multiple times to trigger circuit breaker
	for i := 0; i < 5; i++ {
		_, _ = executor.Execute(context.Background(), "circuit-func", "input")
	}

	// Circuit breaker should be open
	state, _ := executor.GetCircuitBreakerState("circuit-func")
	assert.Equal(t, CircuitOpen, state)

	// Next execution should be rejected
	_, err := executor.Execute(context.Background(), "circuit-func", "input")
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "circuit breaker is open")
}

func TestFunctionWarming_Enabled(t *testing.T) {
	warmCalls := 0
	provider := &MockServerlessProvider{
		invokeFunc: func(ctx context.Context, functionName string, payload any) (any, error) {
			// Track warm calls (payload with __warm field)
			if p, ok := payload.(map[string]any); ok {
				if _, isWarm := p["__warm"]; isWarm {
					warmCalls++
				}
			}
			return "result", nil
		},
	}

	config := &ServerlessConfig{
		Provider:        ProviderAWS,
		DefaultTimeout:  30 * time.Second,
		MaxConcurrent:   20,
		WarmingEnabled:  true,
		WarmingInterval: 100 * time.Millisecond,
	}

	executor := NewServerlessFunctionExecutor(config, provider)
	executor.Start(context.Background())
	executor.RegisterFunction("warm-func", nil)

	// Wait for warming to occur
	time.Sleep(200 * time.Millisecond)

	// Check function is marked as warm
	metadata, _ := executor.GetMetadata("warm-func")
	assert.True(t, metadata.IsWarm)
	assert.False(t, metadata.LastWarmed.IsZero())

	executor.Stop(context.Background())
}

func TestGetCircuitBreakerState_NotFound(t *testing.T) {
	provider := &MockServerlessProvider{}
	config := &ServerlessConfig{Provider: ProviderAWS}
	executor := NewServerlessFunctionExecutor(config, provider)

	_, err := executor.GetCircuitBreakerState("nonexistent")
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "not found")
}
