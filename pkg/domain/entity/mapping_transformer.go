package entity

import (
	"github.com/abhipray-cpu/morpheus/pkg/domain/valueobject"
)

// ============================================================================
// Field Mapping Transformer
// ============================================================================

// FieldMappingTransformer renames keys in a map[string]any according
// to a mapping definition. Keys not in the mapping are kept unchanged unless
// DropUnmapped is true.
type FieldMappingTransformer struct {
	mapping      map[string]string // oldKey -> newKey
	dropUnmapped bool
}

// NewFieldMappingTransformer creates a field mapping transformer.
// mapping maps source field names to destination field names.
// If dropUnmapped is true, fields not present in the mapping are dropped.
func NewFieldMappingTransformer(mapping map[string]string, dropUnmapped bool) *FieldMappingTransformer {
	return &FieldMappingTransformer{
		mapping:      mapping,
		dropUnmapped: dropUnmapped,
	}
}

func (t *FieldMappingTransformer) Name() string    { return "field_mapping" }
func (t *FieldMappingTransformer) Version() string { return "1.0.0" }
func (t *FieldMappingTransformer) Description() string {
	return "Renames fields in a map according to a mapping"
}
func (t *FieldMappingTransformer) Category() string { return "mapping" }

func (t *FieldMappingTransformer) Validate(input any) error {
	if input == nil {
		return valueobject.NewValidationError("input cannot be nil")
	}
	if _, ok := input.(map[string]any); !ok {
		return valueobject.NewValidationError("input must be map[string]any")
	}
	return nil
}

func (t *FieldMappingTransformer) Transform(ctx *TransformContext, input any) (any, error) {
	data, ok := input.(map[string]any)
	if !ok {
		return nil, valueobject.NewValidationError("input must be map[string]any")
	}

	result := make(map[string]any, len(data))

	for key, val := range data {
		if newKey, mapped := t.mapping[key]; mapped {
			result[newKey] = val
		} else if !t.dropUnmapped {
			result[key] = val
		}
	}

	return result, nil
}

// ============================================================================
// Set Value Transformer
// ============================================================================

// SetValueTransformer replaces any input with a constant value read from
// the transform context parameter "value". This is used by the rule engine
// to set a field to a specific value when a rule matches.
//
//	ctx.Set("value", "high")
//	result, _ := t.Transform(ctx, "old")  // result = "high"
type SetValueTransformer struct{}

// NewSetValueTransformer creates a set_value transformer.
func NewSetValueTransformer() *SetValueTransformer {
	return &SetValueTransformer{}
}

func (t *SetValueTransformer) Name() string    { return "set_value" }
func (t *SetValueTransformer) Version() string { return "1.0.0" }
func (t *SetValueTransformer) Description() string {
	return "Replaces input with a constant value from params"
}
func (t *SetValueTransformer) Category() string { return "mapping" }

func (t *SetValueTransformer) Validate(_ any) error { return nil }

func (t *SetValueTransformer) Transform(ctx *TransformContext, _ any) (any, error) {
	val, ok := ctx.Get("value")
	if !ok {
		return nil, valueobject.NewValidationError("set_value requires a 'value' parameter")
	}
	return val, nil
}
