package entity

// TransformResult represents the result of a transformation operation.
// It holds the transformed data, any error that occurred, and metrics about
// the transformation process.
//
// Use NewSuccessResult() for successful transformations or NewErrorResult()
// for failures. Check IsSuccess() to determine the outcome.
type TransformResult struct {
	// Data holds the transformation output on success, nil on failure
	Data any

	// Error holds any error that occurred during transformation, nil on success
	Error error

	// Metrics holds performance and operation metrics, nil on error results
	Metrics *TransformMetrics

	// isSuccess tracks whether this is a success result (internal flag)
	isSuccess bool
}

// TransformMetrics holds performance and operation metrics for a transformation.
type TransformMetrics struct {
	// DurationMs is the total transformation duration in milliseconds
	DurationMs float64

	// TransformCount is the number of transformations applied
	TransformCount int

	// CacheHit indicates whether the result was retrieved from cache
	CacheHit bool

	// EnrichmentCount is the number of enrichment operations performed
	EnrichmentCount int
}

// IsSuccess returns true if the transformation succeeded.
// This uses an internal flag set by NewSuccessResult() to distinguish
// success from failure, even when Error is nil.
func (r *TransformResult) IsSuccess() bool {
	return r.isSuccess
}

// NewSuccessResult creates a successful transformation result with data and metrics.
// Use this when a transformation completes successfully.
//
// Example:
//
//	result := NewSuccessResult(transformedData, &TransformMetrics{
//	    DurationMs: 15.5,
//	    TransformCount: 2,
//	})
func NewSuccessResult(data any, metrics *TransformMetrics) *TransformResult {
	return &TransformResult{
		Data:      data,
		Metrics:   metrics,
		isSuccess: true,
	}
}

// NewErrorResult creates a failed transformation result with an error.
// Use this when a transformation encounters an error.
// Note: Even if err is nil, this result is still treated as a failure.
//
// Example:
//
//	result := NewErrorResult(fmt.Errorf("invalid data format"))
func NewErrorResult(err error) *TransformResult {
	return &TransformResult{
		Error:     err,
		isSuccess: false,
	}
}
