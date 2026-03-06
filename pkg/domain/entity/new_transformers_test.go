package entity

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// ============================================================================
// Schema Validator Tests
// ============================================================================

func TestSchemaValidator_Name(t *testing.T) {
	s := NewSchemaValidatorTransformer(&SchemaDefinition{})
	assert.Equal(t, "schema_validate", s.Name())
	assert.Equal(t, "schema", s.Category())
}

func TestSchemaValidator_ValidInput(t *testing.T) {
	minLen := 2
	maxAge := 120.0
	schema := &SchemaDefinition{
		Fields: map[string]*SchemaRule{
			"name": {Type: "string", Required: true, MinLength: &minLen},
			"age":  {Type: "number", Required: true, Max: &maxAge},
		},
	}
	sv := NewSchemaValidatorTransformer(schema)

	input := map[string]any{
		"name": "Alice",
		"age":  30,
	}

	result, err := sv.Transform(NewTransformContext(), input)
	require.NoError(t, err)

	m := result.(map[string]any)
	assert.Equal(t, "Alice", m["name"])
	assert.Equal(t, 30, m["age"])
}

func TestSchemaValidator_RequiredFieldMissing(t *testing.T) {
	schema := &SchemaDefinition{
		Fields: map[string]*SchemaRule{
			"name": {Type: "string", Required: true},
		},
	}
	sv := NewSchemaValidatorTransformer(schema)

	_, err := sv.Transform(NewTransformContext(), map[string]any{})
	require.Error(t, err)
	assert.Contains(t, err.Error(), `"name" is required`)
}

func TestSchemaValidator_DefaultApplied(t *testing.T) {
	schema := &SchemaDefinition{
		Fields: map[string]*SchemaRule{
			"status": {Type: "string", Required: true, Default: "active"},
		},
	}
	sv := NewSchemaValidatorTransformer(schema)

	result, err := sv.Transform(NewTransformContext(), map[string]any{})
	require.NoError(t, err)

	m := result.(map[string]any)
	assert.Equal(t, "active", m["status"])
}

func TestSchemaValidator_OptionalDefaultApplied(t *testing.T) {
	schema := &SchemaDefinition{
		Fields: map[string]*SchemaRule{
			"role": {Type: "string", Default: "viewer"},
		},
	}
	sv := NewSchemaValidatorTransformer(schema)

	result, err := sv.Transform(NewTransformContext(), map[string]any{})
	require.NoError(t, err)

	m := result.(map[string]any)
	assert.Equal(t, "viewer", m["role"])
}

func TestSchemaValidator_TypeMismatch(t *testing.T) {
	schema := &SchemaDefinition{
		Fields: map[string]*SchemaRule{
			"age": {Type: "number", Required: true},
		},
	}
	sv := NewSchemaValidatorTransformer(schema)

	_, err := sv.Transform(NewTransformContext(), map[string]any{"age": "not-a-number"})
	require.Error(t, err)
	assert.Contains(t, err.Error(), "expected number")
}

func TestSchemaValidator_StringMinLength(t *testing.T) {
	minLen := 5
	schema := &SchemaDefinition{
		Fields: map[string]*SchemaRule{
			"code": {Type: "string", MinLength: &minLen},
		},
	}
	sv := NewSchemaValidatorTransformer(schema)

	_, err := sv.Transform(NewTransformContext(), map[string]any{"code": "AB"})
	require.Error(t, err)
	assert.Contains(t, err.Error(), "min")
}

func TestSchemaValidator_StringMaxLength(t *testing.T) {
	maxLen := 3
	schema := &SchemaDefinition{
		Fields: map[string]*SchemaRule{
			"code": {Type: "string", MaxLength: &maxLen},
		},
	}
	sv := NewSchemaValidatorTransformer(schema)

	_, err := sv.Transform(NewTransformContext(), map[string]any{"code": "ABCDE"})
	require.Error(t, err)
	assert.Contains(t, err.Error(), "max")
}

