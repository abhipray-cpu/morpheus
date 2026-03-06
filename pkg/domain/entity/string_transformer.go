package entity

import (
	"strings"

	"github.com/abhipray-cpu/morpheus/pkg/domain/valueobject"
)

// ============================================================================
// UpperCase Transformer
// ============================================================================

// UpperCaseTransformer converts strings to uppercase
type UpperCaseTransformer struct{}

// NewUpperCaseTransformer creates a new uppercase transformer
func NewUpperCaseTransformer() *UpperCaseTransformer {
	return &UpperCaseTransformer{}
}

// Name returns the transformer name
func (t *UpperCaseTransformer) Name() string {
	return "uppercase"
}

// Version returns the transformer version
func (t *UpperCaseTransformer) Version() string {
	return "1.0.0"
}

// Description returns transformer description
func (t *UpperCaseTransformer) Description() string {
	return "Converts input string to uppercase"
}

// Category returns the transformer category
func (t *UpperCaseTransformer) Category() string {
	return "string"
}

// Transform applies the uppercase transformation
func (t *UpperCaseTransformer) Transform(ctx *TransformContext, input any) (any, error) {
	// Validate first
	if err := t.Validate(input); err != nil {
		return nil, err
	}

	str := input.(string)
	return strings.ToUpper(str), nil
}

// Validate checks if input is valid for this transformer
func (t *UpperCaseTransformer) Validate(input any) error {
	if input == nil {
		return valueobject.NewValidationError("input cannot be nil")
	}

	_, ok := input.(string)
	if !ok {
		return valueobject.NewValidationError("input must be a string")
	}

	return nil
}

// ============================================================================
// LowerCase Transformer
// ============================================================================

// LowerCaseTransformer converts strings to lowercase
type LowerCaseTransformer struct{}

// NewLowerCaseTransformer creates a new lowercase transformer
func NewLowerCaseTransformer() *LowerCaseTransformer {
	return &LowerCaseTransformer{}
}

// Name returns the transformer name
func (t *LowerCaseTransformer) Name() string {
	return "lowercase"
}

// Version returns the transformer version
func (t *LowerCaseTransformer) Version() string {
	return "1.0.0"
}

// Description returns transformer description
func (t *LowerCaseTransformer) Description() string {
	return "Converts input string to lowercase"
}

// Category returns the transformer category
func (t *LowerCaseTransformer) Category() string {
	return "string"
}

// Transform applies the lowercase transformation
func (t *LowerCaseTransformer) Transform(ctx *TransformContext, input any) (any, error) {
	// Validate first
	if err := t.Validate(input); err != nil {
		return nil, err
	}

	str := input.(string)
	return strings.ToLower(str), nil
}

// Validate checks if input is valid for this transformer
func (t *LowerCaseTransformer) Validate(input any) error {
	if input == nil {
		return valueobject.NewValidationError("input cannot be nil")
	}

	_, ok := input.(string)
	if !ok {
		return valueobject.NewValidationError("input must be a string")
	}

	return nil
}

// ============================================================================
// Trim Transformer
// ============================================================================

// TrimTransformer removes leading and trailing whitespace
type TrimTransformer struct{}

// NewTrimTransformer creates a new trim transformer
func NewTrimTransformer() *TrimTransformer {
	return &TrimTransformer{}
}

// Name returns the transformer name
func (t *TrimTransformer) Name() string {
	return "trim"
}

// Version returns the transformer version
func (t *TrimTransformer) Version() string {
	return "1.0.0"
}

// Description returns transformer description
func (t *TrimTransformer) Description() string {
	return "Removes leading and trailing whitespace from input string"
}

// Category returns the transformer category
func (t *TrimTransformer) Category() string {
	return "string"
}

// Transform applies the trim transformation
func (t *TrimTransformer) Transform(ctx *TransformContext, input any) (any, error) {
	// Validate first
	if err := t.Validate(input); err != nil {
		return nil, err
	}

	str := input.(string)
	return strings.TrimSpace(str), nil
}

// Validate checks if input is valid for this transformer
func (t *TrimTransformer) Validate(input any) error {
	if input == nil {
		return valueobject.NewValidationError("input cannot be nil")
	}

	_, ok := input.(string)
	if !ok {
		return valueobject.NewValidationError("input must be a string")
	}

	return nil
}

// ============================================================================
// Replace Transformer
// ============================================================================

// ReplaceTransformer replaces occurrences of old substring with new substring
type ReplaceTransformer struct {
	old string
	new string
}

// NewReplaceTransformer creates a new replace transformer
func NewReplaceTransformer(old, new string) *ReplaceTransformer {
	return &ReplaceTransformer{
		old: old,
		new: new,
	}
}

// Name returns the transformer name
func (t *ReplaceTransformer) Name() string {
	return "replace"
}

// Version returns the transformer version
func (t *ReplaceTransformer) Version() string {
	return "1.0.0"
}

// Description returns transformer description
func (t *ReplaceTransformer) Description() string {
	return "Replaces all occurrences of a substring with another substring"
}

// Category returns the transformer category
func (t *ReplaceTransformer) Category() string {
	return "string"
}

