// pkg/adapter/error/policy.go
package error

import (
	"context"
	"errors"
	"io"
	"net"
	"net/http"
	"syscall"
)

// RetryPolicy determines which errors are retriable
type RetryPolicy struct {
	// retriableErrors is a set of errors that should be retried
	retriableErrors map[error]bool
	// customCheck is a custom function to determine if an error is retriable
	customCheck func(error) bool
}

// NewRetryPolicy creates a new retry policy with default retriable errors
func NewRetryPolicy() *RetryPolicy {
	policy := &RetryPolicy{
		retriableErrors: make(map[error]bool),
	}

	// Default retriable errors
	policy.AddRetriableError(context.DeadlineExceeded)
	policy.AddRetriableError(io.EOF)
	policy.AddRetriableError(io.ErrUnexpectedEOF)
	policy.AddRetriableError(syscall.ECONNREFUSED)
	policy.AddRetriableError(syscall.ECONNRESET)
	policy.AddRetriableError(syscall.ETIMEDOUT)

	return policy
}

// IsRetriable checks if an error should be retried
func (p *RetryPolicy) IsRetriable(err error) bool {
	if err == nil {
		return false
	}

	// Check if explicitly marked as non-retriable
	if IsNonRetryable(err) {
		return false
	}

	// Check if explicitly marked as retriable
	if IsRetryable(err) {
		return true
	}

	// Check custom policy function
	if p.customCheck != nil && p.customCheck(err) {
		return true
	}

	// Check if error matches known retriable errors
	for retriableErr := range p.retriableErrors {
		if errors.Is(err, retriableErr) {
			return true
		}
	}

	// Check for common retriable error types
	return p.isNetworkError(err) || p.isTemporaryError(err) || p.isHTTPRetriable(err)
}

// isNetworkError checks if error is a network-related error
func (p *RetryPolicy) isNetworkError(err error) bool {
	var netErr net.Error
	if errors.As(err, &netErr) {
		// Timeout or temporary network errors are retriable
		// Note: Temporary() is deprecated but no direct replacement; we check for timeouts
		return netErr.Timeout()
	}
	return false
}

// isTemporaryError checks if error implements the Temporary interface
func (p *RetryPolicy) isTemporaryError(err error) bool {
	type temporary interface {
		Temporary() bool
	}

	var tempErr temporary
	if errors.As(err, &tempErr) {
		return tempErr.Temporary()
	}
	return false
}

// isHTTPRetriable checks if HTTP status code is retriable
func (p *RetryPolicy) isHTTPRetriable(err error) bool {
	// Check for HTTP errors with retriable status codes
	type httpError interface {
		StatusCode() int
	}

	var httpErr httpError
	if errors.As(err, &httpErr) {
		code := httpErr.StatusCode()
		// Retriable HTTP status codes:
		// 408 Request Timeout
		// 429 Too Many Requests
		// 500 Internal Server Error
		// 502 Bad Gateway
		// 503 Service Unavailable
		// 504 Gateway Timeout
		return code == http.StatusRequestTimeout ||
			code == http.StatusTooManyRequests ||
			code == http.StatusInternalServerError ||
			code == http.StatusBadGateway ||
			code == http.StatusServiceUnavailable ||
			code == http.StatusGatewayTimeout
	}

	return false
}

// AddRetriableError adds an error to the retriable error list
func (p *RetryPolicy) AddRetriableError(err error) {
	p.retriableErrors[err] = true
}

// RemoveRetriableError removes an error from the retriable error list
func (p *RetryPolicy) RemoveRetriableError(err error) {
	delete(p.retriableErrors, err)
}

// SetCustomCheck sets a custom function to determine if an error is retriable
func (p *RetryPolicy) SetCustomCheck(fn func(error) bool) {
	p.customCheck = fn
}

// ClearCustomCheck clears the custom check function
func (p *RetryPolicy) ClearCustomCheck() {
	p.customCheck = nil
}

// HTTPStatusCodeError is an error that includes an HTTP status code
type HTTPStatusCodeError struct {
	Code    int
	Message string
}

func (e *HTTPStatusCodeError) Error() string {
	if e.Message != "" {
		return e.Message
	}
	return http.StatusText(e.Code)
}

func (e *HTTPStatusCodeError) StatusCode() int {
	return e.Code
}

// NewHTTPError creates a new HTTP status code error
func NewHTTPError(code int, message string) error {
	return &HTTPStatusCodeError{
		Code:    code,
		Message: message,
	}
}