func TestSchemaValidator_PatternMatch(t *testing.T) {
	schema := &SchemaDefinition{
		Fields: map[string]*SchemaRule{
			"zip": {Type: "string", Pattern: `^\d{5}$`},
		},
	}
	sv := NewSchemaValidatorTransformer(schema)

	// Valid
	_, err := sv.Transform(NewTransformContext(), map[string]any{"zip": "12345"})
	require.NoError(t, err)

	// Invalid
	_, err = sv.Transform(NewTransformContext(), map[string]any{"zip": "ABC"})
	require.Error(t, err)
	assert.Contains(t, err.Error(), "pattern")
}

func TestSchemaValidator_Enum(t *testing.T) {
	schema := &SchemaDefinition{
		Fields: map[string]*SchemaRule{
			"color": {Type: "string", Enum: []string{"red", "green", "blue"}},
		},
	}
	sv := NewSchemaValidatorTransformer(schema)

	_, err := sv.Transform(NewTransformContext(), map[string]any{"color": "red"})
	require.NoError(t, err)

	_, err = sv.Transform(NewTransformContext(), map[string]any{"color": "yellow"})
	require.Error(t, err)
	assert.Contains(t, err.Error(), "enum")
}

func TestSchemaValidator_NumericRange(t *testing.T) {
	min := 0.0
	max := 100.0
	schema := &SchemaDefinition{
		Fields: map[string]*SchemaRule{
			"score": {Type: "number", Min: &min, Max: &max},
		},
	}
	sv := NewSchemaValidatorTransformer(schema)

	_, err := sv.Transform(NewTransformContext(), map[string]any{"score": 50})
	require.NoError(t, err)

	_, err = sv.Transform(NewTransformContext(), map[string]any{"score": -1})
	require.Error(t, err)
	assert.Contains(t, err.Error(), "min")

	_, err = sv.Transform(NewTransformContext(), map[string]any{"score": 200})
	require.Error(t, err)
	assert.Contains(t, err.Error(), "max")
}

func TestSchemaValidator_Validate(t *testing.T) {
	sv := NewSchemaValidatorTransformer(&SchemaDefinition{})

	assert.Error(t, sv.Validate(nil))
	assert.Error(t, sv.Validate("not a map"))
	assert.NoError(t, sv.Validate(map[string]any{}))
}

func TestSchemaValidator_DoesNotMutateInput(t *testing.T) {
	schema := &SchemaDefinition{
		Fields: map[string]*SchemaRule{
			"status": {Type: "string", Default: "active"},
		},
	}
	sv := NewSchemaValidatorTransformer(schema)

	input := map[string]any{}
	result, err := sv.Transform(NewTransformContext(), input)
	require.NoError(t, err)

	// Original should NOT have "status"
	_, exists := input["status"]
	assert.False(t, exists)

	// Result should have it
	m := result.(map[string]any)
	assert.Equal(t, "active", m["status"])
}

func TestSchemaValidator_BoolType(t *testing.T) {
	schema := &SchemaDefinition{
		Fields: map[string]*SchemaRule{
			"active": {Type: "bool", Required: true},
		},
	}
	sv := NewSchemaValidatorTransformer(schema)

	_, err := sv.Transform(NewTransformContext(), map[string]any{"active": true})
	require.NoError(t, err)

	_, err = sv.Transform(NewTransformContext(), map[string]any{"active": "yes"})
	require.Error(t, err)
	assert.Contains(t, err.Error(), "expected bool")
}

func TestSchemaValidator_ArrayType(t *testing.T) {
	schema := &SchemaDefinition{
		Fields: map[string]*SchemaRule{
			"tags": {Type: "array"},
		},
	}
	sv := NewSchemaValidatorTransformer(schema)

	_, err := sv.Transform(NewTransformContext(), map[string]any{
		"tags": []any{"a", "b"},
	})
	require.NoError(t, err)

	_, err = sv.Transform(NewTransformContext(), map[string]any{
		"tags": "not-an-array",
	})
	require.Error(t, err)
}

func TestSchemaValidator_ObjectType(t *testing.T) {
	schema := &SchemaDefinition{
		Fields: map[string]*SchemaRule{
			"meta": {Type: "object"},
		},
	}
	sv := NewSchemaValidatorTransformer(schema)

	_, err := sv.Transform(NewTransformContext(), map[string]any{
		"meta": map[string]any{"key": "val"},
	})
	require.NoError(t, err)

	_, err = sv.Transform(NewTransformContext(), map[string]any{
		"meta": "not-an-object",
	})
	require.Error(t, err)
}

