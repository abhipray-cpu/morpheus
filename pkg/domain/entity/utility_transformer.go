package entity

import (
	"strings"
	"unicode/utf8"

	"github.com/abhipray-cpu/morpheus/pkg/domain/valueobject"
)

// ============================================================================
// Reverse Transformer
// ============================================================================

// ReverseTransformer reverses a string
type ReverseTransformer struct{}

func NewReverseTransformer() *ReverseTransformer {
	return &ReverseTransformer{}
}

// Name returns the transformer name
func (t *ReverseTransformer) Name() string {
	return "reverse"
}

// Version returns the transformer version
func (t *ReverseTransformer) Version() string {
	return "1.0.0"
}

// Description returns transformer description
func (t *ReverseTransformer) Description() string {
	return "Reverses a string"
}

// Category returns the transformer category
func (t *ReverseTransformer) Category() string {
	return "utility"
}

// Validate checks if the input is valid for this transformer
func (t *ReverseTransformer) Validate(input any) error {
	if input == nil {
		return valueobject.NewValidationError("input cannot be nil")
	}

	_, ok := input.(string)
	if !ok {
		return valueobject.NewValidationError("input must be string")
	}

	return nil
}

// Transform applies the transformation
func (t *ReverseTransformer) Transform(ctx *TransformContext, input any) (any, error) {
	str, ok := input.(string)
	if !ok {
		return nil, valueobject.NewValidationError("input must be string")
	}

	// Convert to runes to handle Unicode properly
	runes := []rune(str)
	for i, j := 0, len(runes)-1; i < j; i, j = i+1, j-1 {
		runes[i], runes[j] = runes[j], runes[i]
	}

	return string(runes), nil
}

// ============================================================================
// RepeatString Transformer
// ============================================================================

// RepeatStringTransformer repeats a string N times
type RepeatStringTransformer struct {
	count int
}

func NewRepeatStringTransformer(count int) *RepeatStringTransformer {
	return &RepeatStringTransformer{count: count}
}

// Name returns the transformer name
func (t *RepeatStringTransformer) Name() string {
	return "repeat_string"
}

// Version returns the transformer version
func (t *RepeatStringTransformer) Version() string {
	return "1.0.0"
}

// Description returns transformer description
func (t *RepeatStringTransformer) Description() string {
	return "Repeats a string N times"
}

// Category returns the transformer category
func (t *RepeatStringTransformer) Category() string {
	return "utility"
}

// Validate checks if the input is valid for this transformer
func (t *RepeatStringTransformer) Validate(input any) error {
	if input == nil {
		return valueobject.NewValidationError("input cannot be nil")
	}

	_, ok := input.(string)
	if !ok {
		return valueobject.NewValidationError("input must be string")
	}

	return nil
}

// Transform applies the transformation
func (t *RepeatStringTransformer) Transform(ctx *TransformContext, input any) (any, error) {
	str, ok := input.(string)
	if !ok {
		return nil, valueobject.NewValidationError("input must be string")
	}

	return strings.Repeat(str, t.count), nil
}

// ============================================================================
// CountCharacters Transformer
// ============================================================================

// CountCharactersTransformer counts the characters in a string
type CountCharactersTransformer struct{}

func NewCountCharactersTransformer() *CountCharactersTransformer {
	return &CountCharactersTransformer{}
}

// Name returns the transformer name
func (t *CountCharactersTransformer) Name() string {
	return "count_characters"
}

// Version returns the transformer version
func (t *CountCharactersTransformer) Version() string {
	return "1.0.0"
}

// Description returns transformer description
func (t *CountCharactersTransformer) Description() string {
	return "Counts the number of characters in a string"
}

// Category returns the transformer category
func (t *CountCharactersTransformer) Category() string {
	return "utility"
}

// Validate checks if the input is valid for this transformer
func (t *CountCharactersTransformer) Validate(input any) error {
	if input == nil {
		return valueobject.NewValidationError("input cannot be nil")
	}

	_, ok := input.(string)
	if !ok {
		return valueobject.NewValidationError("input must be string")
	}

	return nil
}

// Transform applies the transformation
func (t *CountCharactersTransformer) Transform(ctx *TransformContext, input any) (any, error) {
	str, ok := input.(string)
	if !ok {
		return nil, valueobject.NewValidationError("input must be string")
	}

	// Use utf8.RuneCountInString to properly count Unicode characters
	return float64(utf8.RuneCountInString(str)), nil
}

// ============================================================================
// ReplaceWhitespace Transformer
// ============================================================================

// ReplaceWhitespaceTransformer replaces whitespace with a specified character
type ReplaceWhitespaceTransformer struct {
	replacement string
}

func NewReplaceWhitespaceTransformer(replacement string) *ReplaceWhitespaceTransformer {
	return &ReplaceWhitespaceTransformer{replacement: replacement}
}

// Name returns the transformer name
func (t *ReplaceWhitespaceTransformer) Name() string {
	return "replace_whitespace"
}

// Version returns the transformer version
func (t *ReplaceWhitespaceTransformer) Version() string {
	return "1.0.0"
}

// Description returns transformer description
func (t *ReplaceWhitespaceTransformer) Description() string {
	return "Replaces whitespace with a specified character"
}

// Category returns the transformer category
func (t *ReplaceWhitespaceTransformer) Category() string {
	return "utility"
}

// Validate checks if the input is valid for this transformer
func (t *ReplaceWhitespaceTransformer) Validate(input any) error {
	if input == nil {
		return valueobject.NewValidationError("input cannot be nil")
	}

	_, ok := input.(string)
	if !ok {
		return valueobject.NewValidationError("input must be string")
	}

	return nil
}

// Transform applies the transformation
func (t *ReplaceWhitespaceTransformer) Transform(ctx *TransformContext, input any) (any, error) {
	str, ok := input.(string)
	if !ok {
		return nil, valueobject.NewValidationError("input must be string")
	}

	// Replace all whitespace characters
	result := strings.Map(func(r rune) rune {
		if r == ' ' || r == '\t' || r == '\n' || r == '\r' {
			// Return the first rune of the replacement string
			if len(t.replacement) > 0 {
				return []rune(t.replacement)[0]
			}
			return r
		}
		return r
	}, str)

	return result, nil
}
