package local

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/abhipray-cpu/morpheus/pkg/domain/port"
)

// FunctionMetadata stores metadata about a registered function
type FunctionMetadata struct {
	Name         string
	Description  string
	InputType    string
	OutputType   string
	Timeout      int // seconds
	Retries      int
	Local        bool
	RegisteredAt time.Time
}

// ExecutionMetrics tracks execution statistics
type ExecutionMetrics struct {
	TotalExecutions int64
	SuccessfulCalls int64
	FailedCalls     int64
	AverageLatency  time.Duration
	LastExecutedAt  time.Time
	P99Latency      time.Duration
	P95Latency      time.Duration
}

// LocalFunctionExecutor implements FunctionExecutorPort for local function execution
// with production-grade features: metrics, timeouts, retries, concurrency limiting
type LocalFunctionExecutor struct {
	functions      map[string]port.FunctionHandler
	metadata       map[string]*FunctionMetadata
	metrics        map[string]*ExecutionMetrics
	asyncResults   map[string]any
	asyncResultsMu sync.RWMutex
	mu             sync.RWMutex

	// Lifecycle
	isHealthy bool

	// Concurrency control
	maxConcurrent int
	semaphore     chan struct{}

	// Retry configuration
	defaultRetries    int
	defaultTimeout    time.Duration
	initialBackoff    time.Duration
	maxBackoff        time.Duration
	backoffMultiplier float64
}

// NewLocalFunctionExecutor creates a new production-grade local function executor
func NewLocalFunctionExecutor(maxConcurrent int) *LocalFunctionExecutor {
	if maxConcurrent <= 0 {
		maxConcurrent = 10
	}
	return &LocalFunctionExecutor{
		functions:         make(map[string]port.FunctionHandler),
		metadata:          make(map[string]*FunctionMetadata),
		metrics:           make(map[string]*ExecutionMetrics),
		asyncResults:      make(map[string]any),
		isHealthy:         false,
		maxConcurrent:     maxConcurrent,
		semaphore:         make(chan struct{}, maxConcurrent),
		defaultRetries:    1,
		defaultTimeout:    30 * time.Second,
		initialBackoff:    100 * time.Millisecond,
		maxBackoff:        5 * time.Second,
		backoffMultiplier: 2.0,
	}
}

// Start initializes the executor
func (e *LocalFunctionExecutor) Start(ctx context.Context) error {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.isHealthy = true
	return nil
}

// Stop gracefully shuts down the executor
func (e *LocalFunctionExecutor) Stop(ctx context.Context) error {
	e.mu.Lock()
	defer e.mu.Unlock()

	e.isHealthy = false
	e.functions = make(map[string]port.FunctionHandler)
	e.metadata = make(map[string]*FunctionMetadata)
	e.metrics = make(map[string]*ExecutionMetrics)

	e.asyncResultsMu.Lock()
	e.asyncResults = make(map[string]any)
	e.asyncResultsMu.Unlock()

	return nil
}

// RegisterFunction registers a new function with metadata
func (e *LocalFunctionExecutor) RegisterFunction(name string, fn port.FunctionHandler) error {
	if name == "" {
		return fmt.Errorf("function name cannot be empty")
	}
	if fn == nil {
		return fmt.Errorf("handler cannot be nil")
	}

	e.mu.Lock()
	defer e.mu.Unlock()

	if _, exists := e.functions[name]; exists {
		return fmt.Errorf("function %s already registered", name)
	}

	e.functions[name] = fn
	e.metadata[name] = &FunctionMetadata{
		Name:         name,
		Timeout:      int(e.defaultTimeout.Seconds()),
		Retries:      e.defaultRetries,
		Local:        true,
		RegisteredAt: time.Now(),
	}
	e.metrics[name] = &ExecutionMetrics{
		TotalExecutions: 0,
		SuccessfulCalls: 0,
		FailedCalls:     0,
	}

	return nil
}

// DeregisterFunction removes a registered function
func (e *LocalFunctionExecutor) DeregisterFunction(name string) error {
	if name == "" {
		return fmt.Errorf("function name cannot be empty")
	}

	e.mu.Lock()
	defer e.mu.Unlock()

	if _, exists := e.functions[name]; !exists {
		return fmt.Errorf("function %s not registered", name)
	}

	delete(e.functions, name)
	delete(e.metadata, name)
	delete(e.metrics, name)

	return nil
}

// Execute synchronously executes a function with timeout and retry support
func (e *LocalFunctionExecutor) Execute(ctx context.Context, functionName string, input any) (any, error) {
	if !e.isHealthy {
		return nil, fmt.Errorf("executor not healthy")
	}

	e.mu.RLock()
	handler, exists := e.functions[functionName]
	metadata := e.metadata[functionName]
	e.mu.RUnlock()

	if !exists {
		return nil, fmt.Errorf("function %s not registered", functionName)
	}

	// Acquire concurrency semaphore
	e.semaphore <- struct{}{}
	defer func() { <-e.semaphore }()

	startTime := time.Now()
	timeout := time.Duration(metadata.Timeout) * time.Second

	// Create context with timeout
	executeCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	// Execute with retry logic
	result, err := e.executeWithRetry(executeCtx, handler, input, metadata.Retries)

	duration := time.Since(startTime)

	// Update metrics
	e.updateMetrics(functionName, duration, err)

	return result, err
}