// ============================================================================
// Field Mapping Tests
// ============================================================================

func TestFieldMapping_Name(t *testing.T) {
	fm := NewFieldMappingTransformer(nil, false)
	assert.Equal(t, "field_mapping", fm.Name())
	assert.Equal(t, "mapping", fm.Category())
}

func TestFieldMapping_Rename(t *testing.T) {
	fm := NewFieldMappingTransformer(map[string]string{
		"first_name": "firstName",
		"last_name":  "lastName",
	}, false)

	input := map[string]any{
		"first_name": "Alice",
		"last_name":  "Smith",
		"age":        30,
	}

	result, err := fm.Transform(NewTransformContext(), input)
	require.NoError(t, err)

	m := result.(map[string]any)
	assert.Equal(t, "Alice", m["firstName"])
	assert.Equal(t, "Smith", m["lastName"])
	assert.Equal(t, 30, m["age"]) // unmapped kept
}

func TestFieldMapping_DropUnmapped(t *testing.T) {
	fm := NewFieldMappingTransformer(map[string]string{
		"name": "full_name",
	}, true)

	input := map[string]any{
		"name":  "Alice",
		"extra": "should be dropped",
	}

	result, err := fm.Transform(NewTransformContext(), input)
	require.NoError(t, err)

	m := result.(map[string]any)
	assert.Equal(t, "Alice", m["full_name"])
	_, exists := m["extra"]
	assert.False(t, exists)
}

func TestFieldMapping_Validate(t *testing.T) {
	fm := NewFieldMappingTransformer(nil, false)
	assert.Error(t, fm.Validate(nil))
	assert.Error(t, fm.Validate("not a map"))
	assert.NoError(t, fm.Validate(map[string]any{}))
}

// ============================================================================
// Flatten Tests
// ============================================================================

func TestFlatten_Name(t *testing.T) {
	f := NewFlattenTransformer("")
	assert.Equal(t, "flatten", f.Name())
}

func TestFlatten_Simple(t *testing.T) {
	f := NewFlattenTransformer(".")

	input := map[string]any{
		"user": map[string]any{
			"name": "Alice",
			"address": map[string]any{
				"city": "NYC",
			},
		},
		"active": true,
	}

	result, err := f.Transform(NewTransformContext(), input)
	require.NoError(t, err)

	m := result.(map[string]any)
	assert.Equal(t, "Alice", m["user.name"])
	assert.Equal(t, "NYC", m["user.address.city"])
	assert.Equal(t, true, m["active"])
}

func TestFlatten_CustomSeparator(t *testing.T) {
	f := NewFlattenTransformer("/")

	input := map[string]any{
		"a": map[string]any{"b": "value"},
	}

	result, err := f.Transform(NewTransformContext(), input)
	require.NoError(t, err)

	m := result.(map[string]any)
	assert.Equal(t, "value", m["a/b"])
}

func TestFlatten_EmptyMap(t *testing.T) {
	f := NewFlattenTransformer("")
	result, err := f.Transform(NewTransformContext(), map[string]any{})
	require.NoError(t, err)

	m := result.(map[string]any)
	assert.Len(t, m, 0)
}

func TestFlatten_Validate(t *testing.T) {
	f := NewFlattenTransformer("")
	assert.Error(t, f.Validate(nil))
	assert.Error(t, f.Validate("string"))
	assert.NoError(t, f.Validate(map[string]any{}))
}

// ============================================================================
// Unflatten Tests
// ============================================================================

func TestUnflatten_Name(t *testing.T) {
	u := NewUnflattenTransformer("")
	assert.Equal(t, "unflatten", u.Name())
}

func TestUnflatten_Simple(t *testing.T) {
	u := NewUnflattenTransformer(".")

	input := map[string]any{
		"user.name":         "Alice",
		"user.address.city": "NYC",
		"active":            true,
	}

	result, err := u.Transform(NewTransformContext(), input)
	require.NoError(t, err)

	m := result.(map[string]any)
	user := m["user"].(map[string]any)
	assert.Equal(t, "Alice", user["name"])
	addr := user["address"].(map[string]any)
	assert.Equal(t, "NYC", addr["city"])
	assert.Equal(t, true, m["active"])
}

