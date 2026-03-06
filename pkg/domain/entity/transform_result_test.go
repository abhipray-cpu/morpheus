package entity

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
)

// ============================================================================
// NewSuccessResult Tests
// ============================================================================

func TestTransformResult_NewSuccessResult_CreatesSuccess(t *testing.T) {
	data := map[string]string{"key": "value"}
	metrics := &TransformMetrics{DurationMs: 10.5}

	result := NewSuccessResult(data, metrics)

	assert.True(t, result.IsSuccess())
	assert.Equal(t, data, result.Data)
	assert.Equal(t, metrics, result.Metrics)
	assert.Nil(t, result.Error)
}

func TestTransformResult_NewSuccessResult_WithNilData(t *testing.T) {
	metrics := &TransformMetrics{DurationMs: 5.0}

	result := NewSuccessResult(nil, metrics)

	assert.True(t, result.IsSuccess())
	assert.Nil(t, result.Data)
	assert.Equal(t, metrics, result.Metrics)
}

func TestTransformResult_NewSuccessResult_WithComplexData(t *testing.T) {
	data := []map[string]any{
		{"id": 1, "name": "test"},
		{"id": 2, "name": "data"},
	}
	metrics := &TransformMetrics{DurationMs: 25.5, TransformCount: 2}

	result := NewSuccessResult(data, metrics)

	assert.True(t, result.IsSuccess())
	assert.Equal(t, data, result.Data)
	assert.Equal(t, 2, result.Metrics.TransformCount)
}

// ============================================================================
// NewErrorResult Tests
// ============================================================================

func TestTransformResult_NewErrorResult_CreatesError(t *testing.T) {
	err := errors.New("test error")

	result := NewErrorResult(err)

	assert.False(t, result.IsSuccess())
	assert.Equal(t, err, result.Error)
	assert.Nil(t, result.Data)
	assert.Nil(t, result.Metrics)
}

func TestTransformResult_NewErrorResult_WithNilError(t *testing.T) {
	result := NewErrorResult(nil)

	assert.False(t, result.IsSuccess())
	assert.Nil(t, result.Error)
}

// ============================================================================
// IsSuccess Tests
// ============================================================================

func TestTransformResult_IsSuccess_ReturnsTrueForSuccess(t *testing.T) {
	result := NewSuccessResult("data", &TransformMetrics{})

	assert.True(t, result.IsSuccess())
}

func TestTransformResult_IsSuccess_ReturnsFalseForError(t *testing.T) {
	result := NewErrorResult(errors.New("failed"))

	assert.False(t, result.IsSuccess())
}

func TestTransformResult_IsSuccess_ReturnsFalseForNilError(t *testing.T) {
	result := NewErrorResult(nil)

	assert.False(t, result.IsSuccess())
}

// ============================================================================
// TransformMetrics Tests
// ============================================================================

func TestTransformResult_Metrics_StoresAllFields(t *testing.T) {
	metrics := &TransformMetrics{
		DurationMs:      123.45,
		TransformCount:  5,
		CacheHit:        true,
		EnrichmentCount: 2,
	}
	result := NewSuccessResult("data", metrics)

	assert.Equal(t, 123.45, result.Metrics.DurationMs)
	assert.Equal(t, 5, result.Metrics.TransformCount)
	assert.True(t, result.Metrics.CacheHit)
	assert.Equal(t, 2, result.Metrics.EnrichmentCount)
}

func TestTransformResult_Metrics_DefaultValues(t *testing.T) {
	metrics := &TransformMetrics{}

	assert.Equal(t, 0.0, metrics.DurationMs)
	assert.Equal(t, 0, metrics.TransformCount)
	assert.False(t, metrics.CacheHit)
	assert.Equal(t, 0, metrics.EnrichmentCount)
}

// ============================================================================
// Data Access Tests
// ============================================================================

func TestTransformResult_Data_AccessibleAfterCreation(t *testing.T) {
	originalData := "test data"
	result := NewSuccessResult(originalData, &TransformMetrics{})

	assert.Equal(t, originalData, result.Data.(string))
}

func TestTransformResult_Error_AccessibleAfterCreation(t *testing.T) {
	originalError := errors.New("specific error")
	result := NewErrorResult(originalError)

	assert.Equal(t, originalError, result.Error)
}

// ============================================================================
// Edge Case Tests
// ============================================================================

func TestTransformResult_NewSuccessResult_WithEmptyMetrics(t *testing.T) {
	result := NewSuccessResult("data", nil)

	assert.True(t, result.IsSuccess())
	assert.Nil(t, result.Metrics)
}

func TestTransformResult_DirectFieldAssignment(t *testing.T) {
	result := &TransformResult{
		Data:      "custom data",
		Error:     nil,
		Metrics:   &TransformMetrics{DurationMs: 50.0},
		isSuccess: true,
	}

	assert.True(t, result.IsSuccess())
	assert.Equal(t, "custom data", result.Data)
	assert.Equal(t, 50.0, result.Metrics.DurationMs)
}

func TestTransformResult_MultipleErrors_TracksLast(t *testing.T) {
	err1 := errors.New("first error")
	err2 := errors.New("second error")

	result1 := NewErrorResult(err1)
	result2 := NewErrorResult(err2)

	assert.Equal(t, err1, result1.Error)
	assert.Equal(t, err2, result2.Error)
	assert.NotEqual(t, result1.Error, result2.Error)
}
