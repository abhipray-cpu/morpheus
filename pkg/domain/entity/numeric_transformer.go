package entity

import (
	"math"

	"github.com/abhipray-cpu/morpheus/pkg/domain/valueobject"
)

// ============================================================================
// Helper function to convert int/float64 to float64
// ============================================================================

func toFloat64(input any) (float64, error) {
	switch v := input.(type) {
	case float64:
		return v, nil
	case int:
		return float64(v), nil
	case int32:
		return float64(v), nil
	case int64:
		return float64(v), nil
	default:
		return 0, valueobject.NewValidationError("input must be numeric (int or float64)")
	}
}

func isNumeric(input any) bool {
	switch input.(type) {
	case float64, int, int32, int64:
		return true
	default:
		return false
	}
}

// ============================================================================
// Add Transformer
// ============================================================================

// AddTransformer adds a value to the input
type AddTransformer struct {
	value float64
}

// NewAddTransformer creates a new add transformer
func NewAddTransformer(value any) *AddTransformer {
	floatValue, _ := toFloat64(value)
	return &AddTransformer{
		value: floatValue,
	}
}

// Name returns the transformer name
func (t *AddTransformer) Name() string {
	return "add"
}

// Version returns the transformer version
func (t *AddTransformer) Version() string {
	return "1.0.0"
}

// Description returns transformer description
func (t *AddTransformer) Description() string {
	return "Adds a constant value to the input number"
}

// Category returns the transformer category
func (t *AddTransformer) Category() string {
	return "numeric"
}

// Transform applies the addition
func (t *AddTransformer) Transform(ctx *TransformContext, input any) (any, error) {
	if err := t.Validate(input); err != nil {
		return nil, err
	}

	num, _ := toFloat64(input)
	return num + t.value, nil
}

// Validate checks if input is valid
func (t *AddTransformer) Validate(input any) error {
	if input == nil {
		return valueobject.NewValidationError("input cannot be nil")
	}

	if !isNumeric(input) {
		return valueobject.NewValidationError("input must be numeric")
	}

	return nil
}

// ============================================================================
// Subtract Transformer
// ============================================================================

// SubtractTransformer subtracts a value from the input
type SubtractTransformer struct {
	value float64
}

// NewSubtractTransformer creates a new subtract transformer
func NewSubtractTransformer(value any) *SubtractTransformer {
	floatValue, _ := toFloat64(value)
	return &SubtractTransformer{
		value: floatValue,
	}
}

// Name returns the transformer name
func (t *SubtractTransformer) Name() string {
	return "subtract"
}

// Version returns the transformer version
func (t *SubtractTransformer) Version() string {
	return "1.0.0"
}

// Description returns transformer description
func (t *SubtractTransformer) Description() string {
	return "Subtracts a constant value from the input number"
}

// Category returns the transformer category
func (t *SubtractTransformer) Category() string {
	return "numeric"
}

// Transform applies the subtraction
func (t *SubtractTransformer) Transform(ctx *TransformContext, input any) (any, error) {
	if err := t.Validate(input); err != nil {
		return nil, err
	}

	num, _ := toFloat64(input)
	return num - t.value, nil
}

// Validate checks if input is valid
func (t *SubtractTransformer) Validate(input any) error {
	if input == nil {
		return valueobject.NewValidationError("input cannot be nil")
	}

	if !isNumeric(input) {
		return valueobject.NewValidationError("input must be numeric")
	}

	return nil
}

// ============================================================================
// Multiply Transformer
// ============================================================================

// MultiplyTransformer multiplies input by a value
type MultiplyTransformer struct {
	value float64
}

// NewMultiplyTransformer creates a new multiply transformer
func NewMultiplyTransformer(value any) *MultiplyTransformer {
	floatValue, _ := toFloat64(value)
	return &MultiplyTransformer{
		value: floatValue,
	}
}