func TestUnflatten_Validate(t *testing.T) {
	u := NewUnflattenTransformer("")
	assert.Error(t, u.Validate(nil))
	assert.NoError(t, u.Validate(map[string]any{}))
}

// ============================================================================
// Flatten + Unflatten roundtrip
// ============================================================================

func TestFlattenUnflatten_Roundtrip(t *testing.T) {
	f := NewFlattenTransformer(".")
	u := NewUnflattenTransformer(".")

	original := map[string]any{
		"a": map[string]any{
			"b": "value1",
			"c": map[string]any{
				"d": "value2",
			},
		},
		"e": "value3",
	}

	flat, err := f.Transform(NewTransformContext(), original)
	require.NoError(t, err)

	unflat, err := u.Transform(NewTransformContext(), flat)
	require.NoError(t, err)

	m := unflat.(map[string]any)
	a := m["a"].(map[string]any)
	assert.Equal(t, "value1", a["b"])
	c := a["c"].(map[string]any)
	assert.Equal(t, "value2", c["d"])
	assert.Equal(t, "value3", m["e"])
}

// ============================================================================
// PickFields Tests
// ============================================================================

func TestPickFields_Name(t *testing.T) {
	p := NewPickFieldsTransformer([]string{"a"})
	assert.Equal(t, "pick_fields", p.Name())
}

func TestPickFields_SelectSubset(t *testing.T) {
	p := NewPickFieldsTransformer([]string{"name", "email"})

	input := map[string]any{
		"name":  "Alice",
		"email": "alice@example.com",
		"age":   30,
		"city":  "NYC",
	}

	result, err := p.Transform(NewTransformContext(), input)
	require.NoError(t, err)

	m := result.(map[string]any)
	assert.Len(t, m, 2)
	assert.Equal(t, "Alice", m["name"])
	assert.Equal(t, "alice@example.com", m["email"])
}

func TestPickFields_MissingFields(t *testing.T) {
	p := NewPickFieldsTransformer([]string{"name", "nonexistent"})

	result, err := p.Transform(NewTransformContext(), map[string]any{"name": "Alice"})
	require.NoError(t, err)

	m := result.(map[string]any)
	assert.Len(t, m, 1)
	assert.Equal(t, "Alice", m["name"])
}

// ============================================================================
// OmitFields Tests
// ============================================================================

func TestOmitFields_Name(t *testing.T) {
	o := NewOmitFieldsTransformer([]string{"a"})
	assert.Equal(t, "omit_fields", o.Name())
}

func TestOmitFields_RemoveFields(t *testing.T) {
	o := NewOmitFieldsTransformer([]string{"password", "ssn"})

	input := map[string]any{
		"name":     "Alice",
		"password": "secret",
		"ssn":      "123-45-6789",
		"email":    "alice@example.com",
	}

	result, err := o.Transform(NewTransformContext(), input)
	require.NoError(t, err)

	m := result.(map[string]any)
	assert.Len(t, m, 2)
	assert.Equal(t, "Alice", m["name"])
	assert.Equal(t, "alice@example.com", m["email"])
}

// ============================================================================
// SetField Tests
// ============================================================================

func TestSetField_Name(t *testing.T) {
	s := NewSetFieldTransformer("status", "active")
	assert.Equal(t, "set_field_status", s.Name())
}

func TestSetField_AddNew(t *testing.T) {
	s := NewSetFieldTransformer("status", "active")

	result, err := s.Transform(NewTransformContext(), map[string]any{"name": "Alice"})
	require.NoError(t, err)

	m := result.(map[string]any)
	assert.Equal(t, "Alice", m["name"])
	assert.Equal(t, "active", m["status"])
}

func TestSetField_Overwrite(t *testing.T) {
	s := NewSetFieldTransformer("status", "active")

	result, err := s.Transform(NewTransformContext(), map[string]any{"status": "inactive"})
	require.NoError(t, err)

	m := result.(map[string]any)
	assert.Equal(t, "active", m["status"])
}

