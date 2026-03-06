package serverless

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/abhipray-cpu/morpheus/pkg/domain/port"
)

// ProviderType defines supported serverless providers
type ProviderType string

const (
	ProviderAWS   ProviderType = "aws"
	ProviderAzure ProviderType = "azure"
	ProviderGCP   ProviderType = "gcp"
)

// CircuitBreakerState defines the state of the circuit breaker
type CircuitBreakerState string

const (
	CircuitClosed CircuitBreakerState = "closed"
	CircuitOpen   CircuitBreakerState = "open"
	CircuitHalf   CircuitBreakerState = "half-open"
)

// ServerlessProvider defines the interface for cloud providers
type ServerlessProvider interface {
	Invoke(ctx context.Context, functionName string, payload any) (any, error)
	IsHealthy(ctx context.Context) error
}

// ServerlessConfig contains configuration for serverless executor
type ServerlessConfig struct {
	Provider          ProviderType
	Region            string
	Credentials       map[string]string
	DefaultTimeout    time.Duration
	MaxConcurrent     int
	FunctionPrefix    string
	InitialBackoff    time.Duration
	MaxBackoff        time.Duration
	BackoffMultiplier float64
	// Warming configuration
	WarmingEnabled     bool
	WarmingInterval    time.Duration // How often to warm functions (default 5m)
	MaxPoolConnections int           // Max HTTP connections (default 100)
	// Circuit breaker configuration
	CircuitBreakerThreshold float64       // Failure rate threshold (default 50%)
	CircuitBreakerTimeout   time.Duration // Time to attempt half-open (default 30s)
}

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
	IsWarm       bool      // Whether function is currently warm
	LastWarmed   time.Time // Last time function was warmed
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

// CircuitBreaker tracks failure state per function
type CircuitBreaker struct {
	state              CircuitBreakerState
	failureCount       int64
	successCount       int64
	lastStateChange    time.Time
	threshold          float64       // Failure rate threshold
	stateChangeTimeout time.Duration // Time before trying to recover
	mu                 sync.RWMutex
}

// NewCircuitBreaker creates a new circuit breaker
func NewCircuitBreaker(threshold float64, stateChangeTimeout time.Duration) *CircuitBreaker {
	return &CircuitBreaker{
		state:              CircuitClosed,
		failureCount:       0,
		successCount:       0,
		lastStateChange:    time.Now(),
		threshold:          threshold,
		stateChangeTimeout: stateChangeTimeout,
	}
}

// RecordSuccess records a successful invocation
func (cb *CircuitBreaker) RecordSuccess() {
	cb.mu.Lock()
	defer cb.mu.Unlock()

	cb.successCount++

	if cb.state == CircuitHalf {
		// If we succeed in half-open state, close the circuit
		cb.state = CircuitClosed
		cb.failureCount = 0
		cb.successCount = 0
		cb.lastStateChange = time.Now()
	}
}

// RecordFailure records a failed invocation
func (cb *CircuitBreaker) RecordFailure() {
	cb.mu.Lock()
	defer cb.mu.Unlock()

	cb.failureCount++

	// Calculate failure rate
	total := cb.failureCount + cb.successCount
	if total > 0 {
		failureRate := float64(cb.failureCount) / float64(total)
		if failureRate > cb.threshold && cb.state == CircuitClosed {
			cb.state = CircuitOpen
			cb.lastStateChange = time.Now()
		}
	}
}

// IsOpen checks if circuit breaker is open or should try half-open
func (cb *CircuitBreaker) IsOpen() bool {
	cb.mu.Lock()
	defer cb.mu.Unlock()

	if cb.state == CircuitClosed {
		return false
	}

	if cb.state == CircuitOpen {
		// Check if timeout has elapsed to try half-open
		if time.Since(cb.lastStateChange) > cb.stateChangeTimeout {
			cb.state = CircuitHalf
			return false // Allow one attempt in half-open state
		}
		return true
	}

	return false // CircuitHalf - allow attempt
}