// Transform applies the replace transformation
func (t *ReplaceTransformer) Transform(ctx *TransformContext, input any) (any, error) {
	// Validate first
	if err := t.Validate(input); err != nil {
		return nil, err
	}

	// Handle empty old string - return unchanged
	if t.old == "" {
		return input.(string), nil
	}

	str := input.(string)
	return strings.ReplaceAll(str, t.old, t.new), nil
}

// Validate checks if input is valid for this transformer
func (t *ReplaceTransformer) Validate(input any) error {
	if input == nil {
		return valueobject.NewValidationError("input cannot be nil")
	}

	_, ok := input.(string)
	if !ok {
		return valueobject.NewValidationError("input must be a string")
	}

	return nil
}

// ============================================================================
// Concat Transformer
// ============================================================================

// ConcatTransformer joins multiple strings with a separator
type ConcatTransformer struct {
	separator string
}

// NewConcatTransformer creates a new concat transformer
func NewConcatTransformer(separator string) *ConcatTransformer {
	return &ConcatTransformer{
		separator: separator,
	}
}

// Name returns the transformer name
func (t *ConcatTransformer) Name() string {
	return "concat"
}

// Version returns the transformer version
func (t *ConcatTransformer) Version() string {
	return "1.0.0"
}

// Description returns transformer description
func (t *ConcatTransformer) Description() string {
	return "Joins multiple strings with a separator"
}

// Category returns the transformer category
func (t *ConcatTransformer) Category() string {
	return "string"
}

// Transform applies the concat transformation
func (t *ConcatTransformer) Transform(ctx *TransformContext, input any) (any, error) {
	// Validate first
	if err := t.Validate(input); err != nil {
		return nil, err
	}

	parts := input.([]string)
	return strings.Join(parts, t.separator), nil
}

// Validate checks if input is valid for this transformer
func (t *ConcatTransformer) Validate(input any) error {
	if input == nil {
		return valueobject.NewValidationError("input cannot be nil")
	}

	parts, ok := input.([]string)
	if !ok {
		return valueobject.NewValidationError("input must be a []string")
	}

	// Array is valid even if empty
	_ = parts
	return nil
}

// ============================================================================
// Substring Transformer
// ============================================================================

// SubstringTransformer extracts a substring from input
type SubstringTransformer struct {
	start int
	end   int
}

// NewSubstringTransformer creates a new substring transformer
func NewSubstringTransformer(start, end int) *SubstringTransformer {
	return &SubstringTransformer{
		start: start,
		end:   end,
	}
}

// Name returns the transformer name
func (t *SubstringTransformer) Name() string {
	return "substring"
}

// Version returns the transformer version
func (t *SubstringTransformer) Version() string {
	return "1.0.0"
}

// Description returns transformer description
func (t *SubstringTransformer) Description() string {
	return "Extracts a substring from input based on start and end indices"
}

// Category returns the transformer category
func (t *SubstringTransformer) Category() string {
	return "string"
}

// Transform applies the substring transformation
func (t *SubstringTransformer) Transform(ctx *TransformContext, input any) (any, error) {
	// Validate first
	if err := t.Validate(input); err != nil {
		return nil, err
	}

	str := input.(string)

	// Check if start > end
	if t.start > t.end {
		return nil, valueobject.NewValidationError("start index cannot be greater than end index")
	}

	// Handle boundaries
	start := t.start
	end := t.end

	if start < 0 {
		start = 0
	}
	if end > len(str) {
		end = len(str)
	}

	return str[start:end], nil
}

// Validate checks if input is valid for this transformer
func (t *SubstringTransformer) Validate(input any) error {
	if input == nil {
		return valueobject.NewValidationError("input cannot be nil")
	}

	_, ok := input.(string)
	if !ok {
		return valueobject.NewValidationError("input must be a string")
	}

	return nil
}

// ============================================================================
// Split Transformer
// ============================================================================

// SplitTransformer splits a string into parts by delimiter
type SplitTransformer struct {
	delimiter string
}

// NewSplitTransformer creates a new split transformer
func NewSplitTransformer(delimiter string) *SplitTransformer {
	return &SplitTransformer{
		delimiter: delimiter,
	}
}

// Name returns the transformer name
func (t *SplitTransformer) Name() string {
	return "split"
}

// Version returns the transformer version
func (t *SplitTransformer) Version() string {
	return "1.0.0"
}

// Description returns transformer description
func (t *SplitTransformer) Description() string {
	return "Splits input string into array of strings by delimiter"
}

// Category returns the transformer category
func (t *SplitTransformer) Category() string {
	return "string"
}

// Transform applies the split transformation
func (t *SplitTransformer) Transform(ctx *TransformContext, input any) (any, error) {
	// Validate first
	if err := t.Validate(input); err != nil {
		return nil, err
	}

	str := input.(string)

	// Handle empty delimiter
	if t.delimiter == "" {
		// Return single element array with entire string
		return []string{str}, nil
	}

	return strings.Split(str, t.delimiter), nil
}

// Validate checks if input is valid for this transformer
func (t *SplitTransformer) Validate(input any) error {
	if input == nil {
		return valueobject.NewValidationError("input cannot be nil")
	}

	_, ok := input.(string)
	if !ok {
		return valueobject.NewValidationError("input must be a string")
	}

	return nil
}
