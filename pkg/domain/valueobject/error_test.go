package valueobject

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestValidationError_Error_ReturnsFormattedMessage(t *testing.T) {
	err := NewValidationError("invalid input")
	assert.Equal(t, "validation error: invalid input", err.Error())
}

func TestValidationError_Error_WithEmptyMessage(t *testing.T) {
	err := NewValidationError("")
	assert.Equal(t, "validation error: ", err.Error())
}

func TestValidationError_IsValidationError_ReturnsTrueWhenCasted(t *testing.T) {
	err := NewValidationError("test error")
	var validationErr *ValidationError
	assert.True(t, errors.As(err, &validationErr))
}

func TestValidationError_IsValidationError_ReturnsFalseForOtherErrors(t *testing.T) {
	err := errors.New("generic error")
	var validationErr *ValidationError
	assert.False(t, errors.As(err, &validationErr))
}

func TestTransformError_Error_ReturnsFormattedMessage(t *testing.T) {
	err := NewTransformError("transform failed")
	assert.Equal(t, "transform error: transform failed", err.Error())
}

func TestTransformError_Unwrap_ReturnsNilWhenNoWrappedError(t *testing.T) {
	err := NewTransformError("test")
	assert.Nil(t, err.Unwrap())
}

func TestTransformError_Wrap_PreservesOriginalError(t *testing.T) {
	originalErr := errors.New("original error")
	err := WrapTransformError(originalErr, "wrapper message")

	assert.NotNil(t, err.Unwrap())
	assert.ErrorIs(t, err, originalErr)
}

func TestTransformError_Wrap_IncludesWrapperInMessage(t *testing.T) {
	originalErr := errors.New("original error")
	err := WrapTransformError(originalErr, "wrapper message")

	assert.Contains(t, err.Error(), "wrapper message")
	assert.Contains(t, err.Error(), "original error")
}

func TestTransformError_IsTransformError_ReturnsTrueWhenCasted(t *testing.T) {
	err := NewTransformError("test")
	var transformErr *TransformError
	assert.True(t, errors.As(err, &transformErr))
}

func TestEnrichmentError_Error_ReturnsFormattedMessage(t *testing.T) {
	err := NewEnrichmentError("database", "connection failed")
	assert.Equal(t, "enrichment error from database: connection failed", err.Error())
}

func TestEnrichmentError_Unwrap_ReturnsWrappedError(t *testing.T) {
	originalErr := errors.New("db error")
	err := &EnrichmentError{
		Source:  "database",
		Message: "failed",
		Wrapped: originalErr,
	}

	assert.ErrorIs(t, err, originalErr)
}

func TestEnrichmentError_IsEnrichmentError_ReturnsTrueWhenCasted(t *testing.T) {
	err := NewEnrichmentError("redis", "timeout")
	var enrichErr *EnrichmentError
	assert.True(t, errors.As(err, &enrichErr))
}

func TestErrorChaining_MultipleWraps(t *testing.T) {
	// Create error chain
	root := errors.New("root error")
	level1 := WrapTransformError(root, "level 1")
	level2 := WrapTransformError(level1, "level 2")

	// Verify chain
	assert.ErrorIs(t, level2, root)
	assert.ErrorIs(t, level2, level1)
}

func TestValidationError_MessageField_IsAccessible(t *testing.T) {
	message := "test validation message"
	err := NewValidationError(message)

	assert.Equal(t, message, err.Message)
}

func TestTransformError_MessageAndWrappedFields_AreAccessible(t *testing.T) {
	wrapped := errors.New("wrapped")
	err := WrapTransformError(wrapped, "wrapper")

	assert.Equal(t, "wrapper", err.Message)
	assert.Equal(t, wrapped, err.Wrapped)
}

func TestEnrichmentError_AllFields_AreAccessible(t *testing.T) {
	wrapped := errors.New("wrapped")
	err := NewEnrichmentError("source", "message")
	err.Wrapped = wrapped

	assert.Equal(t, "source", err.Source)
	assert.Equal(t, "message", err.Message)
	assert.Equal(t, wrapped, err.Wrapped)
}