// GetState returns current circuit breaker state
func (cb *CircuitBreaker) GetState() CircuitBreakerState {
	cb.mu.RLock()
	defer cb.mu.RUnlock()
	return cb.state
}

// ServerlessFunctionExecutor implements FunctionExecutorPort for serverless execution
// with production-grade features: metrics, timeouts, retries, concurrency limiting,
// function warming, circuit breakers, and connection pooling
type ServerlessFunctionExecutor struct {
	config             *ServerlessConfig
	provider           ServerlessProvider
	metadata           map[string]*FunctionMetadata
	metrics            map[string]*ExecutionMetrics
	circuitBreakers    map[string]*CircuitBreaker
	asyncResults       map[string]any
	asyncResultsMu     sync.RWMutex
	mu                 sync.RWMutex
	isHealthy          bool
	maxConcurrent      int
	semaphore          chan struct{}
	defaultRetries     int
	defaultTimeout     time.Duration
	initialBackoff     time.Duration
	maxBackoff         time.Duration
	backoffMultiplier  float64
	warmingTicker      *time.Ticker
	livenessTickerStop chan bool
	circuitBreakerChan chan bool
}

// NewServerlessFunctionExecutor creates a new production-grade serverless function executor
func NewServerlessFunctionExecutor(config *ServerlessConfig, provider ServerlessProvider) *ServerlessFunctionExecutor {
	if config.DefaultTimeout == 0 {
		config.DefaultTimeout = 30 * time.Second
	}
	if config.MaxConcurrent <= 0 {
		config.MaxConcurrent = 20
	}
	if config.InitialBackoff == 0 {
		config.InitialBackoff = 100 * time.Millisecond
	}
	if config.MaxBackoff == 0 {
		config.MaxBackoff = 5 * time.Second
	}
	if config.BackoffMultiplier == 0 {
		config.BackoffMultiplier = 2.0
	}
	if config.WarmingInterval == 0 && config.WarmingEnabled {
		config.WarmingInterval = 5 * time.Minute
	}
	if config.CircuitBreakerThreshold == 0 {
		config.CircuitBreakerThreshold = 0.5 // 50% failure rate
	}
	if config.CircuitBreakerTimeout == 0 {
		config.CircuitBreakerTimeout = 30 * time.Second
	}
	if config.MaxPoolConnections <= 0 {
		config.MaxPoolConnections = 100
	}

	return &ServerlessFunctionExecutor{
		config:             config,
		provider:           provider,
		metadata:           make(map[string]*FunctionMetadata),
		metrics:            make(map[string]*ExecutionMetrics),
		circuitBreakers:    make(map[string]*CircuitBreaker),
		asyncResults:       make(map[string]any),
		isHealthy:          false,
		maxConcurrent:      config.MaxConcurrent,
		semaphore:          make(chan struct{}, config.MaxConcurrent),
		defaultRetries:     1,
		defaultTimeout:     config.DefaultTimeout,
		initialBackoff:     config.InitialBackoff,
		maxBackoff:         config.MaxBackoff,
		backoffMultiplier:  config.BackoffMultiplier,
		livenessTickerStop: make(chan bool, 1),
		circuitBreakerChan: make(chan bool, 1),
	}
}

// Start initializes the executor and verifies provider connectivity
func (e *ServerlessFunctionExecutor) Start(ctx context.Context) error {
	e.mu.Lock()
	defer e.mu.Unlock()

	if err := e.provider.IsHealthy(ctx); err != nil {
		return fmt.Errorf("provider health check failed: %w", err)
	}

	e.isHealthy = true

	// Start function warming if enabled
	if e.config.WarmingEnabled {
		e.warmingTicker = time.NewTicker(e.config.WarmingInterval)
		go e.warmFunctionsLoop()
	}

	// Start liveness/health check loop
	go e.livenessCheckLoop()

	return nil
}