// ============================================================================
// Template Transformer Tests
// ============================================================================

func TestTemplateTransformer_Name(t *testing.T) {
	tmpl := MustTemplateTransformer("greet", "Hello, {{.name}}!")
	assert.Equal(t, "template_greet", tmpl.Name())
	assert.Equal(t, "template", tmpl.Category())
}

func TestTemplateTransformer_Render(t *testing.T) {
	tmpl := MustTemplateTransformer("greet", "Hello, {{.name}}! You are {{.age}} years old.")

	input := map[string]any{
		"name": "Alice",
		"age":  30,
	}

	result, err := tmpl.Transform(NewTransformContext(), input)
	require.NoError(t, err)
	assert.Equal(t, "Hello, Alice! You are 30 years old.", result)
}

func TestTemplateTransformer_InvalidTemplate(t *testing.T) {
	_, err := NewTemplateTransformer("bad", "{{.unclosed")
	require.Error(t, err)
}

func TestTemplateTransformer_MustPanics(t *testing.T) {
	assert.Panics(t, func() {
		MustTemplateTransformer("bad", "{{.unclosed")
	})
}

func TestTemplateTransformer_Validate(t *testing.T) {
	tmpl := MustTemplateTransformer("test", "{{.x}}")
	assert.Error(t, tmpl.Validate(nil))
	assert.NoError(t, tmpl.Validate(map[string]any{}))
}

// ============================================================================
// JSONPath Tests
// ============================================================================

func TestJSONPath_Name(t *testing.T) {
	jp := NewJSONPathTransformer("a.b")
	assert.Equal(t, "jsonpath", jp.Name())
}

func TestJSONPath_SimpleExtract(t *testing.T) {
	jp := NewJSONPathTransformer("user.name")

	input := map[string]any{
		"user": map[string]any{
			"name": "Alice",
		},
	}

	result, err := jp.Transform(NewTransformContext(), input)
	require.NoError(t, err)
	assert.Equal(t, "Alice", result)
}

func TestJSONPath_DeepNested(t *testing.T) {
	jp := NewJSONPathTransformer("a.b.c.d")

	input := map[string]any{
		"a": map[string]any{
			"b": map[string]any{
				"c": map[string]any{
					"d": "deep",
				},
			},
		},
	}

	result, err := jp.Transform(NewTransformContext(), input)
	require.NoError(t, err)
	assert.Equal(t, "deep", result)
}

func TestJSONPath_ArrayIndex(t *testing.T) {
	jp := NewJSONPathTransformer("items.1.name")

	input := map[string]any{
		"items": []any{
			map[string]any{"name": "first"},
			map[string]any{"name": "second"},
		},
	}

	result, err := jp.Transform(NewTransformContext(), input)
	require.NoError(t, err)
	assert.Equal(t, "second", result)
}

func TestJSONPath_NotFound(t *testing.T) {
	jp := NewJSONPathTransformer("user.missing")

	input := map[string]any{
		"user": map[string]any{},
	}

	_, err := jp.Transform(NewTransformContext(), input)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "not found")
}

func TestJSONPath_ArrayOutOfBounds(t *testing.T) {
	jp := NewJSONPathTransformer("items.5")

	input := map[string]any{
		"items": []any{"a", "b"},
	}

	_, err := jp.Transform(NewTransformContext(), input)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "out of bounds")
}

func TestJSONPath_Validate(t *testing.T) {
	jp := NewJSONPathTransformer("a")
	assert.Error(t, jp.Validate(nil))
	assert.NoError(t, jp.Validate(map[string]any{}))
}

// ============================================================================
// MultiPath Tests
// ============================================================================

func TestMultiPath_Name(t *testing.T) {
	mp := NewMultiPathTransformer(nil)
	assert.Equal(t, "multi_path", mp.Name())
}

func TestMultiPath_Extract(t *testing.T) {
	mp := NewMultiPathTransformer(map[string]string{
		"name": "user.name",
		"city": "user.address.city",
	})

	input := map[string]any{
		"user": map[string]any{
			"name": "Alice",
			"address": map[string]any{
				"city": "NYC",
			},
		},
	}

	result, err := mp.Transform(NewTransformContext(), input)
	require.NoError(t, err)

	m := result.(map[string]any)
	assert.Equal(t, "Alice", m["name"])
	assert.Equal(t, "NYC", m["city"])
}

