package port

import (
	"context"
)

// FunctionExecutorPort defines the interface for executing custom functions
// Supports both local and serverless execution
type FunctionExecutorPort interface {
	// Execute runs a custom function with given input
	Execute(ctx context.Context, functionName string, input any) (any, error)

	// ExecuteAsync runs a function asynchronously and returns a job ID
	ExecuteAsync(ctx context.Context, functionName string, input any) (string, error)

	// GetResult retrieves the result of an async execution
	GetResult(ctx context.Context, jobID string) (any, error)

	// IsHealthy checks if the executor service is available
	IsHealthy(ctx context.Context) bool

	// RegisterFunction registers a local function
	RegisterFunction(name string, fn FunctionHandler) error

	// DeregisterFunction removes a registered function
	DeregisterFunction(name string) error
}

// FunctionHandler is the signature for custom functions
type FunctionHandler func(ctx context.Context, input any) (any, error)

// FunctionMetadata contains information about a function
type FunctionMetadata struct {
	Name        string
	Description string
	InputType   string
	OutputType  string
	Timeout     int // seconds
	Retries     int
	Local       bool // true for local, false for serverless
}

// FunctionResult wraps execution result
type FunctionResult struct {
	Success  bool
	Output   any
	Error    string
	Duration int64 // milliseconds
	Executed int64 // unix timestamp
	Retried  int
}
