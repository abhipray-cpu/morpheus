package entity

import (
	"fmt"
	"strings"

	"github.com/abhipray-cpu/morpheus/pkg/domain/valueobject"
)

// ============================================================================
// Flatten Transformer
// ============================================================================

// FlattenTransformer flattens a nested map into a single-level map using
// dot-separated keys.
//
// Example:
//
//	{"user": {"name": "Alice", "address": {"city": "NYC"}}}
//	→ {"user.name": "Alice", "user.address.city": "NYC"}
type FlattenTransformer struct {
	separator string
}

// NewFlattenTransformer creates a flatten transformer with the given separator.
// If separator is empty, "." is used as default.
func NewFlattenTransformer(separator string) *FlattenTransformer {
	if separator == "" {
		separator = "."
	}
	return &FlattenTransformer{separator: separator}
}

func (t *FlattenTransformer) Name() string        { return "flatten" }
func (t *FlattenTransformer) Version() string     { return "1.0.0" }
func (t *FlattenTransformer) Description() string { return "Flattens a nested map into dot-separated keys" }
func (t *FlattenTransformer) Category() string    { return "utility" }

func (t *FlattenTransformer) Validate(input any) error {
	if input == nil {
		return valueobject.NewValidationError("input cannot be nil")
	}
	if _, ok := input.(map[string]any); !ok {
		return valueobject.NewValidationError("input must be map[string]any")
	}
	return nil
}

func (t *FlattenTransformer) Transform(ctx *TransformContext, input any) (any, error) {
	data, ok := input.(map[string]any)
	if !ok {
		return nil, valueobject.NewValidationError("input must be map[string]any")
	}

	result := make(map[string]any)
	t.flatten("", data, result)
	return result, nil
}

func (t *FlattenTransformer) flatten(prefix string, data map[string]any, result map[string]any) {
	for key, val := range data {
		fullKey := key
		if prefix != "" {
			fullKey = prefix + t.separator + key
		}

		if nested, ok := val.(map[string]any); ok {
			t.flatten(fullKey, nested, result)
		} else {
			result[fullKey] = val
		}
	}
}

// ============================================================================
// Unflatten Transformer
// ============================================================================

// UnflattenTransformer converts a flat map with dot-separated keys back into
// a nested map.
//
// Example:
//
//	{"user.name": "Alice", "user.address.city": "NYC"}
//	→ {"user": {"name": "Alice", "address": {"city": "NYC"}}}
type UnflattenTransformer struct {
	separator string
}

// NewUnflattenTransformer creates an unflatten transformer.
func NewUnflattenTransformer(separator string) *UnflattenTransformer {
	if separator == "" {
		separator = "."
	}
	return &UnflattenTransformer{separator: separator}
}

func (t *UnflattenTransformer) Name() string        { return "unflatten" }
func (t *UnflattenTransformer) Version() string     { return "1.0.0" }
func (t *UnflattenTransformer) Description() string { return "Unflattens dot-separated keys into a nested map" }
func (t *UnflattenTransformer) Category() string    { return "utility" }

func (t *UnflattenTransformer) Validate(input any) error {
	if input == nil {
		return valueobject.NewValidationError("input cannot be nil")
	}
	if _, ok := input.(map[string]any); !ok {
		return valueobject.NewValidationError("input must be map[string]any")
	}
	return nil
}

func (t *UnflattenTransformer) Transform(ctx *TransformContext, input any) (any, error) {
	data, ok := input.(map[string]any)
	if !ok {
		return nil, valueobject.NewValidationError("input must be map[string]any")
	}

	result := make(map[string]any)

	for key, val := range data {
		parts := strings.Split(key, t.separator)
		t.setNested(result, parts, val)
	}

	return result, nil
}

func (t *UnflattenTransformer) setNested(data map[string]any, keys []string, val any) {
	if len(keys) == 1 {
		data[keys[0]] = val
		return
	}

	child, exists := data[keys[0]]
	if !exists {
		child = make(map[string]any)
		data[keys[0]] = child
	}

	childMap, ok := child.(map[string]any)
	if !ok {
		// Key conflict — a leaf value already exists at this path.
		// Overwrite with a nested map.
		childMap = make(map[string]any)
		data[keys[0]] = childMap
	}

	t.setNested(childMap, keys[1:], val)
}

// ============================================================================
// Pick Fields Transformer
// ============================================================================