func TestMultiPath_ErrorOnMissing(t *testing.T) {
	mp := NewMultiPathTransformer(map[string]string{
		"x": "missing.path",
	})

	_, err := mp.Transform(NewTransformContext(), map[string]any{})
	require.Error(t, err)
}

// ============================================================================
// Aggregation Tests
// ============================================================================

func TestAggregation_Sum(t *testing.T) {
	a := NewAggregationTransformer(AggSum)
	assert.Equal(t, "aggregate_sum", a.Name())
	assert.Equal(t, "aggregation", a.Category())

	result, err := a.Transform(NewTransformContext(), []any{1, 2, 3, 4, 5})
	require.NoError(t, err)
	assert.Equal(t, 15.0, result)
}

func TestAggregation_Avg(t *testing.T) {
	a := NewAggregationTransformer(AggAvg)

	result, err := a.Transform(NewTransformContext(), []any{10, 20, 30})
	require.NoError(t, err)
	assert.Equal(t, 20.0, result)
}

func TestAggregation_Min(t *testing.T) {
	a := NewAggregationTransformer(AggMin)

	result, err := a.Transform(NewTransformContext(), []any{5, 3, 8, 1, 9})
	require.NoError(t, err)
	assert.Equal(t, 1.0, result)
}

func TestAggregation_Max(t *testing.T) {
	a := NewAggregationTransformer(AggMax)

	result, err := a.Transform(NewTransformContext(), []any{5, 3, 8, 1, 9})
	require.NoError(t, err)
	assert.Equal(t, 9.0, result)
}

func TestAggregation_Count(t *testing.T) {
	a := NewAggregationTransformer(AggCount)

	result, err := a.Transform(NewTransformContext(), []any{1, 2, 3})
	require.NoError(t, err)
	assert.Equal(t, 3.0, result)
}

func TestAggregation_CountEmpty(t *testing.T) {
	a := NewAggregationTransformer(AggCount)

	result, err := a.Transform(NewTransformContext(), []any{})
	require.NoError(t, err)
	assert.Equal(t, 0.0, result)
}

func TestAggregation_Median_Odd(t *testing.T) {
	a := NewAggregationTransformer(AggMedian)

	result, err := a.Transform(NewTransformContext(), []any{3, 1, 2})
	require.NoError(t, err)
	assert.Equal(t, 2.0, result)
}

func TestAggregation_Median_Even(t *testing.T) {
	a := NewAggregationTransformer(AggMedian)

	result, err := a.Transform(NewTransformContext(), []any{1, 2, 3, 4})
	require.NoError(t, err)
	assert.Equal(t, 2.5, result)
}

func TestAggregation_Float64Slice(t *testing.T) {
	a := NewAggregationTransformer(AggSum)

	result, err := a.Transform(NewTransformContext(), []float64{1.5, 2.5, 3.0})
	require.NoError(t, err)
	assert.Equal(t, 7.0, result)
}

func TestAggregation_IntSlice(t *testing.T) {
	a := NewAggregationTransformer(AggSum)

	result, err := a.Transform(NewTransformContext(), []int{10, 20, 30})
	require.NoError(t, err)
	assert.Equal(t, 60.0, result)
}

func TestAggregation_Validate(t *testing.T) {
	a := NewAggregationTransformer(AggSum)

	assert.Error(t, a.Validate(nil))
	assert.Error(t, a.Validate("not a slice"))
	assert.Error(t, a.Validate([]any{})) // empty for sum
	assert.NoError(t, a.Validate([]any{1, 2}))
}

func TestAggregation_EmptySliceError(t *testing.T) {
	a := NewAggregationTransformer(AggSum)

	_, err := a.Transform(NewTransformContext(), []any{})
	require.Error(t, err)
}

func TestAggregation_NonNumericElement(t *testing.T) {
	a := NewAggregationTransformer(AggSum)

	_, err := a.Transform(NewTransformContext(), []any{1, "two", 3})
	require.Error(t, err)
	assert.Contains(t, err.Error(), "element 1")
}
