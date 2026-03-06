package entity

import (
	"fmt"
	"math"
	"time"

	"github.com/abhipray-cpu/morpheus/pkg/domain/valueobject"
)

// ============================================================================
// Format Transformer
// ============================================================================

// FormatTransformer formats a time to string using layout
type FormatTransformer struct {
	layout string
}

// NewFormatTransformer creates a new format transformer
func NewFormatTransformer(layout string) *FormatTransformer {
	return &FormatTransformer{
		layout: layout,
	}
}

// Name returns the transformer name
func (t *FormatTransformer) Name() string {
	return "format"
}

// Version returns the transformer version
func (t *FormatTransformer) Version() string {
	return "1.0.0"
}

// Description returns transformer description
func (t *FormatTransformer) Description() string {
	return "Formats a time value into a string using a layout"
}

// Category returns the transformer category
func (t *FormatTransformer) Category() string {
	return "datetime"
}

// Transform applies the formatting
func (t *FormatTransformer) Transform(ctx *TransformContext, input any) (any, error) {
	if err := t.Validate(input); err != nil {
		return nil, err
	}

	tm := input.(time.Time)

	// Handle special layouts
	if t.layout == "RFC3339" {
		return tm.Format(time.RFC3339), nil
	}

	return tm.Format(t.layout), nil
}

// Validate checks if input is valid
func (t *FormatTransformer) Validate(input any) error {
	if input == nil {
		return valueobject.NewValidationError("input cannot be nil")
	}

	_, ok := input.(time.Time)
	if !ok {
		return valueobject.NewValidationError("input must be time.Time")
	}

	return nil
}

// ============================================================================
// Parse Transformer
// ============================================================================

// ParseTransformer parses a string into time using layout
type ParseTransformer struct {
	layout string
}

// NewParseTransformer creates a new parse transformer
func NewParseTransformer(layout string) *ParseTransformer {
	return &ParseTransformer{
		layout: layout,
	}
}

// Name returns the transformer name
func (t *ParseTransformer) Name() string {
	return "parse"
}

// Version returns the transformer version
func (t *ParseTransformer) Version() string {
	return "1.0.0"
}

// Description returns transformer description
func (t *ParseTransformer) Description() string {
	return "Parses a string into a time value using a layout"
}

// Category returns the transformer category
func (t *ParseTransformer) Category() string {
	return "datetime"
}

// Transform applies the parsing
func (t *ParseTransformer) Transform(ctx *TransformContext, input any) (any, error) {
	if err := t.Validate(input); err != nil {
		return nil, err
	}

	str := input.(string)

	tm, err := time.Parse(t.layout, str)
	if err != nil {
		return nil, valueobject.NewValidationError(fmt.Sprintf("failed to parse time: %v", err))
	}

	return tm, nil
}

// Validate checks if input is valid
func (t *ParseTransformer) Validate(input any) error {
	if input == nil {
		return valueobject.NewValidationError("input cannot be nil")
	}

	_, ok := input.(string)
	if !ok {
		return valueobject.NewValidationError("input must be string")
	}

	return nil
}

// ============================================================================
// AddDuration Transformer
// ============================================================================

// AddDurationTransformer adds a duration to a time
type AddDurationTransformer struct {
	duration time.Duration
}

// NewAddDurationTransformer creates a new add duration transformer
func NewAddDurationTransformer(durationStr string) *AddDurationTransformer {
	duration, _ := time.ParseDuration(durationStr)
	return &AddDurationTransformer{
		duration: duration,
	}
}

// Name returns the transformer name
func (t *AddDurationTransformer) Name() string {
	return "add_duration"
}

// Version returns the transformer version
func (t *AddDurationTransformer) Version() string {
	return "1.0.0"
}

// Description returns transformer description
func (t *AddDurationTransformer) Description() string {
	return "Adds a duration to a time value"
}

