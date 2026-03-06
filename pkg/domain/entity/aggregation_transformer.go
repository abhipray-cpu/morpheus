package entity

import (
	"fmt"
	"math"
	"sort"

	"github.com/abhipray-cpu/morpheus/pkg/domain/valueobject"
)

// ============================================================================
// Aggregation Transformer
// ============================================================================

// AggregateOp defines the aggregation operation to perform.
type AggregateOp string

const (
	AggSum    AggregateOp = "sum"
	AggAvg    AggregateOp = "avg"
	AggMin    AggregateOp = "min"
	AggMax    AggregateOp = "max"
	AggCount  AggregateOp = "count"
	AggMedian AggregateOp = "median"
)

// AggregationTransformer performs a numeric aggregation on a slice of values.
// Input must be []any where each element is numeric (int, float64, etc).
type AggregationTransformer struct {
	op AggregateOp
}

// NewAggregationTransformer creates an aggregation transformer for the given operation.
func NewAggregationTransformer(op AggregateOp) *AggregationTransformer {
	return &AggregationTransformer{op: op}
}

func (t *AggregationTransformer) Name() string        { return fmt.Sprintf("aggregate_%s", t.op) }
func (t *AggregationTransformer) Version() string     { return "1.0.0" }
func (t *AggregationTransformer) Description() string { return fmt.Sprintf("Computes %s over a numeric slice", t.op) }
func (t *AggregationTransformer) Category() string    { return "aggregation" }

func (t *AggregationTransformer) Validate(input any) error {
	if input == nil {
		return valueobject.NewValidationError("input cannot be nil")
	}

	switch v := input.(type) {
	case []any:
		if len(v) == 0 && t.op != AggCount {
			return valueobject.NewValidationError("input slice cannot be empty for " + string(t.op))
		}
		return nil
	case []float64, []int:
		return nil
	default:
		return valueobject.NewValidationError("input must be a numeric slice ([]any, []float64, or []int)")
	}
}

func (t *AggregationTransformer) Transform(ctx *TransformContext, input any) (any, error) {
	nums, err := t.toFloats(input)
	if err != nil {
		return nil, err
	}

	switch t.op {
	case AggCount:
		return float64(len(nums)), nil

	case AggSum:
		if len(nums) == 0 {
			return nil, valueobject.NewValidationError("cannot sum empty slice")
		}
		sum := 0.0
		for _, n := range nums {
			sum += n
		}
		return sum, nil

	case AggAvg:
		if len(nums) == 0 {
			return nil, valueobject.NewValidationError("cannot average empty slice")
		}
		sum := 0.0
		for _, n := range nums {
			sum += n
		}
		return sum / float64(len(nums)), nil

	case AggMin:
		if len(nums) == 0 {
			return nil, valueobject.NewValidationError("cannot find min of empty slice")
		}
		min := math.MaxFloat64
		for _, n := range nums {
			if n < min {
				min = n
			}
		}
		return min, nil

	case AggMax:
		if len(nums) == 0 {
			return nil, valueobject.NewValidationError("cannot find max of empty slice")
		}
		max := -math.MaxFloat64
		for _, n := range nums {
			if n > max {
				max = n
			}
		}
		return max, nil

	case AggMedian:
		if len(nums) == 0 {
			return nil, valueobject.NewValidationError("cannot find median of empty slice")
		}
		sorted := make([]float64, len(nums))
		copy(sorted, nums)
		sort.Float64s(sorted)
		mid := len(sorted) / 2
		if len(sorted)%2 == 0 {
			return (sorted[mid-1] + sorted[mid]) / 2, nil
		}
		return sorted[mid], nil

	default:
		return nil, fmt.Errorf("unknown aggregation operation: %s", t.op)
	}
}

func (t *AggregationTransformer) toFloats(input any) ([]float64, error) {
	switch v := input.(type) {
	case []any:
		nums := make([]float64, 0, len(v))
		for i, item := range v {
			f, err := toFloat64(item)
			if err != nil {
				return nil, fmt.Errorf("element %d: %w", i, err)
			}
			nums = append(nums, f)
		}
		return nums, nil
	case []float64:
		return v, nil
	case []int:
		nums := make([]float64, len(v))
		for i, n := range v {
			nums[i] = float64(n)
		}
		return nums, nil
	default:
		return nil, valueobject.NewValidationError("input must be a numeric slice")
	}
}
