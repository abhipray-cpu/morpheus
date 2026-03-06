package entity

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/abhipray-cpu/morpheus/pkg/domain/valueobject"
)

// ============================================================================
// JSONPath Extractor Transformer
// ============================================================================

// JSONPathTransformer extracts a value from nested data using a simple
// dot-notation path (e.g., "user.address.city" or "items.0.name").
//
// Array indices are supported as numeric path segments.
// This is a lightweight alternative to full JSONPath ($..store.book[*].author).
type JSONPathTransformer struct {
	path string
}

// NewJSONPathTransformer creates a path extractor with the given dot-notation path.
func NewJSONPathTransformer(path string) *JSONPathTransformer {
	return &JSONPathTransformer{path: path}
}

func (t *JSONPathTransformer) Name() string        { return "jsonpath" }
func (t *JSONPathTransformer) Version() string     { return "1.0.0" }
func (t *JSONPathTransformer) Description() string { return "Extracts a value using dot-notation path" }
func (t *JSONPathTransformer) Category() string    { return "utility" }

func (t *JSONPathTransformer) Validate(input any) error {
	if input == nil {
		return valueobject.NewValidationError("input cannot be nil")
	}
	return nil
}

func (t *JSONPathTransformer) Transform(ctx *TransformContext, input any) (any, error) {
	parts := strings.Split(t.path, ".")
	current := input

	for _, part := range parts {
		switch v := current.(type) {
		case map[string]any:
			val, exists := v[part]
			if !exists {
				return nil, fmt.Errorf("path %q: key %q not found", t.path, part)
			}
			current = val
		case []any:
			idx, err := strconv.Atoi(part)
			if err != nil {
				return nil, fmt.Errorf("path %q: expected array index, got %q", t.path, part)
			}
			if idx < 0 || idx >= len(v) {
				return nil, fmt.Errorf("path %q: index %d out of bounds (len=%d)", t.path, idx, len(v))
			}
			current = v[idx]
		default:
			return nil, fmt.Errorf("path %q: cannot traverse %T at %q", t.path, current, part)
		}
	}

	return current, nil
}

// ============================================================================
// Multi-Path Extractor Transformer
// ============================================================================

// MultiPathTransformer extracts multiple paths from the input and returns
// a map with the results.
type MultiPathTransformer struct {
	paths map[string]string // alias -> dot.path
}

// NewMultiPathTransformer creates a transformer that extracts multiple paths.
// The keys in paths are the output field names, values are dot-notation paths.
func NewMultiPathTransformer(paths map[string]string) *MultiPathTransformer {
	return &MultiPathTransformer{paths: paths}
}

func (t *MultiPathTransformer) Name() string        { return "multi_path" }
func (t *MultiPathTransformer) Version() string     { return "1.0.0" }
func (t *MultiPathTransformer) Description() string { return "Extracts multiple dot-notation paths into a map" }
func (t *MultiPathTransformer) Category() string    { return "utility" }

func (t *MultiPathTransformer) Validate(input any) error {
	if input == nil {
		return valueobject.NewValidationError("input cannot be nil")
	}
	return nil
}

func (t *MultiPathTransformer) Transform(ctx *TransformContext, input any) (any, error) {
	result := make(map[string]any, len(t.paths))

	for alias, path := range t.paths {
		extractor := NewJSONPathTransformer(path)
		val, err := extractor.Transform(ctx, input)
		if err != nil {
			return nil, fmt.Errorf("extracting %q (%s): %w", alias, path, err)
		}
		result[alias] = val
	}

	return result, nil
}