// PickFieldsTransformer extracts only the specified fields from a map.
type PickFieldsTransformer struct {
	fields []string
}

// NewPickFieldsTransformer creates a transformer that keeps only the listed fields.
func NewPickFieldsTransformer(fields []string) *PickFieldsTransformer {
	return &PickFieldsTransformer{fields: fields}
}

func (t *PickFieldsTransformer) Name() string        { return "pick_fields" }
func (t *PickFieldsTransformer) Version() string     { return "1.0.0" }
func (t *PickFieldsTransformer) Description() string { return "Extracts only the specified fields from a map" }
func (t *PickFieldsTransformer) Category() string    { return "utility" }

func (t *PickFieldsTransformer) Validate(input any) error {
	if input == nil {
		return valueobject.NewValidationError("input cannot be nil")
	}
	if _, ok := input.(map[string]any); !ok {
		return valueobject.NewValidationError("input must be map[string]any")
	}
	return nil
}

func (t *PickFieldsTransformer) Transform(ctx *TransformContext, input any) (any, error) {
	data, ok := input.(map[string]any)
	if !ok {
		return nil, valueobject.NewValidationError("input must be map[string]any")
	}

	result := make(map[string]any, len(t.fields))
	for _, field := range t.fields {
		if val, exists := data[field]; exists {
			result[field] = val
		}
	}

	return result, nil
}

// ============================================================================
// OmitFields Transformer
// ============================================================================

// OmitFieldsTransformer removes specified fields from a map.
type OmitFieldsTransformer struct {
	fields map[string]bool
}

// NewOmitFieldsTransformer creates a transformer that removes the listed fields.
func NewOmitFieldsTransformer(fields []string) *OmitFieldsTransformer {
	set := make(map[string]bool, len(fields))
	for _, f := range fields {
		set[f] = true
	}
	return &OmitFieldsTransformer{fields: set}
}

func (t *OmitFieldsTransformer) Name() string        { return "omit_fields" }
func (t *OmitFieldsTransformer) Version() string     { return "1.0.0" }
func (t *OmitFieldsTransformer) Description() string { return "Removes specified fields from a map" }
func (t *OmitFieldsTransformer) Category() string    { return "utility" }

func (t *OmitFieldsTransformer) Validate(input any) error {
	if input == nil {
		return valueobject.NewValidationError("input cannot be nil")
	}
	if _, ok := input.(map[string]any); !ok {
		return valueobject.NewValidationError("input must be map[string]any")
	}
	return nil
}

func (t *OmitFieldsTransformer) Transform(ctx *TransformContext, input any) (any, error) {
	data, ok := input.(map[string]any)
	if !ok {
		return nil, valueobject.NewValidationError("input must be map[string]any")
	}

	result := make(map[string]any, len(data))
	for key, val := range data {
		if !t.fields[key] {
			result[key] = val
		}
	}

	return result, nil
}

// ============================================================================
// SetField Transformer
// ============================================================================

// SetFieldTransformer sets (or overwrites) a field in a map to a fixed value.
type SetFieldTransformer struct {
	field string
	value any
}

// NewSetFieldTransformer creates a transformer that sets a field to a fixed value.
func NewSetFieldTransformer(field string, value any) *SetFieldTransformer {
	return &SetFieldTransformer{field: field, value: value}
}

func (t *SetFieldTransformer) Name() string {
	return fmt.Sprintf("set_field_%s", t.field)
}
func (t *SetFieldTransformer) Version() string     { return "1.0.0" }
func (t *SetFieldTransformer) Description() string { return "Sets a field in a map to a fixed value" }
func (t *SetFieldTransformer) Category() string    { return "utility" }

func (t *SetFieldTransformer) Validate(input any) error {
	if input == nil {
		return valueobject.NewValidationError("input cannot be nil")
	}
	if _, ok := input.(map[string]any); !ok {
		return valueobject.NewValidationError("input must be map[string]any")
	}
	return nil
}

func (t *SetFieldTransformer) Transform(ctx *TransformContext, input any) (any, error) {
	data, ok := input.(map[string]any)
	if !ok {
		return nil, valueobject.NewValidationError("input must be map[string]any")
	}

	result := make(map[string]any, len(data)+1)
	for k, v := range data {
		result[k] = v
	}
	result[t.field] = t.value

	return result, nil
}
