package valueobject

import "fmt"

// ValidationError represents validation failures in transformation
type ValidationError struct {
	Message string
}

// Error implements the error interface
func (e *ValidationError) Error() string {
	return fmt.Sprintf("validation error: %s", e.Message)
}

// NewValidationError creates a new validation error
func NewValidationError(message string) *ValidationError {
	return &ValidationError{Message: message}
}

// TransformError represents transformation execution failures
type TransformError struct {
	Message string
	Wrapped error
}

// Error implements the error interface
func (e *TransformError) Error() string {
	if e.Wrapped != nil {
		return fmt.Sprintf("transform error: %s: %v", e.Message, e.Wrapped)
	}
	return fmt.Sprintf("transform error: %s", e.Message)
}

// Unwrap returns the wrapped error for error chain inspection
func (e *TransformError) Unwrap() error {
	return e.Wrapped
}

// NewTransformError creates a new transform error
func NewTransformError(message string) *TransformError {
	return &TransformError{Message: message}
}

// WrapTransformError wraps an existing error with additional context
func WrapTransformError(err error, message string) *TransformError {
	return &TransformError{
		Message: message,
		Wrapped: err,
	}
}

// EnrichmentError represents enrichment operation failures
type EnrichmentError struct {
	Source  string
	Message string
	Wrapped error
}

// Error implements the error interface
func (e *EnrichmentError) Error() string {
	return fmt.Sprintf("enrichment error from %s: %s", e.Source, e.Message)
}

// Unwrap returns the wrapped error for error chain inspection
func (e *EnrichmentError) Unwrap() error {
	return e.Wrapped
}

// NewEnrichmentError creates a new enrichment error
func NewEnrichmentError(source, message string) *EnrichmentError {
	return &EnrichmentError{
		Source:  source,
		Message: message,
	}
}