// Category returns the transformer category
func (t *AddDurationTransformer) Category() string {
	return "datetime"
}

// Transform applies the duration addition
func (t *AddDurationTransformer) Transform(ctx *TransformContext, input any) (any, error) {
	if err := t.Validate(input); err != nil {
		return nil, err
	}

	tm := input.(time.Time)
	return tm.Add(t.duration), nil
}

// Validate checks if input is valid
func (t *AddDurationTransformer) Validate(input any) error {
	if input == nil {
		return valueobject.NewValidationError("input cannot be nil")
	}

	_, ok := input.(time.Time)
	if !ok {
		return valueobject.NewValidationError("input must be time.Time")
	}

	return nil
}

// ============================================================================
// SubtractDuration Transformer
// ============================================================================

// SubtractDurationTransformer subtracts a duration from a time
type SubtractDurationTransformer struct {
	duration time.Duration
}

// NewSubtractDurationTransformer creates a new subtract duration transformer
func NewSubtractDurationTransformer(durationStr string) *SubtractDurationTransformer {
	duration, _ := time.ParseDuration(durationStr)
	return &SubtractDurationTransformer{
		duration: duration,
	}
}

// Name returns the transformer name
func (t *SubtractDurationTransformer) Name() string {
	return "subtract_duration"
}

// Version returns the transformer version
func (t *SubtractDurationTransformer) Version() string {
	return "1.0.0"
}

// Description returns transformer description
func (t *SubtractDurationTransformer) Description() string {
	return "Subtracts a duration from a time value"
}

// Category returns the transformer category
func (t *SubtractDurationTransformer) Category() string {
	return "datetime"
}

// Transform applies the duration subtraction
func (t *SubtractDurationTransformer) Transform(ctx *TransformContext, input any) (any, error) {
	if err := t.Validate(input); err != nil {
		return nil, err
	}

	tm := input.(time.Time)
	return tm.Add(-t.duration), nil
}

// Validate checks if input is valid
func (t *SubtractDurationTransformer) Validate(input any) error {
	if input == nil {
		return valueobject.NewValidationError("input cannot be nil")
	}

	_, ok := input.(time.Time)
	if !ok {
		return valueobject.NewValidationError("input must be time.Time")
	}

	return nil
}

// ============================================================================
// DaysBetween Transformer
// ============================================================================

// DaysBetweenTransformer calculates days between two times
type DaysBetweenTransformer struct {
	referenceTime time.Time
}

// NewDaysBetweenTransformer creates a new days between transformer
func NewDaysBetweenTransformer(referenceTime any) *DaysBetweenTransformer {
	tm, _ := referenceTime.(time.Time)
	return &DaysBetweenTransformer{
		referenceTime: tm,
	}
}

// Name returns the transformer name
func (t *DaysBetweenTransformer) Name() string {
	return "days_between"
}

// Version returns the transformer version
func (t *DaysBetweenTransformer) Version() string {
	return "1.0.0"
}

// Description returns transformer description
func (t *DaysBetweenTransformer) Description() string {
	return "Calculates the number of days between input time and reference time"
}

// Category returns the transformer category
func (t *DaysBetweenTransformer) Category() string {
	return "datetime"
}

// Transform calculates the difference in days
func (t *DaysBetweenTransformer) Transform(ctx *TransformContext, input any) (any, error) {
	if err := t.Validate(input); err != nil {
		return nil, err
	}

	tm := input.(time.Time)
	diff := tm.Sub(t.referenceTime)
	days := diff.Hours() / 24

	// Round to nearest day
	return math.Round(days*100) / 100, nil
}

// Validate checks if input is valid
func (t *DaysBetweenTransformer) Validate(input any) error {
	if input == nil {
		return valueobject.NewValidationError("input cannot be nil")
	}

	_, ok := input.(time.Time)
	if !ok {
		return valueobject.NewValidationError("input must be time.Time")
	}

	return nil
}
