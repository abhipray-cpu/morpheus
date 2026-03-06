package mocks

import (
	"context"
	"sync"
	"time"

	"github.com/abhipray-cpu/morpheus/pkg/domain/entity"
)

// ExecutionMetrics represents execution statistics
type ExecutionMetrics struct {
	TotalExecutions int64
	SuccessfulCalls int64
	FailedCalls     int64
	AverageLatency  time.Duration
	LastExecutedAt  time.Time
	P99Latency      time.Duration
	P95Latency      time.Duration
}

// MockFunctionExecutor is a mock implementation of FunctionExecutor for testing
type MockFunctionExecutor struct {
	ExecuteFunc      func(ctx context.Context, functionName string, input any) (any, error)
	ExecuteAsyncFunc func(ctx context.Context, functionName string, input any) (string, error)
	GetResultFunc    func(ctx context.Context, jobID string) (any, error)
	IsHealthyFunc    func(ctx context.Context) bool
	GetMetricsFunc   func(functionName string) (*ExecutionMetrics, error)
	mu               sync.Mutex
	Calls            int
}

func (m *MockFunctionExecutor) Execute(ctx context.Context, functionName string, input any) (any, error) {
	m.mu.Lock()
	m.Calls++
	m.mu.Unlock()

	if m.ExecuteFunc != nil {
		return m.ExecuteFunc(ctx, functionName, input)
	}
	return nil, nil
}

func (m *MockFunctionExecutor) ExecuteAsync(ctx context.Context, functionName string, input any) (string, error) {
	m.mu.Lock()
	m.Calls++
	m.mu.Unlock()

	if m.ExecuteAsyncFunc != nil {
		return m.ExecuteAsyncFunc(ctx, functionName, input)
	}
	return "mock-job-id", nil
}

func (m *MockFunctionExecutor) GetResult(ctx context.Context, jobID string) (any, error) {
	if m.GetResultFunc != nil {
		return m.GetResultFunc(ctx, jobID)
	}
	return nil, nil
}

func (m *MockFunctionExecutor) IsHealthy(ctx context.Context) bool {
	if m.IsHealthyFunc != nil {
		return m.IsHealthyFunc(ctx)
	}
	return true
}

func (m *MockFunctionExecutor) GetMetrics(functionName string) (*ExecutionMetrics, error) {
	if m.GetMetricsFunc != nil {
		return m.GetMetricsFunc(functionName)
	}
	return &ExecutionMetrics{}, nil
}

// MockTransformer is a mock implementation of Transformer for testing
type MockTransformer struct {
	TransformFunc    func(ctx context.Context, name string, value any, params map[string]any) (any, error)
	CanTransformFunc func(name string) bool
	mu               sync.Mutex
	Calls            int
}

func (m *MockTransformer) Transform(ctx context.Context, name string, value any, params map[string]any) (any, error) {
	m.mu.Lock()
	m.Calls++
	m.mu.Unlock()

	if m.TransformFunc != nil {
		return m.TransformFunc(ctx, name, value, params)
	}
	return value, nil
}

func (m *MockTransformer) CanTransform(name string) bool {
	if m.CanTransformFunc != nil {
		return m.CanTransformFunc(name)
	}
	return true
}

// MockRuleEngine is a mock implementation of RuleEngine for testing
type MockRuleEngine struct {
	EvaluateFunc func(ctx context.Context, data map[string]any) (map[string]any, []string, error)
	CompileFunc  func(ctx context.Context, rules []string) error
	mu           sync.Mutex
	Calls        int
}

func (m *MockRuleEngine) Evaluate(ctx context.Context, data map[string]any) (map[string]any, []string, error) {
	m.mu.Lock()
	m.Calls++
	m.mu.Unlock()

	if m.EvaluateFunc != nil {
		return m.EvaluateFunc(ctx, data)
	}
	return data, []string{}, nil
}

func (m *MockRuleEngine) Compile(ctx context.Context, rules []string) error {
	if m.CompileFunc != nil {
		return m.CompileFunc(ctx, rules)
	}
	return nil
}

// MockStageExecutor provides controlled execution for testing
type MockStageExecutor struct {
	Results map[string]any
	Errors  map[string]error
	Delays  map[string]int // milliseconds
	mu      sync.Mutex
}

func NewMockStageExecutor() *MockStageExecutor {
	return &MockStageExecutor{
		Results: make(map[string]any),
		Errors:  make(map[string]error),
		Delays:  make(map[string]int),
	}
}

func (m *MockStageExecutor) SetResult(stageName string, result any) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.Results[stageName] = result
}

func (m *MockStageExecutor) SetError(stageName string, err error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.Errors[stageName] = err
}

func (m *MockStageExecutor) SetDelay(stageName string, delayMs int) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.Delays[stageName] = delayMs
}

func (m *MockStageExecutor) Execute(ctx context.Context, stageName string, input any) (any, error) {
	m.mu.Lock()
	result, hasResult := m.Results[stageName]
	err, hasError := m.Errors[stageName]
	m.mu.Unlock()

	if hasError {
		return nil, err
	}

	if hasResult {
		return result, nil
	}

	return input, nil
}

// NewMockPipeline creates a mock pipeline for testing
func NewMockPipeline() *entity.Pipeline {
	pipeline := entity.NewPipeline("mock-pipeline", "Mock Pipeline")
	return pipeline
}