// Name returns the transformer name
func (t *MultiplyTransformer) Name() string {
	return "multiply"
}

// Version returns the transformer version
func (t *MultiplyTransformer) Version() string {
	return "1.0.0"
}

// Description returns transformer description
func (t *MultiplyTransformer) Description() string {
	return "Multiplies the input number by a constant value"
}

// Category returns the transformer category
func (t *MultiplyTransformer) Category() string {
	return "numeric"
}

// Transform applies the multiplication
func (t *MultiplyTransformer) Transform(ctx *TransformContext, input any) (any, error) {
	if err := t.Validate(input); err != nil {
		return nil, err
	}

	num, _ := toFloat64(input)
	return num * t.value, nil
}

// Validate checks if input is valid
func (t *MultiplyTransformer) Validate(input any) error {
	if input == nil {
		return valueobject.NewValidationError("input cannot be nil")
	}

	if !isNumeric(input) {
		return valueobject.NewValidationError("input must be numeric")
	}

	return nil
}

// ============================================================================
// Divide Transformer
// ============================================================================

// DivideTransformer divides input by a value
type DivideTransformer struct {
	value float64
}

// NewDivideTransformer creates a new divide transformer
func NewDivideTransformer(value any) *DivideTransformer {
	floatValue, _ := toFloat64(value)
	return &DivideTransformer{
		value: floatValue,
	}
}

// Name returns the transformer name
func (t *DivideTransformer) Name() string {
	return "divide"
}

// Version returns the transformer version
func (t *DivideTransformer) Version() string {
	return "1.0.0"
}

// Description returns transformer description
func (t *DivideTransformer) Description() string {
	return "Divides the input number by a constant value"
}

// Category returns the transformer category
func (t *DivideTransformer) Category() string {
	return "numeric"
}

// Transform applies the division
func (t *DivideTransformer) Transform(ctx *TransformContext, input any) (any, error) {
	if err := t.Validate(input); err != nil {
		return nil, err
	}

	// Check for division by zero
	if t.value == 0 {
		return nil, valueobject.NewValidationError("cannot divide by zero")
	}

	num, _ := toFloat64(input)
	return num / t.value, nil
}

// Validate checks if input is valid
func (t *DivideTransformer) Validate(input any) error {
	if input == nil {
		return valueobject.NewValidationError("input cannot be nil")
	}

	if !isNumeric(input) {
		return valueobject.NewValidationError("input must be numeric")
	}

	return nil
}

// ============================================================================
// Round Transformer
// ============================================================================

// RoundTransformer rounds to specified decimal places
type RoundTransformer struct {
	decimals int
}

// NewRoundTransformer creates a new round transformer
func NewRoundTransformer(decimals int) *RoundTransformer {
	if decimals < 0 {
		decimals = 0
	}
	return &RoundTransformer{
		decimals: decimals,
	}
}

// Name returns the transformer name
func (t *RoundTransformer) Name() string {
	return "round"
}

// Version returns the transformer version
func (t *RoundTransformer) Version() string {
	return "1.0.0"
}

// Description returns transformer description
func (t *RoundTransformer) Description() string {
	return "Rounds input number to specified decimal places"
}

// Category returns the transformer category
func (t *RoundTransformer) Category() string {
	return "numeric"
}

// Transform applies the rounding
func (t *RoundTransformer) Transform(ctx *TransformContext, input any) (any, error) {
	if err := t.Validate(input); err != nil {
		return nil, err
	}

	num, _ := toFloat64(input)

	// Calculate multiplier for rounding
	multiplier := math.Pow(10, float64(t.decimals))
	return math.Round(num*multiplier) / multiplier, nil
}

// Validate checks if input is valid
func (t *RoundTransformer) Validate(input any) error {
	if input == nil {
		return valueobject.NewValidationError("input cannot be nil")
	}

	if !isNumeric(input) {
		return valueobject.NewValidationError("input must be numeric")
	}

	return nil
}