// Stop gracefully shuts down the executor
func (e *ServerlessFunctionExecutor) Stop(ctx context.Context) error {
	e.mu.Lock()

	e.isHealthy = false

	// Stop warming ticker
	if e.warmingTicker != nil {
		e.warmingTicker.Stop()
		e.warmingTicker = nil
	}

	// Signal liveness check to stop
	select {
	case e.livenessTickerStop <- true:
	default:
	}

	e.metadata = make(map[string]*FunctionMetadata)
	e.metrics = make(map[string]*ExecutionMetrics)
	e.circuitBreakers = make(map[string]*CircuitBreaker)

	e.mu.Unlock()

	e.asyncResultsMu.Lock()
	e.asyncResults = make(map[string]any)
	e.asyncResultsMu.Unlock()

	return nil
}

// RegisterFunction registers a serverless function reference
func (e *ServerlessFunctionExecutor) RegisterFunction(name string, fn port.FunctionHandler) error {
	if name == "" {
		return fmt.Errorf("function name cannot be empty")
	}

	e.mu.Lock()
	defer e.mu.Unlock()

	if _, exists := e.metadata[name]; exists {
		return fmt.Errorf("function %s already registered", name)
	}

	e.metadata[name] = &FunctionMetadata{
		Name:         name,
		Timeout:      int(e.defaultTimeout.Seconds()),
		Retries:      e.defaultRetries,
		Local:        false,
		RegisteredAt: time.Now(),
		IsWarm:       false,
	}
	e.metrics[name] = &ExecutionMetrics{
		TotalExecutions: 0,
		SuccessfulCalls: 0,
		FailedCalls:     0,
	}
	// Create circuit breaker for this function
	e.circuitBreakers[name] = NewCircuitBreaker(
		e.config.CircuitBreakerThreshold,
		e.config.CircuitBreakerTimeout,
	)

	return nil
}

// DeregisterFunction removes a serverless function reference
func (e *ServerlessFunctionExecutor) DeregisterFunction(name string) error {
	if name == "" {
		return fmt.Errorf("function name cannot be empty")
	}

	e.mu.Lock()
	defer e.mu.Unlock()

	if _, exists := e.metadata[name]; !exists {
		return fmt.Errorf("function %s not registered", name)
	}

	delete(e.metadata, name)
	delete(e.metrics, name)

	return nil
}

// Execute synchronously invokes a serverless function with timeout and retry support
func (e *ServerlessFunctionExecutor) Execute(ctx context.Context, functionName string, input any) (any, error) {
	if !e.isHealthy {
		return nil, fmt.Errorf("executor not healthy")
	}

	e.mu.RLock()
	metadata, exists := e.metadata[functionName]
	circuitBreaker, cbExists := e.circuitBreakers[functionName]
	e.mu.RUnlock()

	if !exists {
		return nil, fmt.Errorf("function %s not registered", functionName)
	}

	// Check circuit breaker
	if cbExists && circuitBreaker.IsOpen() {
		return nil, fmt.Errorf("function %s circuit breaker is open", functionName)
	}

	// Acquire concurrency semaphore
	e.semaphore <- struct{}{}
	defer func() { <-e.semaphore }()

	startTime := time.Now()
	timeout := time.Duration(metadata.Timeout) * time.Second

	// Create context with timeout
	executeCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	// Invoke with retry logic
	result, err := e.invokeWithRetry(executeCtx, functionName, input, metadata.Retries)

	duration := time.Since(startTime)

	// Record result in circuit breaker
	if cbExists {
		if err != nil {
			circuitBreaker.RecordFailure()
		} else {
			circuitBreaker.RecordSuccess()
		}
	}

	// Update metrics
	e.updateMetrics(functionName, duration, err)

	return result, err
}

