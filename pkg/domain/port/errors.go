package port

import "errors"

var (
	ErrInvalidPriority     = errors.New("invalid priority")
	ErrQueueEmpty          = errors.New("queue is empty")
	ErrShutdownTimeout     = errors.New("shutdown timeout exceeded")
	ErrQueueFull           = errors.New("queue is full")
	ErrMemoryLimitExceeded = errors.New("memory limit exceeded")
	ErrCircuitOpen         = errors.New("circuit breaker is open")
)