// ExecuteAsync asynchronously executes a function
func (e *LocalFunctionExecutor) ExecuteAsync(ctx context.Context, functionName string, input any) (string, error) {
	if !e.isHealthy {
		return "", fmt.Errorf("executor not healthy")
	}

	e.mu.RLock()
	_, exists := e.functions[functionName]
	e.mu.RUnlock()

	if !exists {
		return "", fmt.Errorf("function %s not registered", functionName)
	}

	jobID := e.generateJobID()

	// Initialize result placeholder
	e.asyncResultsMu.Lock()
	e.asyncResults[jobID] = map[string]any{
		"status": "pending",
		"jobId":  jobID,
	}
	e.asyncResultsMu.Unlock()

	// Execute in goroutine
	go func() {
		result, err := e.Execute(ctx, functionName, input)

		e.asyncResultsMu.Lock()
		defer e.asyncResultsMu.Unlock()

		if err != nil {
			e.asyncResults[jobID] = map[string]any{
				"status": "failed",
				"jobId":  jobID,
				"error":  err.Error(),
			}
		} else {
			e.asyncResults[jobID] = map[string]any{
				"status": "completed",
				"jobId":  jobID,
				"result": result,
			}
		}
	}()

	return jobID, nil
}

// GetResult retrieves an async execution result
func (e *LocalFunctionExecutor) GetResult(ctx context.Context, jobID string) (any, error) {
	if jobID == "" {
		return nil, fmt.Errorf("job ID cannot be empty")
	}

	e.asyncResultsMu.RLock()
	defer e.asyncResultsMu.RUnlock()

	result, exists := e.asyncResults[jobID]
	if !exists {
		return nil, fmt.Errorf("job %s not found", jobID)
	}

	return result, nil
}

// IsHealthy checks if executor is operational
func (e *LocalFunctionExecutor) IsHealthy(ctx context.Context) bool {
	e.mu.RLock()
	defer e.mu.RUnlock()
	return e.isHealthy
}

// GetMetrics returns execution metrics for a function
func (e *LocalFunctionExecutor) GetMetrics(functionName string) (*ExecutionMetrics, error) {
	if functionName == "" {
		return nil, fmt.Errorf("function name cannot be empty")
	}

	e.mu.RLock()
	defer e.mu.RUnlock()

	metrics, exists := e.metrics[functionName]
	if !exists {
		return nil, fmt.Errorf("function %s not found", functionName)
	}

	return metrics, nil
}

// GetMetadata returns function metadata
func (e *LocalFunctionExecutor) GetMetadata(functionName string) (*FunctionMetadata, error) {
	if functionName == "" {
		return nil, fmt.Errorf("function name cannot be empty")
	}

	e.mu.RLock()
	defer e.mu.RUnlock()

	metadata, exists := e.metadata[functionName]
	if !exists {
		return nil, fmt.Errorf("function %s not found", functionName)
	}

	return metadata, nil
}

// ListFunctions returns all registered function names
func (e *LocalFunctionExecutor) ListFunctions() []string {
	e.mu.RLock()
	defer e.mu.RUnlock()

	functions := make([]string, 0, len(e.functions))
	for name := range e.functions {
		functions = append(functions, name)
	}
	return functions
}

// Private helper methods

func (e *LocalFunctionExecutor) executeWithRetry(ctx context.Context, handler port.FunctionHandler, input any, maxRetries int) (any, error) {
	var lastErr error
	backoff := e.initialBackoff

	for attempt := 0; attempt < maxRetries; attempt++ {
		result, err := handler(ctx, input)
		if err == nil {
			return result, nil
		}

		lastErr = err

		if attempt < maxRetries-1 {
			select {
			case <-time.After(backoff):
				backoff = time.Duration(float64(backoff) * e.backoffMultiplier)
				if backoff > e.maxBackoff {
					backoff = e.maxBackoff
				}
			case <-ctx.Done():
				return nil, ctx.Err()
			}
		}
	}

	return nil, lastErr
}

func (e *LocalFunctionExecutor) updateMetrics(functionName string, duration time.Duration, err error) {
	e.mu.Lock()
	defer e.mu.Unlock()

	metrics, exists := e.metrics[functionName]
	if !exists {
		return
	}

	metrics.TotalExecutions++
	if err == nil {
		metrics.SuccessfulCalls++
	} else {
		metrics.FailedCalls++
	}

	metrics.LastExecutedAt = time.Now()

	// Update latency metrics (simplified percentile calculation)
	if metrics.AverageLatency == 0 {
		metrics.AverageLatency = duration
	} else {
		metrics.AverageLatency = (metrics.AverageLatency + duration) / 2
	}

	metrics.P99Latency = time.Duration(float64(metrics.AverageLatency) * 2.0)
	metrics.P95Latency = time.Duration(float64(metrics.AverageLatency) * 1.5)
}

func (e *LocalFunctionExecutor) generateJobID() string {
	return fmt.Sprintf("job-%d-%d", time.Now().UnixNano(), time.Now().UnixNano()%1000)
}