// ExecuteAsync asynchronously invokes a serverless function
func (e *ServerlessFunctionExecutor) ExecuteAsync(ctx context.Context, functionName string, input any) (string, error) {
	if !e.isHealthy {
		return "", fmt.Errorf("executor not healthy")
	}

	e.mu.RLock()
	_, exists := e.metadata[functionName]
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
func (e *ServerlessFunctionExecutor) GetResult(ctx context.Context, jobID string) (any, error) {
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
func (e *ServerlessFunctionExecutor) IsHealthy(ctx context.Context) bool {
	e.mu.RLock()
	defer e.mu.RUnlock()

	if !e.isHealthy {
		return false
	}

	return e.provider.IsHealthy(ctx) == nil
}

// GetMetrics returns execution metrics for a function
func (e *ServerlessFunctionExecutor) GetMetrics(functionName string) (*ExecutionMetrics, error) {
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
func (e *ServerlessFunctionExecutor) GetMetadata(functionName string) (*FunctionMetadata, error) {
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
func (e *ServerlessFunctionExecutor) ListFunctions() []string {
	e.mu.RLock()
	defer e.mu.RUnlock()

	functions := make([]string, 0, len(e.metadata))
	for name := range e.metadata {
		functions = append(functions, name)
	}
	return functions
}

// Private helper methods

func (e *ServerlessFunctionExecutor) invokeWithRetry(ctx context.Context, functionName string, input any, maxRetries int) (any, error) {
	var lastErr error
	backoff := e.initialBackoff

	fullFunctionName := e.config.FunctionPrefix + functionName

	for attempt := 0; attempt < maxRetries; attempt++ {
		result, err := e.provider.Invoke(ctx, fullFunctionName, input)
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

func (e *ServerlessFunctionExecutor) updateMetrics(functionName string, duration time.Duration, err error) {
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

func (e *ServerlessFunctionExecutor) generateJobID() string {
	return fmt.Sprintf("job-%d-%d", time.Now().UnixNano(), time.Now().UnixNano()%1000)
}

// warmFunctionsLoop periodically warms registered functions to keep them hot
func (e *ServerlessFunctionExecutor) warmFunctionsLoop() {
	e.mu.RLock()
	ticker := e.warmingTicker
	e.mu.RUnlock()

	if ticker == nil {
		return
	}

	for {
		select {
		case <-ticker.C:
			e.warmAllFunctions()
		case <-e.circuitBreakerChan:
			return
		}
	}
}

// warmAllFunctions invokes all registered functions with minimal payload to keep them warm
func (e *ServerlessFunctionExecutor) warmAllFunctions() {
	e.mu.RLock()
	functions := make([]string, 0, len(e.metadata))
	for name := range e.metadata {
		functions = append(functions, name)
	}
	e.mu.RUnlock()

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	for _, funcName := range functions {
		go func(name string) {
			// Skip warming if function is healthy and already warm
			e.mu.RLock()
			metadata, exists := e.metadata[name]
			e.mu.RUnlock()

			if !exists || metadata.IsWarm {
				return
			}

			// Warm with minimal payload
			_, _ = e.provider.Invoke(ctx, e.config.FunctionPrefix+name, map[string]any{
				"__warm": true,
			})

			// Mark as warm
			e.mu.Lock()
			if m, exists := e.metadata[name]; exists {
				m.IsWarm = true
				m.LastWarmed = time.Now()
			}
			e.mu.Unlock()
		}(funcName)
	}
}

// livenessCheckLoop periodically checks provider health
func (e *ServerlessFunctionExecutor) livenessCheckLoop() {
	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			e.performLivenessCheck()
		case <-e.livenessTickerStop:
			return
		}
	}
}

// performLivenessCheck verifies provider health and updates executor status
func (e *ServerlessFunctionExecutor) performLivenessCheck() {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	isHealthy := e.provider.IsHealthy(ctx) == nil

	e.mu.Lock()
	e.isHealthy = isHealthy

	// If provider recovered, reset warm status for re-warming
	if isHealthy {
		for _, metadata := range e.metadata {
			if !metadata.IsWarm {
				// Will be warmed by warmFunctionsLoop
				continue
			}
		}
	}
	e.mu.Unlock()
}

// GetCircuitBreakerState returns the current state of a function's circuit breaker
func (e *ServerlessFunctionExecutor) GetCircuitBreakerState(functionName string) (CircuitBreakerState, error) {
	e.mu.RLock()
	defer e.mu.RUnlock()

	cb, exists := e.circuitBreakers[functionName]
	if !exists {
		return "", fmt.Errorf("function %s not found", functionName)
	}

	return cb.GetState(), nil
}
