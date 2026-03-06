package entity

import (
	"testing"
	"time"

	"github.com/abhipray-cpu/morpheus/pkg/domain/valueobject"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// ============================================================================
// Transformer Interface Tests
// ============================================================================

// MockTransformer is a test implementation of Transformer
type MockTransformer struct {
	name    string
	version string
	result  any
	err     error
}

func (m *MockTransformer) Name() string {
	return m.name
}

func (m *MockTransformer) Version() string {
	return m.version
}

func (m *MockTransformer) Description() string {
	return "Mock transformer for testing"
}

func (m *MockTransformer) Category() string {
	return "test"
}

func (m *MockTransformer) Transform(ctx *TransformContext, input any) (any, error) {
	if m.err != nil {
		return nil, m.err
	}
	return m.result, nil
}

func (m *MockTransformer) Validate(input any) error {
	if input == nil {
		return valueobject.NewValidationError("input cannot be nil")
	}
	return nil
}

// ============================================================================
// Name Tests
// ============================================================================

func TestTransformer_Name_ReturnsTransformerName(t *testing.T) {
	transformer := &MockTransformer{
		name: "UpperCase",
	}

	assert.Equal(t, "UpperCase", transformer.Name())
}

func TestTransformer_Name_ReturnsConsistentValue(t *testing.T) {
	transformer := &MockTransformer{
		name: "LowerCase",
	}

	name1 := transformer.Name()
	name2 := transformer.Name()

	assert.Equal(t, name1, name2)
}

// ============================================================================
// Version Tests
// ============================================================================

func TestTransformer_Version_ReturnsSemanticVersion(t *testing.T) {
	transformer := &MockTransformer{
		version: "1.0.0",
	}

	assert.Equal(t, "1.0.0", transformer.Version())
}

func TestTransformer_Version_DifferentVersions(t *testing.T) {
	tests := []struct {
		name    string
		version string
	}{
		{"Version 1.0.0", "1.0.0"},
		{"Version 2.1.3", "2.1.3"},
		{"Version 0.1.0", "0.1.0"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			transformer := &MockTransformer{version: tt.version}
			assert.Equal(t, tt.version, transformer.Version())
		})
	}
}

// ============================================================================
// Description Tests
// ============================================================================

func TestTransformer_Description_ReturnsHumanReadableString(t *testing.T) {
	transformer := &MockTransformer{}
	desc := transformer.Description()

	assert.NotEmpty(t, desc)
	assert.IsType(t, "", desc)
}

func TestTransformer_Description_ConsistentOutput(t *testing.T) {
	transformer := &MockTransformer{}

	desc1 := transformer.Description()
	desc2 := transformer.Description()

	assert.Equal(t, desc1, desc2)
}

// ============================================================================
// Category Tests
// ============================================================================

func TestTransformer_Category_ReturnsCategoryString(t *testing.T) {
	transformer := &MockTransformer{
		name: "UpperCase",
	}

	category := transformer.Category()

	assert.NotEmpty(t, category)
	assert.IsType(t, "", category)
}

func TestTransformer_Category_VariousCategories(t *testing.T) {
	categories := []string{"string", "numeric", "datetime", "validation", "normalization", "privacy"}

	for _, cat := range categories {
		transformer := &MockTransformer{name: cat}
		assert.Equal(t, "test", transformer.Category())
	}
}

// ============================================================================
// Transform Tests
// ============================================================================

func TestTransformer_Transform_ReturnsTransformedData(t *testing.T) {
	transformer := &MockTransformer{
		result: "HELLO",
	}

	ctx := NewTransformContext()
	output, err := transformer.Transform(ctx, "hello")

	assert.NoError(t, err)
	assert.Equal(t, "HELLO", output)
}

func TestTransformer_Transform_ReturnsErrorOnFailure(t *testing.T) {
	err := valueobject.NewValidationError("invalid input")
	transformer := &MockTransformer{
		err: err,
	}

	ctx := NewTransformContext()
	output, transformErr := transformer.Transform(ctx, "test")

	assert.Error(t, transformErr)
	assert.Nil(t, output)
	assert.Equal(t, err, transformErr)
}

func TestTransformer_Transform_UsesTransformContext(t *testing.T) {
	transformer := &MockTransformer{
		result: "transformed",
	}

	ctx := NewTransformContext()
	ctx.Set("key", "value")

	output, err := transformer.Transform(ctx, "input")

	assert.NoError(t, err)
	assert.Equal(t, "transformed", output)

	// Verify context still has data
	value, exists := ctx.Get("key")
	assert.True(t, exists)
	assert.Equal(t, "value", value)
}

// ============================================================================
// Validate Tests
// ============================================================================

func TestTransformer_Validate_ReturnsNilForValidInput(t *testing.T) {
	transformer := &MockTransformer{}

	err := transformer.Validate("valid input")

	assert.NoError(t, err)
}

func TestTransformer_Validate_ReturnsErrorForInvalidInput(t *testing.T) {
	transformer := &MockTransformer{}

	err := transformer.Validate(nil)

	assert.Error(t, err)
}

func TestTransformer_Validate_CanValidateDifferentTypes(t *testing.T) {
	transformer := &MockTransformer{}

	testCases := []struct {
		input     any
		shouldErr bool
	}{
		{"string", false},
		{123, false},
		{123.45, false},
		{[]string{"a", "b"}, false},
		{nil, true},
	}

	for _, tc := range testCases {
		err := transformer.Validate(tc.input)
		if tc.shouldErr {
			assert.Error(t, err)
		} else {
			assert.NoError(t, err)
		}
	}
}

// ============================================================================
// Interface Compliance Tests
// ============================================================================

func TestTransformer_ImplementsInterface(t *testing.T) {
	var transformer Transformer = &MockTransformer{
		name:    "Test",
		version: "1.0.0",
	}

	require.NotNil(t, transformer)
	assert.NotEmpty(t, transformer.Name())
}

func TestTransformer_AllMethodsAccessible(t *testing.T) {
	transformer := &MockTransformer{
		name:    "TestTransformer",
		version: "1.0.0",
		result:  "output",
	}

	// All methods should be callable
	assert.Equal(t, "TestTransformer", transformer.Name())
	assert.Equal(t, "1.0.0", transformer.Version())
	assert.NotEmpty(t, transformer.Description())
	assert.NotEmpty(t, transformer.Category())

	ctx := NewTransformContext()
	output, err := transformer.Transform(ctx, "input")
	assert.NoError(t, err)
	assert.Equal(t, "output", output)

	validErr := transformer.Validate("input")
	assert.NoError(t, validErr)
}

// ============================================================================
// String Transformer Tests - UpperCase
// ============================================================================

func TestStringTransformer_UpperCase_ConvertsToUppercase(t *testing.T) {
	transformer := NewUpperCaseTransformer()
	ctx := NewTransformContext()

	input := "hello world"
	output, err := transformer.Transform(ctx, input)

	assert.NoError(t, err)
	assert.Equal(t, "HELLO WORLD", output)
}

func TestStringTransformer_UpperCase_HandlesEmptyString(t *testing.T) {
	transformer := NewUpperCaseTransformer()
	ctx := NewTransformContext()

	input := ""
	output, err := transformer.Transform(ctx, input)

	assert.NoError(t, err)
	assert.Equal(t, "", output)
}

func TestStringTransformer_UpperCase_HandlesAlreadyUppercase(t *testing.T) {
	transformer := NewUpperCaseTransformer()
	ctx := NewTransformContext()

	input := "ALREADY UPPERCASE"
	output, err := transformer.Transform(ctx, input)

	assert.NoError(t, err)
	assert.Equal(t, "ALREADY UPPERCASE", output)
}

func TestStringTransformer_UpperCase_ValidatesNonStringInput(t *testing.T) {
	transformer := NewUpperCaseTransformer()

	err := transformer.Validate(123)

	assert.Error(t, err)
	assert.IsType(t, &valueobject.ValidationError{}, err)
}

func TestStringTransformer_UpperCase_ValidatesNilInput(t *testing.T) {
	transformer := NewUpperCaseTransformer()

	err := transformer.Validate(nil)

	assert.Error(t, err)
}

func TestStringTransformer_UpperCase_HasCorrectMetadata(t *testing.T) {
	transformer := NewUpperCaseTransformer()

	assert.Equal(t, "uppercase", transformer.Name())
	assert.Equal(t, "1.0.0", transformer.Version())
	assert.Equal(t, "string", transformer.Category())
	assert.NotEmpty(t, transformer.Description())
}

// ============================================================================
// String Transformer Tests - LowerCase
// ============================================================================

func TestStringTransformer_LowerCase_ConvertsToLowercase(t *testing.T) {
	transformer := NewLowerCaseTransformer()
	ctx := NewTransformContext()

	input := "HELLO WORLD"
	output, err := transformer.Transform(ctx, input)

	assert.NoError(t, err)
	assert.Equal(t, "hello world", output)
}

func TestStringTransformer_LowerCase_HandlesEmptyString(t *testing.T) {
	transformer := NewLowerCaseTransformer()
	ctx := NewTransformContext()

	input := ""
	output, err := transformer.Transform(ctx, input)

	assert.NoError(t, err)
	assert.Equal(t, "", output)
}

func TestStringTransformer_LowerCase_HandlesMixedCase(t *testing.T) {
	transformer := NewLowerCaseTransformer()
	ctx := NewTransformContext()

	input := "HeLLo WoRLd"
	output, err := transformer.Transform(ctx, input)

	assert.NoError(t, err)
	assert.Equal(t, "hello world", output)
}

func TestStringTransformer_LowerCase_ValidatesNonStringInput(t *testing.T) {
	transformer := NewLowerCaseTransformer()

	err := transformer.Validate(456.78)

	assert.Error(t, err)
}

func TestStringTransformer_LowerCase_HasCorrectMetadata(t *testing.T) {
	transformer := NewLowerCaseTransformer()

	assert.Equal(t, "lowercase", transformer.Name())
	assert.Equal(t, "1.0.0", transformer.Version())
	assert.Equal(t, "string", transformer.Category())
	assert.NotEmpty(t, transformer.Description())
}

// ============================================================================
// String Transformer Tests - Trim
// ============================================================================

func TestStringTransformer_Trim_RemovesLeadingWhitespace(t *testing.T) {
	transformer := NewTrimTransformer()
	ctx := NewTransformContext()

	input := "   hello world"
	output, err := transformer.Transform(ctx, input)

	assert.NoError(t, err)
	assert.Equal(t, "hello world", output)
}

func TestStringTransformer_Trim_RemovesTrailingWhitespace(t *testing.T) {
	transformer := NewTrimTransformer()
	ctx := NewTransformContext()

	input := "hello world   "
	output, err := transformer.Transform(ctx, input)

	assert.NoError(t, err)
	assert.Equal(t, "hello world", output)
}

func TestStringTransformer_Trim_RemovesBothSides(t *testing.T) {
	transformer := NewTrimTransformer()
	ctx := NewTransformContext()

	input := "  \t hello world \n  "
	output, err := transformer.Transform(ctx, input)

	assert.NoError(t, err)
	assert.Equal(t, "hello world", output)
}

func TestStringTransformer_Trim_HandlesAlreadyTrimmed(t *testing.T) {
	transformer := NewTrimTransformer()
	ctx := NewTransformContext()

	input := "hello world"
	output, err := transformer.Transform(ctx, input)

	assert.NoError(t, err)
	assert.Equal(t, "hello world", output)
}

func TestStringTransformer_Trim_HandlesEmptyString(t *testing.T) {
	transformer := NewTrimTransformer()
	ctx := NewTransformContext()

	input := ""
	output, err := transformer.Transform(ctx, input)

	assert.NoError(t, err)
	assert.Equal(t, "", output)
}

func TestStringTransformer_Trim_HandlesOnlyWhitespace(t *testing.T) {
	transformer := NewTrimTransformer()
	ctx := NewTransformContext()

	input := "   \t\n   "
	output, err := transformer.Transform(ctx, input)

	assert.NoError(t, err)
	assert.Equal(t, "", output)
}

func TestStringTransformer_Trim_ValidatesStringInput(t *testing.T) {
	transformer := NewTrimTransformer()

	err := transformer.Validate([]byte("test"))

	assert.Error(t, err)
}

func TestStringTransformer_Trim_HasCorrectMetadata(t *testing.T) {
	transformer := NewTrimTransformer()

	assert.Equal(t, "trim", transformer.Name())
	assert.Equal(t, "1.0.0", transformer.Version())
	assert.Equal(t, "string", transformer.Category())
	assert.NotEmpty(t, transformer.Description())
}

// ============================================================================
// String Transformers Integration Tests
// ============================================================================

func TestStringTransformers_CanBeChained(t *testing.T) {
	uppercase := NewUpperCaseTransformer()
	trim := NewTrimTransformer()
	ctx := NewTransformContext()

	// Chain: trim → uppercase
	input := "  hello world  "

	trimmed, err := trim.Transform(ctx, input)
	assert.NoError(t, err)

	uppercased, err := uppercase.Transform(ctx, trimmed.(string))
	assert.NoError(t, err)

	assert.Equal(t, "HELLO WORLD", uppercased)
}

func TestStringTransformers_AllImplementInterface(t *testing.T) {
	transformers := []Transformer{
		NewUpperCaseTransformer(),
		NewLowerCaseTransformer(),
		NewTrimTransformer(),
	}

	for _, transformer := range transformers {
		// Verify all methods are callable
		assert.NotEmpty(t, transformer.Name())
		assert.NotEmpty(t, transformer.Version())
		assert.NotEmpty(t, transformer.Description())
		assert.NotEmpty(t, transformer.Category())

		// All should be in "string" category
		assert.Equal(t, "string", transformer.Category())
	}
}

// ============================================================================
// String Transformer Tests - Replace
// ============================================================================

func TestStringTransformer_Replace_ReplacesOccurrences(t *testing.T) {
	transformer := NewReplaceTransformer("world", "Go")
	ctx := NewTransformContext()

	input := "hello world"
	output, err := transformer.Transform(ctx, input)

	assert.NoError(t, err)
	assert.Equal(t, "hello Go", output)
}

func TestStringTransformer_Replace_ReplacesAllOccurrences(t *testing.T) {
	transformer := NewReplaceTransformer("o", "0")
	ctx := NewTransformContext()

	input := "hello world"
	output, err := transformer.Transform(ctx, input)

	assert.NoError(t, err)
	assert.Equal(t, "hell0 w0rld", output)
}

func TestStringTransformer_Replace_HandlesNoMatches(t *testing.T) {
	transformer := NewReplaceTransformer("xyz", "abc")
	ctx := NewTransformContext()

	input := "hello world"
	output, err := transformer.Transform(ctx, input)

	assert.NoError(t, err)
	assert.Equal(t, "hello world", output)
}

func TestStringTransformer_Replace_HandlesEmptyOldString(t *testing.T) {
	transformer := NewReplaceTransformer("", "x")
	ctx := NewTransformContext()

	input := "hello"
	output, err := transformer.Transform(ctx, input)

	// Empty old string should return unchanged
	assert.NoError(t, err)
	assert.Equal(t, "hello", output)
}

func TestStringTransformer_Replace_ValidatesStringInput(t *testing.T) {
	transformer := NewReplaceTransformer("a", "b")

	err := transformer.Validate(123)

	assert.Error(t, err)
	assert.IsType(t, &valueobject.ValidationError{}, err)
}

func TestStringTransformer_Replace_HasCorrectMetadata(t *testing.T) {
	transformer := NewReplaceTransformer("old", "new")

	assert.Equal(t, "replace", transformer.Name())
	assert.Equal(t, "1.0.0", transformer.Version())
	assert.Equal(t, "string", transformer.Category())
	assert.NotEmpty(t, transformer.Description())
}

// ============================================================================
// String Transformer Tests - Concat
// ============================================================================

func TestStringTransformer_Concat_JoinsTwoStrings(t *testing.T) {
	transformer := NewConcatTransformer(" ")
	ctx := NewTransformContext()

	input := []string{"hello", "world"}
	output, err := transformer.Transform(ctx, input)

	assert.NoError(t, err)
	assert.Equal(t, "hello world", output)
}

func TestStringTransformer_Concat_JoinsMultipleStrings(t *testing.T) {
	transformer := NewConcatTransformer("-")
	ctx := NewTransformContext()

	input := []string{"one", "two", "three", "four"}
	output, err := transformer.Transform(ctx, input)

	assert.NoError(t, err)
	assert.Equal(t, "one-two-three-four", output)
}

func TestStringTransformer_Concat_HandlesEmptyArray(t *testing.T) {
	transformer := NewConcatTransformer(",")
	ctx := NewTransformContext()

	input := []string{}
	output, err := transformer.Transform(ctx, input)

	assert.NoError(t, err)
	assert.Equal(t, "", output)
}

func TestStringTransformer_Concat_HandlesSingleString(t *testing.T) {
	transformer := NewConcatTransformer(",")
	ctx := NewTransformContext()

	input := []string{"only"}
	output, err := transformer.Transform(ctx, input)

	assert.NoError(t, err)
	assert.Equal(t, "only", output)
}

func TestStringTransformer_Concat_ValidatesStringArray(t *testing.T) {
	transformer := NewConcatTransformer(",")

	// Should reject non-string-array inputs
	err := transformer.Validate("not an array")
	assert.Error(t, err)

	err = transformer.Validate([]int{1, 2, 3})
	assert.Error(t, err)

	err = transformer.Validate(nil)
	assert.Error(t, err)
}

func TestStringTransformer_Concat_AcceptsValidArray(t *testing.T) {
	transformer := NewConcatTransformer(",")

	err := transformer.Validate([]string{"a", "b", "c"})
	assert.NoError(t, err)
}

func TestStringTransformer_Concat_HasCorrectMetadata(t *testing.T) {
	transformer := NewConcatTransformer(",")

	assert.Equal(t, "concat", transformer.Name())
	assert.Equal(t, "1.0.0", transformer.Version())
	assert.Equal(t, "string", transformer.Category())
	assert.NotEmpty(t, transformer.Description())
}

// ============================================================================
// String Transformer Tests - Substring
// ============================================================================

func TestStringTransformer_Substring_ExtractsMiddle(t *testing.T) {
	transformer := NewSubstringTransformer(0, 5)
	ctx := NewTransformContext()

	input := "hello world"
	output, err := transformer.Transform(ctx, input)

	assert.NoError(t, err)
	assert.Equal(t, "hello", output)
}

func TestStringTransformer_Substring_ExtractsEnd(t *testing.T) {
	transformer := NewSubstringTransformer(6, 11)
	ctx := NewTransformContext()

	input := "hello world"
	output, err := transformer.Transform(ctx, input)

	assert.NoError(t, err)
	assert.Equal(t, "world", output)
}

func TestStringTransformer_Substring_HandlesBoundaryConditions(t *testing.T) {
	transformer := NewSubstringTransformer(0, 1)
	ctx := NewTransformContext()

	input := "a"
	output, err := transformer.Transform(ctx, input)

	assert.NoError(t, err)
	assert.Equal(t, "a", output)
}

func TestStringTransformer_Substring_HandlesBeyondLength(t *testing.T) {
	transformer := NewSubstringTransformer(0, 100)
	ctx := NewTransformContext()

	input := "hello"
	output, err := transformer.Transform(ctx, input)

	// Should return entire string when end is beyond length
	assert.NoError(t, err)
	assert.Equal(t, "hello", output)
}

func TestStringTransformer_Substring_ValidatesStartEnd(t *testing.T) {
	transformer := NewSubstringTransformer(5, 2)
	ctx := NewTransformContext()

	// Start > end should handle gracefully
	input := "hello world"
	output, err := transformer.Transform(ctx, input)

	// Should return empty string or handle error
	assert.True(t, err != nil || output == "")
}

func TestStringTransformer_Substring_ValidatesStringInput(t *testing.T) {
	transformer := NewSubstringTransformer(0, 5)

	err := transformer.Validate([]byte("test"))
	assert.Error(t, err)
}

func TestStringTransformer_Substring_HasCorrectMetadata(t *testing.T) {
	transformer := NewSubstringTransformer(0, 5)

	assert.Equal(t, "substring", transformer.Name())
	assert.Equal(t, "1.0.0", transformer.Version())
	assert.Equal(t, "string", transformer.Category())
	assert.NotEmpty(t, transformer.Description())
}

// ============================================================================
// String Transformer Tests - Split
// ============================================================================

func TestStringTransformer_Split_SplitsByDelimiter(t *testing.T) {
	transformer := NewSplitTransformer(" ")
	ctx := NewTransformContext()

	input := "hello world test"
	output, err := transformer.Transform(ctx, input)

	assert.NoError(t, err)
	result := output.([]string)
	assert.Equal(t, []string{"hello", "world", "test"}, result)
}

func TestStringTransformer_Split_SplitsByComma(t *testing.T) {
	transformer := NewSplitTransformer(",")
	ctx := NewTransformContext()

	input := "apple,banana,cherry"
	output, err := transformer.Transform(ctx, input)

	assert.NoError(t, err)
	result := output.([]string)
	assert.Equal(t, []string{"apple", "banana", "cherry"}, result)
}

func TestStringTransformer_Split_HandlesNoDelimiter(t *testing.T) {
	transformer := NewSplitTransformer(",")
	ctx := NewTransformContext()

	input := "no delimiter here"
	output, err := transformer.Transform(ctx, input)

	assert.NoError(t, err)
	result := output.([]string)
	assert.Equal(t, []string{"no delimiter here"}, result)
}

func TestStringTransformer_Split_HandlesEmptyString(t *testing.T) {
	transformer := NewSplitTransformer(",")
	ctx := NewTransformContext()

	input := ""
	output, err := transformer.Transform(ctx, input)

	assert.NoError(t, err)
	result := output.([]string)
	assert.Equal(t, []string{""}, result)
}

func TestStringTransformer_Split_ValidatesStringInput(t *testing.T) {
	transformer := NewSplitTransformer(",")

	err := transformer.Validate([]int{1, 2, 3})
	assert.Error(t, err)
}

func TestStringTransformer_Split_HasCorrectMetadata(t *testing.T) {
	transformer := NewSplitTransformer(",")

	assert.Equal(t, "split", transformer.Name())
	assert.Equal(t, "1.0.0", transformer.Version())
	assert.Equal(t, "string", transformer.Category())
	assert.NotEmpty(t, transformer.Description())
}

// ============================================================================
// String Transformers Integration Tests (Extended)
// ============================================================================

func TestStringTransformers_CanChainComplexOperations(t *testing.T) {
	// Chain: trim → uppercase → split
	trim := NewTrimTransformer()
	uppercase := NewUpperCaseTransformer()
	split := NewSplitTransformer(" ")
	ctx := NewTransformContext()

	input := "  hello world test  "

	trimmed, err := trim.Transform(ctx, input)
	assert.NoError(t, err)

	uppercased, err := uppercase.Transform(ctx, trimmed.(string))
	assert.NoError(t, err)

	parts, err := split.Transform(ctx, uppercased.(string))
	assert.NoError(t, err)

	result := parts.([]string)
	assert.Equal(t, []string{"HELLO", "WORLD", "TEST"}, result)
}

func TestStringTransformers_ReplaceAndConcatTogether(t *testing.T) {
	// First transform strings, then concat them
	replace := NewReplaceTransformer(" ", "_")
	ctx := NewTransformContext()

	// Apply replace to multiple strings
	str1, _ := replace.Transform(ctx, "hello world")
	str2, _ := replace.Transform(ctx, "foo bar")

	// Then concat them
	concat := NewConcatTransformer("-")
	result, err := concat.Transform(ctx, []string{str1.(string), str2.(string)})

	assert.NoError(t, err)
	assert.Equal(t, "hello_world-foo_bar", result)
}

func TestStringTransformers_AllNewTransformersImplementInterface(t *testing.T) {
	transformers := []Transformer{
		NewReplaceTransformer("a", "b"),
		NewConcatTransformer(","),
		NewSubstringTransformer(0, 5),
		NewSplitTransformer(","),
	}

	for _, transformer := range transformers {
		// Verify all methods are callable
		assert.NotEmpty(t, transformer.Name())
		assert.NotEmpty(t, transformer.Version())
		assert.NotEmpty(t, transformer.Description())
		assert.Equal(t, "string", transformer.Category())
	}
}

// ============================================================================
// Numeric Transformer Tests - Add
// ============================================================================

func TestNumericTransformer_Add_AddsToInteger(t *testing.T) {
	transformer := NewAddTransformer(5)
	ctx := NewTransformContext()

	output, err := transformer.Transform(ctx, 10)

	assert.NoError(t, err)
	assert.Equal(t, 15.0, output)
}

func TestNumericTransformer_Add_AddsToFloat(t *testing.T) {
	transformer := NewAddTransformer(2.5)
	ctx := NewTransformContext()

	output, err := transformer.Transform(ctx, 7.5)

	assert.NoError(t, err)
	assert.Equal(t, 10.0, output)
}

func TestNumericTransformer_Add_HandlesNegativeNumbers(t *testing.T) {
	transformer := NewAddTransformer(-5)
	ctx := NewTransformContext()

	output, err := transformer.Transform(ctx, 10)

	assert.NoError(t, err)
	assert.Equal(t, 5.0, output)
}

func TestNumericTransformer_Add_HandlesZero(t *testing.T) {
	transformer := NewAddTransformer(0)
	ctx := NewTransformContext()

	output, err := transformer.Transform(ctx, 42)

	assert.NoError(t, err)
	assert.Equal(t, 42.0, output)
}

func TestNumericTransformer_Add_ValidatesNumericInput(t *testing.T) {
	transformer := NewAddTransformer(5)

	err := transformer.Validate("not a number")
	assert.Error(t, err)

	err = transformer.Validate(nil)
	assert.Error(t, err)
}

func TestNumericTransformer_Add_HasCorrectMetadata(t *testing.T) {
	transformer := NewAddTransformer(5)

	assert.Equal(t, "add", transformer.Name())
	assert.Equal(t, "1.0.0", transformer.Version())
	assert.Equal(t, "numeric", transformer.Category())
	assert.NotEmpty(t, transformer.Description())
}

// ============================================================================
// Numeric Transformer Tests - Subtract
// ============================================================================

func TestNumericTransformer_Subtract_SubtractsFromInteger(t *testing.T) {
	transformer := NewSubtractTransformer(3)
	ctx := NewTransformContext()

	output, err := transformer.Transform(ctx, 10)

	assert.NoError(t, err)
	assert.Equal(t, 7.0, output)
}

func TestNumericTransformer_Subtract_SubtractsFromFloat(t *testing.T) {
	transformer := NewSubtractTransformer(1.5)
	ctx := NewTransformContext()

	output, err := transformer.Transform(ctx, 5.5)

	assert.NoError(t, err)
	assert.Equal(t, 4.0, output)
}

func TestNumericTransformer_Subtract_HandlesNegativeSubtraction(t *testing.T) {
	transformer := NewSubtractTransformer(-5)
	ctx := NewTransformContext()

	output, err := transformer.Transform(ctx, 10)

	// 10 - (-5) = 15
	assert.NoError(t, err)
	assert.Equal(t, 15.0, output)
}

func TestNumericTransformer_Subtract_ProducesNegativeResult(t *testing.T) {
	transformer := NewSubtractTransformer(20)
	ctx := NewTransformContext()

	output, err := transformer.Transform(ctx, 5)

	assert.NoError(t, err)
	assert.Equal(t, -15.0, output)
}

func TestNumericTransformer_Subtract_ValidatesNumericInput(t *testing.T) {
	transformer := NewSubtractTransformer(3)

	err := transformer.Validate([]int{1, 2, 3})
	assert.Error(t, err)
}

func TestNumericTransformer_Subtract_HasCorrectMetadata(t *testing.T) {
	transformer := NewSubtractTransformer(3)

	assert.Equal(t, "subtract", transformer.Name())
	assert.Equal(t, "1.0.0", transformer.Version())
	assert.Equal(t, "numeric", transformer.Category())
	assert.NotEmpty(t, transformer.Description())
}

// ============================================================================
// Numeric Transformer Tests - Multiply
// ============================================================================

func TestNumericTransformer_Multiply_MultipliesIntegers(t *testing.T) {
	transformer := NewMultiplyTransformer(4)
	ctx := NewTransformContext()

	output, err := transformer.Transform(ctx, 7)

	assert.NoError(t, err)
	assert.Equal(t, 28.0, output)
}

func TestNumericTransformer_Multiply_MultipliesFloats(t *testing.T) {
	transformer := NewMultiplyTransformer(2.5)
	ctx := NewTransformContext()

	output, err := transformer.Transform(ctx, 4.0)

	assert.NoError(t, err)
	assert.Equal(t, 10.0, output)
}

func TestNumericTransformer_Multiply_HandlesZero(t *testing.T) {
	transformer := NewMultiplyTransformer(0)
	ctx := NewTransformContext()

	output, err := transformer.Transform(ctx, 999)

	assert.NoError(t, err)
	assert.Equal(t, 0.0, output)
}

func TestNumericTransformer_Multiply_HandlesNegatives(t *testing.T) {
	transformer := NewMultiplyTransformer(-3)
	ctx := NewTransformContext()

	output, err := transformer.Transform(ctx, 5)

	assert.NoError(t, err)
	assert.Equal(t, -15.0, output)
}

func TestNumericTransformer_Multiply_ValidatesNumericInput(t *testing.T) {
	transformer := NewMultiplyTransformer(2)

	err := transformer.Validate("5")
	assert.Error(t, err)
}

func TestNumericTransformer_Multiply_HasCorrectMetadata(t *testing.T) {
	transformer := NewMultiplyTransformer(2)

	assert.Equal(t, "multiply", transformer.Name())
	assert.Equal(t, "1.0.0", transformer.Version())
	assert.Equal(t, "numeric", transformer.Category())
	assert.NotEmpty(t, transformer.Description())
}

// ============================================================================
// Numeric Transformer Tests - Divide
// ============================================================================

func TestNumericTransformer_Divide_DividesIntegers(t *testing.T) {
	transformer := NewDivideTransformer(2)
	ctx := NewTransformContext()

	output, err := transformer.Transform(ctx, 10)

	assert.NoError(t, err)
	assert.Equal(t, 5.0, output)
}

func TestNumericTransformer_Divide_DividesFloats(t *testing.T) {
	transformer := NewDivideTransformer(4.0)
	ctx := NewTransformContext()

	output, err := transformer.Transform(ctx, 8.0)

	assert.NoError(t, err)
	assert.Equal(t, 2.0, output)
}

func TestNumericTransformer_Divide_ProducesDecimal(t *testing.T) {
	transformer := NewDivideTransformer(3)
	ctx := NewTransformContext()

	output, err := transformer.Transform(ctx, 10)

	assert.NoError(t, err)
	assert.InDelta(t, 3.333333, output.(float64), 0.001)
}

func TestNumericTransformer_Divide_ByZeroReturnsError(t *testing.T) {
	transformer := NewDivideTransformer(0)
	ctx := NewTransformContext()

	_, err := transformer.Transform(ctx, 10)

	assert.Error(t, err)
	assert.IsType(t, &valueobject.ValidationError{}, err)
}

func TestNumericTransformer_Divide_ValidatesNumericInput(t *testing.T) {
	transformer := NewDivideTransformer(2)

	err := transformer.Validate(map[string]int{"value": 5})
	assert.Error(t, err)
}

func TestNumericTransformer_Divide_HasCorrectMetadata(t *testing.T) {
	transformer := NewDivideTransformer(2)

	assert.Equal(t, "divide", transformer.Name())
	assert.Equal(t, "1.0.0", transformer.Version())
	assert.Equal(t, "numeric", transformer.Category())
	assert.NotEmpty(t, transformer.Description())
}

// ============================================================================
// Numeric Transformer Tests - Round
// ============================================================================

func TestNumericTransformer_Round_RoundsToTwoDecimals(t *testing.T) {
	transformer := NewRoundTransformer(2)
	ctx := NewTransformContext()

	output, err := transformer.Transform(ctx, 3.14159)

	assert.NoError(t, err)
	assert.Equal(t, 3.14, output)
}

func TestNumericTransformer_Round_RoundsToZeroDecimals(t *testing.T) {
	transformer := NewRoundTransformer(0)
	ctx := NewTransformContext()

	output, err := transformer.Transform(ctx, 3.7)

	assert.NoError(t, err)
	assert.Equal(t, 4.0, output)
}

func TestNumericTransformer_Round_RoundsDown(t *testing.T) {
	transformer := NewRoundTransformer(1)
	ctx := NewTransformContext()

	output, err := transformer.Transform(ctx, 3.14)

	assert.NoError(t, err)
	assert.Equal(t, 3.1, output)
}

func TestNumericTransformer_Round_RoundsNegativeNumbers(t *testing.T) {
	transformer := NewRoundTransformer(2)
	ctx := NewTransformContext()

	output, err := transformer.Transform(ctx, -2.456)

	assert.NoError(t, err)
	assert.Equal(t, -2.46, output)
}

func TestNumericTransformer_Round_HandlesManyDecimals(t *testing.T) {
	transformer := NewRoundTransformer(5)
	ctx := NewTransformContext()

	output, err := transformer.Transform(ctx, 1.123456789)

	assert.NoError(t, err)
	assert.Equal(t, 1.12346, output)
}

func TestNumericTransformer_Round_ValidatesNumericInput(t *testing.T) {
	transformer := NewRoundTransformer(2)

	err := transformer.Validate("3.14")
	assert.Error(t, err)
}

func TestNumericTransformer_Round_HasCorrectMetadata(t *testing.T) {
	transformer := NewRoundTransformer(2)

	assert.Equal(t, "round", transformer.Name())
	assert.Equal(t, "1.0.0", transformer.Version())
	assert.Equal(t, "numeric", transformer.Category())
	assert.NotEmpty(t, transformer.Description())
}

// ============================================================================
// Numeric Transformers Integration Tests
// ============================================================================

func TestNumericTransformers_CanChainOperations(t *testing.T) {
	// Chain: multiply → subtract → divide
	multiply := NewMultiplyTransformer(2)
	subtract := NewSubtractTransformer(5)
	divide := NewDivideTransformer(3)
	ctx := NewTransformContext()

	// Start with 10
	// 10 * 2 = 20
	result1, err := multiply.Transform(ctx, 10)
	assert.NoError(t, err)

	// 20 - 5 = 15
	result2, err := subtract.Transform(ctx, result1)
	assert.NoError(t, err)

	// 15 / 3 = 5
	result3, err := divide.Transform(ctx, result2)
	assert.NoError(t, err)

	assert.Equal(t, 5.0, result3)
}

func TestNumericTransformers_RoundingAfterDivision(t *testing.T) {
	divide := NewDivideTransformer(3)
	round := NewRoundTransformer(2)
	ctx := NewTransformContext()

	// 10 / 3 = 3.333...
	result1, err := divide.Transform(ctx, 10)
	assert.NoError(t, err)

	// Round to 2 decimals = 3.33
	result2, err := round.Transform(ctx, result1)
	assert.NoError(t, err)

	assert.Equal(t, 3.33, result2)
}

func TestNumericTransformers_AllImplementInterface(t *testing.T) {
	transformers := []Transformer{
		NewAddTransformer(5),
		NewSubtractTransformer(3),
		NewMultiplyTransformer(2),
		NewDivideTransformer(2),
		NewRoundTransformer(2),
	}

	for _, transformer := range transformers {
		// Verify all methods are callable
		assert.NotEmpty(t, transformer.Name())
		assert.NotEmpty(t, transformer.Version())
		assert.NotEmpty(t, transformer.Description())
		assert.Equal(t, "numeric", transformer.Category())
	}
}

func TestNumericTransformers_AcceptBothIntAndFloat(t *testing.T) {
	add := NewAddTransformer(5)
	ctx := NewTransformContext()

	// Test with int
	result1, err := add.Transform(ctx, 10)
	assert.NoError(t, err)
	assert.Equal(t, 15.0, result1)

	// Test with float
	result2, err := add.Transform(ctx, 10.5)
	assert.NoError(t, err)
	assert.Equal(t, 15.5, result2)
}

// ============================================================================
// Datetime Transformer Tests - Format
// ============================================================================

func TestDatetimeTransformer_Format_FormatsToLayout(t *testing.T) {
	transformer := NewFormatTransformer("2006-01-02")
	ctx := NewTransformContext()

	date := parseTime(t, "2024-01-15T10:30:00Z")
	output, err := transformer.Transform(ctx, date)

	assert.NoError(t, err)
	assert.Equal(t, "2024-01-15", output)
}

func TestDatetimeTransformer_Format_FormatsWithTime(t *testing.T) {
	transformer := NewFormatTransformer("2006-01-02 15:04:05")
	ctx := NewTransformContext()

	date := parseTime(t, "2024-01-15T10:30:45Z")
	output, err := transformer.Transform(ctx, date)

	assert.NoError(t, err)
	assert.Equal(t, "2024-01-15 10:30:45", output)
}

func TestDatetimeTransformer_Format_HandlesRFC3339(t *testing.T) {
	transformer := NewFormatTransformer("RFC3339")
	ctx := NewTransformContext()

	date := parseTime(t, "2024-01-15T10:30:00Z")
	output, err := transformer.Transform(ctx, date)

	assert.NoError(t, err)
	assert.NotEmpty(t, output)
}

func TestDatetimeTransformer_Format_ValidatesTimeInput(t *testing.T) {
	transformer := NewFormatTransformer("2006-01-02")

	err := transformer.Validate("not a time")
	assert.Error(t, err)
}

func TestDatetimeTransformer_Format_HasCorrectMetadata(t *testing.T) {
	transformer := NewFormatTransformer("2006-01-02")

	assert.Equal(t, "format", transformer.Name())
	assert.Equal(t, "1.0.0", transformer.Version())
	assert.Equal(t, "datetime", transformer.Category())
	assert.NotEmpty(t, transformer.Description())
}

// ============================================================================
// Datetime Transformer Tests - Parse
// ============================================================================

func TestDatetimeTransformer_Parse_ParsesDateString(t *testing.T) {
	transformer := NewParseTransformer("2006-01-02")
	ctx := NewTransformContext()

	output, err := transformer.Transform(ctx, "2024-01-15")

	assert.NoError(t, err)
	_, ok := output.(time.Time)
	assert.True(t, ok)
}

func TestDatetimeTransformer_Parse_ParsesDateTimeString(t *testing.T) {
	transformer := NewParseTransformer("2006-01-02 15:04:05")
	ctx := NewTransformContext()

	output, err := transformer.Transform(ctx, "2024-01-15 10:30:45")

	assert.NoError(t, err)
	assert.NotNil(t, output)
}

func TestDatetimeTransformer_Parse_HandlesInvalidFormat(t *testing.T) {
	transformer := NewParseTransformer("2006-01-02")
	ctx := NewTransformContext()

	_, err := transformer.Transform(ctx, "invalid-date")

	assert.Error(t, err)
}

func TestDatetimeTransformer_Parse_ValidatesStringInput(t *testing.T) {
	transformer := NewParseTransformer("2006-01-02")

	err := transformer.Validate(123)
	assert.Error(t, err)
}

func TestDatetimeTransformer_Parse_HasCorrectMetadata(t *testing.T) {
	transformer := NewParseTransformer("2006-01-02")

	assert.Equal(t, "parse", transformer.Name())
	assert.Equal(t, "1.0.0", transformer.Version())
	assert.Equal(t, "datetime", transformer.Category())
	assert.NotEmpty(t, transformer.Description())
}

// ============================================================================
// Datetime Transformer Tests - AddDuration
// ============================================================================

func TestDatetimeTransformer_AddDuration_AddsHours(t *testing.T) {
	transformer := NewAddDurationTransformer("2h")
	ctx := NewTransformContext()

	date := parseTime(t, "2024-01-15T10:00:00Z")
	output, err := transformer.Transform(ctx, date)

	assert.NoError(t, err)
	_, ok := output.(time.Time)
	assert.True(t, ok)
}

func TestDatetimeTransformer_AddDuration_AddsDays(t *testing.T) {
	transformer := NewAddDurationTransformer("24h")
	ctx := NewTransformContext()

	date := parseTime(t, "2024-01-15T10:00:00Z")
	output, err := transformer.Transform(ctx, date)

	assert.NoError(t, err)
	assert.NotNil(t, output)
}

func TestDatetimeTransformer_AddDuration_AddsMinutes(t *testing.T) {
	transformer := NewAddDurationTransformer("30m")
	ctx := NewTransformContext()

	date := parseTime(t, "2024-01-15T10:00:00Z")
	output, err := transformer.Transform(ctx, date)

	assert.NoError(t, err)
	assert.NotNil(t, output)
}

func TestDatetimeTransformer_AddDuration_ValidatesTimeInput(t *testing.T) {
	transformer := NewAddDurationTransformer("2h")

	err := transformer.Validate("not a time")
	assert.Error(t, err)
}

func TestDatetimeTransformer_AddDuration_ValidatesInvalidDuration(t *testing.T) {
	transformer := NewAddDurationTransformer("invalid")
	ctx := NewTransformContext()

	date := parseTime(t, "2024-01-15T10:00:00Z")
	output, err := transformer.Transform(ctx, date)

	// Invalid duration string parses to 0, so it just returns the original time
	assert.NoError(t, err)
	assert.Equal(t, date, output)
}

func TestDatetimeTransformer_AddDuration_HasCorrectMetadata(t *testing.T) {
	transformer := NewAddDurationTransformer("2h")

	assert.Equal(t, "add_duration", transformer.Name())
	assert.Equal(t, "1.0.0", transformer.Version())
	assert.Equal(t, "datetime", transformer.Category())
	assert.NotEmpty(t, transformer.Description())
}

// ============================================================================
// Datetime Transformer Tests - SubtractDuration
// ============================================================================

func TestDatetimeTransformer_SubtractDuration_SubtractsHours(t *testing.T) {
	transformer := NewSubtractDurationTransformer("2h")
	ctx := NewTransformContext()

	date := parseTime(t, "2024-01-15T10:00:00Z")
	output, err := transformer.Transform(ctx, date)

	assert.NoError(t, err)
	assert.NotNil(t, output)
}

func TestDatetimeTransformer_SubtractDuration_SubtractsDays(t *testing.T) {
	transformer := NewSubtractDurationTransformer("48h")
	ctx := NewTransformContext()

	date := parseTime(t, "2024-01-15T10:00:00Z")
	output, err := transformer.Transform(ctx, date)

	assert.NoError(t, err)
	assert.NotNil(t, output)
}

func TestDatetimeTransformer_SubtractDuration_ValidatesTimeInput(t *testing.T) {
	transformer := NewSubtractDurationTransformer("1h")

	err := transformer.Validate([]int{1, 2, 3})
	assert.Error(t, err)
}

func TestDatetimeTransformer_SubtractDuration_HasCorrectMetadata(t *testing.T) {
	transformer := NewSubtractDurationTransformer("1h")

	assert.Equal(t, "subtract_duration", transformer.Name())
	assert.Equal(t, "1.0.0", transformer.Version())
	assert.Equal(t, "datetime", transformer.Category())
	assert.NotEmpty(t, transformer.Description())
}

// ============================================================================
// Datetime Transformer Tests - DaysBetween
// ============================================================================

func TestDatetimeTransformer_DaysBetween_CalculatesDifference(t *testing.T) {
	transformer := NewDaysBetweenTransformer(parseTime(t, "2024-01-10T00:00:00Z"))
	ctx := NewTransformContext()

	date := parseTime(t, "2024-01-20T00:00:00Z")
	output, err := transformer.Transform(ctx, date)

	assert.NoError(t, err)
	assert.Equal(t, float64(10), output)
}

func TestDatetimeTransformer_DaysBetween_HandlesSameDates(t *testing.T) {
	targetDate := parseTime(t, "2024-01-15T00:00:00Z")
	transformer := NewDaysBetweenTransformer(targetDate)
	ctx := NewTransformContext()

	output, err := transformer.Transform(ctx, targetDate)

	assert.NoError(t, err)
	assert.Equal(t, float64(0), output)
}

func TestDatetimeTransformer_DaysBetween_HandlesNegativeDifference(t *testing.T) {
	transformer := NewDaysBetweenTransformer(parseTime(t, "2024-01-20T00:00:00Z"))
	ctx := NewTransformContext()

	date := parseTime(t, "2024-01-10T00:00:00Z")
	output, err := transformer.Transform(ctx, date)

	assert.NoError(t, err)
	// Should be negative (before reference date)
	assert.True(t, output.(float64) < 0)
}

func TestDatetimeTransformer_DaysBetween_ValidatesTimeInput(t *testing.T) {
	transformer := NewDaysBetweenTransformer(parseTime(t, "2024-01-15T00:00:00Z"))

	err := transformer.Validate("2024-01-15")
	assert.Error(t, err)
}

func TestDatetimeTransformer_DaysBetween_HasCorrectMetadata(t *testing.T) {
	transformer := NewDaysBetweenTransformer(parseTime(t, "2024-01-15T00:00:00Z"))

	assert.Equal(t, "days_between", transformer.Name())
	assert.Equal(t, "1.0.0", transformer.Version())
	assert.Equal(t, "datetime", transformer.Category())
	assert.NotEmpty(t, transformer.Description())
}

// ============================================================================
// Datetime Transformers Integration Tests
// ============================================================================

func TestDatetimeTransformers_CanChainOperations(t *testing.T) {
	// Chain: parse → add_duration → format
	parse := NewParseTransformer("2006-01-02")
	addDuration := NewAddDurationTransformer("24h")
	format := NewFormatTransformer("2006-01-02")
	ctx := NewTransformContext()

	// Parse "2024-01-15"
	parsed, err := parse.Transform(ctx, "2024-01-15")
	assert.NoError(t, err)

	// Add 24 hours
	added, err := addDuration.Transform(ctx, parsed)
	assert.NoError(t, err)

	// Format back to "2006-01-02"
	formatted, err := format.Transform(ctx, added)
	assert.NoError(t, err)

	assert.NotEmpty(t, formatted)
}

func TestDatetimeTransformers_AllImplementInterface(t *testing.T) {
	transformers := []Transformer{
		NewFormatTransformer("2006-01-02"),
		NewParseTransformer("2006-01-02"),
		NewAddDurationTransformer("1h"),
		NewSubtractDurationTransformer("1h"),
		NewDaysBetweenTransformer(parseTime(t, "2024-01-15T00:00:00Z")),
	}

	for _, transformer := range transformers {
		// Verify all methods are callable
		assert.NotEmpty(t, transformer.Name())
		assert.NotEmpty(t, transformer.Version())
		assert.NotEmpty(t, transformer.Description())
		assert.Equal(t, "datetime", transformer.Category())
	}
}

// ============================================================================
// Helper function for datetime tests
// ============================================================================

func parseTime(t *testing.T, timeStr string) any {
	// Parse RFC3339 format
	tm, err := time.Parse(time.RFC3339, timeStr)
	if err != nil {
		t.Fatalf("failed to parse time: %v", err)
	}
	return tm
}

// ============================================================================
// Validation Transformer Tests - ValidateEmail
// ============================================================================

func TestValidationTransformer_ValidateEmail_AcceptsValidEmail(t *testing.T) {
	transformer := NewValidateEmailTransformer()
	ctx := NewTransformContext()

	output, err := transformer.Transform(ctx, "user@example.com")

	assert.NoError(t, err)
	assert.Equal(t, true, output)
}

func TestValidationTransformer_ValidateEmail_AcceptsMultipleDots(t *testing.T) {
	transformer := NewValidateEmailTransformer()
	ctx := NewTransformContext()

	output, err := transformer.Transform(ctx, "user.name@example.co.uk")

	assert.NoError(t, err)
	assert.Equal(t, true, output)
}

func TestValidationTransformer_ValidateEmail_RejectsMissingAt(t *testing.T) {
	transformer := NewValidateEmailTransformer()
	ctx := NewTransformContext()

	output, err := transformer.Transform(ctx, "userexample.com")

	assert.NoError(t, err)
	assert.Equal(t, false, output)
}

func TestValidationTransformer_ValidateEmail_RejectsMissingDomain(t *testing.T) {
	transformer := NewValidateEmailTransformer()
	ctx := NewTransformContext()

	output, err := transformer.Transform(ctx, "user@")

	assert.NoError(t, err)
	assert.Equal(t, false, output)
}

func TestValidationTransformer_ValidateEmail_RejectsMissingLocalPart(t *testing.T) {
	transformer := NewValidateEmailTransformer()
	ctx := NewTransformContext()

	output, err := transformer.Transform(ctx, "@example.com")

	assert.NoError(t, err)
	assert.Equal(t, false, output)
}

func TestValidationTransformer_ValidateEmail_RejectsNoTLD(t *testing.T) {
	transformer := NewValidateEmailTransformer()
	ctx := NewTransformContext()

	output, err := transformer.Transform(ctx, "user@domain")

	assert.NoError(t, err)
	assert.Equal(t, false, output)
}

func TestValidationTransformer_ValidateEmail_ValidatesStringInput(t *testing.T) {
	transformer := NewValidateEmailTransformer()

	err := transformer.Validate(123)
	assert.Error(t, err)
}

func TestValidationTransformer_ValidateEmail_HasCorrectMetadata(t *testing.T) {
	transformer := NewValidateEmailTransformer()

	assert.Equal(t, "validate_email", transformer.Name())
	assert.Equal(t, "1.0.0", transformer.Version())
	assert.Equal(t, "validation", transformer.Category())
	assert.NotEmpty(t, transformer.Description())
}

// ============================================================================
// Validation Transformer Tests - ValidateURL
// ============================================================================

func TestValidationTransformer_ValidateURL_AcceptsValidURL(t *testing.T) {
	transformer := NewValidateURLTransformer()
	ctx := NewTransformContext()

	output, err := transformer.Transform(ctx, "https://example.com")

	assert.NoError(t, err)
	assert.Equal(t, true, output)
}

func TestValidationTransformer_ValidateURL_AcceptsHTTP(t *testing.T) {
	transformer := NewValidateURLTransformer()
	ctx := NewTransformContext()

	output, err := transformer.Transform(ctx, "http://example.com")

	assert.NoError(t, err)
	assert.Equal(t, true, output)
}

func TestValidationTransformer_ValidateURL_AcceptsPath(t *testing.T) {
	transformer := NewValidateURLTransformer()
	ctx := NewTransformContext()

	output, err := transformer.Transform(ctx, "https://example.com/path/to/resource")

	assert.NoError(t, err)
	assert.Equal(t, true, output)
}

func TestValidationTransformer_ValidateURL_AcceptsQuery(t *testing.T) {
	transformer := NewValidateURLTransformer()
	ctx := NewTransformContext()

	output, err := transformer.Transform(ctx, "https://example.com?key=value")

	assert.NoError(t, err)
	assert.Equal(t, true, output)
}

func TestValidationTransformer_ValidateURL_RejectsMissingScheme(t *testing.T) {
	transformer := NewValidateURLTransformer()
	ctx := NewTransformContext()

	output, err := transformer.Transform(ctx, "example.com")

	assert.NoError(t, err)
	assert.Equal(t, false, output)
}

func TestValidationTransformer_ValidateURL_RejectsInvalidScheme(t *testing.T) {
	transformer := NewValidateURLTransformer()
	ctx := NewTransformContext()

	output, err := transformer.Transform(ctx, "ftp://example.com")

	assert.NoError(t, err)
	assert.Equal(t, false, output)
}

func TestValidationTransformer_ValidateURL_ValidatesStringInput(t *testing.T) {
	transformer := NewValidateURLTransformer()

	err := transformer.Validate([]byte("https://example.com"))
	assert.Error(t, err)
}

func TestValidationTransformer_ValidateURL_HasCorrectMetadata(t *testing.T) {
	transformer := NewValidateURLTransformer()

	assert.Equal(t, "validate_url", transformer.Name())
	assert.Equal(t, "1.0.0", transformer.Version())
	assert.Equal(t, "validation", transformer.Category())
	assert.NotEmpty(t, transformer.Description())
}

// ============================================================================
// Validation Transformer Tests - ValidatePhone
// ============================================================================

func TestValidationTransformer_ValidatePhone_AcceptsUSFormat(t *testing.T) {
	transformer := NewValidatePhoneTransformer()
	ctx := NewTransformContext()

	output, err := transformer.Transform(ctx, "555-123-4567")

	assert.NoError(t, err)
	assert.Equal(t, true, output)
}

func TestValidationTransformer_ValidatePhone_AcceptsNoFormat(t *testing.T) {
	transformer := NewValidatePhoneTransformer()
	ctx := NewTransformContext()

	output, err := transformer.Transform(ctx, "5551234567")

	assert.NoError(t, err)
	assert.Equal(t, true, output)
}

func TestValidationTransformer_ValidatePhone_AcceptsParentheses(t *testing.T) {
	transformer := NewValidatePhoneTransformer()
	ctx := NewTransformContext()

	output, err := transformer.Transform(ctx, "(555) 123-4567")

	assert.NoError(t, err)
	assert.Equal(t, true, output)
}

func TestValidationTransformer_ValidatePhone_AcceptsPlus(t *testing.T) {
	transformer := NewValidatePhoneTransformer()
	ctx := NewTransformContext()

	output, err := transformer.Transform(ctx, "+1-555-123-4567")

	assert.NoError(t, err)
	assert.Equal(t, true, output)
}

func TestValidationTransformer_ValidatePhone_RejectsTooShort(t *testing.T) {
	transformer := NewValidatePhoneTransformer()
	ctx := NewTransformContext()

	output, err := transformer.Transform(ctx, "123")

	assert.NoError(t, err)
	assert.Equal(t, false, output)
}

func TestValidationTransformer_ValidatePhone_RejectsTooLong(t *testing.T) {
	transformer := NewValidatePhoneTransformer()
	ctx := NewTransformContext()

	output, err := transformer.Transform(ctx, "123456789012345678901")

	assert.NoError(t, err)
	assert.Equal(t, false, output)
}

func TestValidationTransformer_ValidatePhone_ValidatesStringInput(t *testing.T) {
	transformer := NewValidatePhoneTransformer()

	err := transformer.Validate(5551234567)
	assert.Error(t, err)
}

func TestValidationTransformer_ValidatePhone_HasCorrectMetadata(t *testing.T) {
	transformer := NewValidatePhoneTransformer()

	assert.Equal(t, "validate_phone", transformer.Name())
	assert.Equal(t, "1.0.0", transformer.Version())
	assert.Equal(t, "validation", transformer.Category())
	assert.NotEmpty(t, transformer.Description())
}

// ============================================================================
// Validation Transformer Tests - ValidateIP
// ============================================================================

func TestValidationTransformer_ValidateIP_AcceptsValidIPv4(t *testing.T) {
	transformer := NewValidateIPTransformer()
	ctx := NewTransformContext()

	output, err := transformer.Transform(ctx, "192.168.1.1")

	assert.NoError(t, err)
	assert.Equal(t, true, output)
}

func TestValidationTransformer_ValidateIP_AcceptsValidIPv6(t *testing.T) {
	transformer := NewValidateIPTransformer()
	ctx := NewTransformContext()

	output, err := transformer.Transform(ctx, "2001:0db8:85a3:0000:0000:8a2e:0370:7334")

	assert.NoError(t, err)
	assert.Equal(t, true, output)
}

func TestValidationTransformer_ValidateIP_AcceptsIPv6Compact(t *testing.T) {
	transformer := NewValidateIPTransformer()
	ctx := NewTransformContext()

	output, err := transformer.Transform(ctx, "::1")

	assert.NoError(t, err)
	assert.Equal(t, true, output)
}

func TestValidationTransformer_ValidateIP_AcceptsLoopback(t *testing.T) {
	transformer := NewValidateIPTransformer()
	ctx := NewTransformContext()

	output, err := transformer.Transform(ctx, "127.0.0.1")

	assert.NoError(t, err)
	assert.Equal(t, true, output)
}

func TestValidationTransformer_ValidateIP_RejectsInvalidIPv4(t *testing.T) {
	transformer := NewValidateIPTransformer()
	ctx := NewTransformContext()

	output, err := transformer.Transform(ctx, "256.256.256.256")

	assert.NoError(t, err)
	assert.Equal(t, false, output)
}

func TestValidationTransformer_ValidateIP_RejectsHostname(t *testing.T) {
	transformer := NewValidateIPTransformer()
	ctx := NewTransformContext()

	output, err := transformer.Transform(ctx, "example.com")

	assert.NoError(t, err)
	assert.Equal(t, false, output)
}

func TestValidationTransformer_ValidateIP_ValidatesStringInput(t *testing.T) {
	transformer := NewValidateIPTransformer()

	err := transformer.Validate(192168)
	assert.Error(t, err)
}

func TestValidationTransformer_ValidateIP_HasCorrectMetadata(t *testing.T) {
	transformer := NewValidateIPTransformer()

	assert.Equal(t, "validate_ip", transformer.Name())
	assert.Equal(t, "1.0.0", transformer.Version())
	assert.Equal(t, "validation", transformer.Category())
	assert.NotEmpty(t, transformer.Description())
}

// ============================================================================
// Validation Transformers Integration Tests
// ============================================================================

func TestValidationTransformers_AllImplementInterface(t *testing.T) {
	transformers := []Transformer{
		NewValidateEmailTransformer(),
		NewValidateURLTransformer(),
		NewValidatePhoneTransformer(),
		NewValidateIPTransformer(),
	}

	for _, transformer := range transformers {
		// Verify all methods are callable
		assert.NotEmpty(t, transformer.Name())
		assert.NotEmpty(t, transformer.Version())
		assert.NotEmpty(t, transformer.Description())
		assert.Equal(t, "validation", transformer.Category())
	}
}

func TestValidationTransformers_ReturnsBoolean(t *testing.T) {
	transformers := []Transformer{
		NewValidateEmailTransformer(),
		NewValidateURLTransformer(),
		NewValidatePhoneTransformer(),
		NewValidateIPTransformer(),
	}

	ctx := NewTransformContext()

	for _, transformer := range transformers {
		output, err := transformer.Transform(ctx, "test")
		assert.NoError(t, err)

		// All validation transformers return bool
		_, ok := output.(bool)
		assert.True(t, ok)
	}
}

// ============================================================================
// Normalization Transformer Tests
// ============================================================================

func TestNormalizationTransformer_NormalizePhone_RemovesFormatting(t *testing.T) {
	transformer := NewNormalizePhoneTransformer()
	ctx := NewTransformContext()

	tests := []struct {
		input    string
		expected string
	}{
		{"(555) 123-4567", "5551234567"},
		{"555-123-4567", "5551234567"},
		{"555.123.4567", "5551234567"},
		{"555 123 4567", "5551234567"},
		{"+1 (555) 123-4567", "+15551234567"},
		{"1-555-123-4567", "+15551234567"},
	}

	for _, test := range tests {
		output, err := transformer.Transform(ctx, test.input)
		assert.NoError(t, err)
		assert.Equal(t, test.expected, output)
	}
}

func TestNormalizationTransformer_NormalizePhone_HandlesInvalidInput(t *testing.T) {
	transformer := NewNormalizePhoneTransformer()
	ctx := NewTransformContext()

	output, err := transformer.Transform(ctx, "invalid")
	assert.NoError(t, err)
	assert.Equal(t, "invalid", output)
}

func TestNormalizationTransformer_NormalizePhone_ValidatesStringInput(t *testing.T) {
	transformer := NewNormalizePhoneTransformer()
	ctx := NewTransformContext()

	output, err := transformer.Transform(ctx, 1234567890)
	assert.Error(t, err)
	assert.Nil(t, output)
}

func TestNormalizationTransformer_NormalizePhone_HasCorrectMetadata(t *testing.T) {
	transformer := NewNormalizePhoneTransformer()

	assert.Equal(t, "normalize_phone", transformer.Name())
	assert.Equal(t, "1.0.0", transformer.Version())
	assert.Equal(t, "Normalizes phone number by removing formatting", transformer.Description())
	assert.Equal(t, "normalization", transformer.Category())
}

func TestNormalizationTransformer_NormalizeEmail_LowercasesDomain(t *testing.T) {
	transformer := NewNormalizeEmailTransformer()
	ctx := NewTransformContext()

	tests := []struct {
		input    string
		expected string
	}{
		{"user@EXAMPLE.COM", "user@example.com"},
		{"User.Name@DOMAIN.CO.UK", "user.name@domain.co.uk"},
		{"test@GMAIL.COM", "test@gmail.com"},
	}

	for _, test := range tests {
		output, err := transformer.Transform(ctx, test.input)
		assert.NoError(t, err)
		assert.Equal(t, test.expected, output)
	}
}

func TestNormalizationTransformer_NormalizeEmail_RemovesDotsFromGmail(t *testing.T) {
	transformer := NewNormalizeEmailTransformer()
	ctx := NewTransformContext()

	tests := []struct {
		input    string
		expected string
	}{
		{"test.email@gmail.com", "testemail@gmail.com"},
		{"user.name+tag@gmail.com", "username@gmail.com"},
		{"a.b.c@gmail.com", "abc@gmail.com"},
	}

	for _, test := range tests {
		output, err := transformer.Transform(ctx, test.input)
		assert.NoError(t, err)
		assert.Equal(t, test.expected, output)
	}
}

func TestNormalizationTransformer_NormalizeEmail_HandlesInvalidEmail(t *testing.T) {
	transformer := NewNormalizeEmailTransformer()
	ctx := NewTransformContext()

	output, err := transformer.Transform(ctx, "invalid-email")
	assert.NoError(t, err)
	assert.Equal(t, "invalid-email", output)
}

func TestNormalizationTransformer_NormalizeEmail_ValidatesStringInput(t *testing.T) {
	transformer := NewNormalizeEmailTransformer()
	ctx := NewTransformContext()

	output, err := transformer.Transform(ctx, 123)
	assert.Error(t, err)
	assert.Nil(t, output)
}

func TestNormalizationTransformer_NormalizeEmail_HasCorrectMetadata(t *testing.T) {
	transformer := NewNormalizeEmailTransformer()

	assert.Equal(t, "normalize_email", transformer.Name())
	assert.Equal(t, "1.0.0", transformer.Version())
	assert.Equal(t, "Normalizes email address format", transformer.Description())
	assert.Equal(t, "normalization", transformer.Category())
}

func TestNormalizationTransformer_NormalizeName_CapitalizesWords(t *testing.T) {
	transformer := NewNormalizeNameTransformer()
	ctx := NewTransformContext()

	tests := []struct {
		input    string
		expected string
	}{
		{"john doe", "John Doe"},
		{"MARY SMITH", "Mary Smith"},
		{"jane a. doe", "Jane A. Doe"},
		{"jean-paul van der berg", "Jean-Paul Van Der Berg"},
	}

	for _, test := range tests {
		output, err := transformer.Transform(ctx, test.input)
		assert.NoError(t, err)
		assert.Equal(t, test.expected, output)
	}
}

func TestNormalizationTransformer_NormalizeName_HandlesEmptyString(t *testing.T) {
	transformer := NewNormalizeNameTransformer()
	ctx := NewTransformContext()

	output, err := transformer.Transform(ctx, "")
	assert.NoError(t, err)
	assert.Equal(t, "", output)
}

func TestNormalizationTransformer_NormalizeName_ValidatesStringInput(t *testing.T) {
	transformer := NewNormalizeNameTransformer()
	ctx := NewTransformContext()

	output, err := transformer.Transform(ctx, 123)
	assert.Error(t, err)
	assert.Nil(t, output)
}

func TestNormalizationTransformer_NormalizeName_HasCorrectMetadata(t *testing.T) {
	transformer := NewNormalizeNameTransformer()

	assert.Equal(t, "normalize_name", transformer.Name())
	assert.Equal(t, "1.0.0", transformer.Version())
	assert.Equal(t, "Normalizes name by capitalizing words", transformer.Description())
	assert.Equal(t, "normalization", transformer.Category())
}

func TestNormalizationTransformer_NormalizeAddress_StandardizesFormat(t *testing.T) {
	transformer := NewNormalizeAddressTransformer()
	ctx := NewTransformContext()

	tests := []struct {
		input    string
		expected string
	}{
		{"123 main st", "123 Main St"},
		{"456 OAK AVE.", "456 Oak Ave"},
		{"789 elm street apt 10", "789 Elm Street Apt 10"},
		{"100 first ave n", "100 First Ave N"},
	}

	for _, test := range tests {
		output, err := transformer.Transform(ctx, test.input)
		assert.NoError(t, err)
		assert.Equal(t, test.expected, output)
	}
}

func TestNormalizationTransformer_NormalizeAddress_HandlesEmptyString(t *testing.T) {
	transformer := NewNormalizeAddressTransformer()
	ctx := NewTransformContext()

	output, err := transformer.Transform(ctx, "")
	assert.NoError(t, err)
	assert.Equal(t, "", output)
}

func TestNormalizationTransformer_NormalizeAddress_ValidatesStringInput(t *testing.T) {
	transformer := NewNormalizeAddressTransformer()
	ctx := NewTransformContext()

	output, err := transformer.Transform(ctx, 123)
	assert.Error(t, err)
	assert.Nil(t, output)
}

func TestNormalizationTransformer_NormalizeAddress_HasCorrectMetadata(t *testing.T) {
	transformer := NewNormalizeAddressTransformer()

	assert.Equal(t, "normalize_address", transformer.Name())
	assert.Equal(t, "1.0.0", transformer.Version())
	assert.Equal(t, "Normalizes address format", transformer.Description())
	assert.Equal(t, "normalization", transformer.Category())
}

func TestNormalizationTransformers_AllImplementInterface(t *testing.T) {
	transformers := []Transformer{
		NewNormalizePhoneTransformer(),
		NewNormalizeEmailTransformer(),
		NewNormalizeNameTransformer(),
		NewNormalizeAddressTransformer(),
	}

	for _, transformer := range transformers {
		assert.NotEmpty(t, transformer.Name())
		assert.NotEmpty(t, transformer.Version())
		assert.NotEmpty(t, transformer.Description())
		assert.NotEmpty(t, transformer.Category())
	}
}

func TestNormalizationTransformers_ReturnsString(t *testing.T) {
	transformers := []Transformer{
		NewNormalizePhoneTransformer(),
		NewNormalizeEmailTransformer(),
		NewNormalizeNameTransformer(),
		NewNormalizeAddressTransformer(),
	}

	ctx := NewTransformContext()

	for _, transformer := range transformers {
		output, err := transformer.Transform(ctx, "test input")
		assert.NoError(t, err)

		// All normalization transformers return string
		_, ok := output.(string)
		assert.True(t, ok)
	}
}

// ============================================================================
// Privacy Transformer Tests
// ============================================================================

func TestPrivacyTransformer_MaskEmail_MasksLocalPart(t *testing.T) {
	transformer := NewMaskEmailTransformer()
	ctx := NewTransformContext()

	tests := []struct {
		input    string
		expected string
	}{
		{"john.doe@example.com", "jo******@example.com"},
		{"a@example.com", "a***@example.com"},
		{"abcdefgh@example.com", "ab******@example.com"},
	}

	for _, test := range tests {
		output, err := transformer.Transform(ctx, test.input)
		assert.NoError(t, err)
		assert.Equal(t, test.expected, output)
	}
}

func TestPrivacyTransformer_MaskEmail_HandlesInvalidEmail(t *testing.T) {
	transformer := NewMaskEmailTransformer()
	ctx := NewTransformContext()

	output, err := transformer.Transform(ctx, "not-an-email")
	assert.NoError(t, err)
	assert.Equal(t, "not-an-email", output)
}

func TestPrivacyTransformer_MaskEmail_ValidatesStringInput(t *testing.T) {
	transformer := NewMaskEmailTransformer()
	ctx := NewTransformContext()

	output, err := transformer.Transform(ctx, 123)
	assert.Error(t, err)
	assert.Nil(t, output)
}

func TestPrivacyTransformer_MaskEmail_HasCorrectMetadata(t *testing.T) {
	transformer := NewMaskEmailTransformer()

	assert.Equal(t, "mask_email", transformer.Name())
	assert.Equal(t, "1.0.0", transformer.Version())
	assert.Equal(t, "Masks email address local part", transformer.Description())
	assert.Equal(t, "privacy", transformer.Category())
}

func TestPrivacyTransformer_MaskPhone_MasksDigits(t *testing.T) {
	transformer := NewMaskPhoneTransformer()
	ctx := NewTransformContext()

	tests := []struct {
		input    string
		expected string
	}{
		{"555-123-4567", "***-***-4567"},
		{"5551234567", "******4567"},
		{"+1 (555) 123-4567", "+* (***) ***-4567"},
	}

	for _, test := range tests {
		output, err := transformer.Transform(ctx, test.input)
		assert.NoError(t, err)
		assert.Equal(t, test.expected, output)
	}
}

func TestPrivacyTransformer_MaskPhone_HandlesShortNumbers(t *testing.T) {
	transformer := NewMaskPhoneTransformer()
	ctx := NewTransformContext()

	output, err := transformer.Transform(ctx, "123")
	assert.NoError(t, err)
	assert.Equal(t, "***", output)
}

func TestPrivacyTransformer_MaskPhone_ValidatesStringInput(t *testing.T) {
	transformer := NewMaskPhoneTransformer()
	ctx := NewTransformContext()

	output, err := transformer.Transform(ctx, 123)
	assert.Error(t, err)
	assert.Nil(t, output)
}

func TestPrivacyTransformer_MaskPhone_HasCorrectMetadata(t *testing.T) {
	transformer := NewMaskPhoneTransformer()

	assert.Equal(t, "mask_phone", transformer.Name())
	assert.Equal(t, "1.0.0", transformer.Version())
	assert.Equal(t, "Masks phone number digits", transformer.Description())
	assert.Equal(t, "privacy", transformer.Category())
}

func TestPrivacyTransformer_HashString_GeneratesConsistentHash(t *testing.T) {
	transformer := NewHashStringTransformer()
	ctx := NewTransformContext()

	input := "sensitive data"
	output1, err1 := transformer.Transform(ctx, input)
	output2, err2 := transformer.Transform(ctx, input)

	assert.NoError(t, err1)
	assert.NoError(t, err2)
	assert.Equal(t, output1, output2)
	assert.NotEqual(t, input, output1)
}

func TestPrivacyTransformer_HashString_ProducesDifferentHashesForDifferentInputs(t *testing.T) {
	transformer := NewHashStringTransformer()
	ctx := NewTransformContext()

	output1, _ := transformer.Transform(ctx, "data1")
	output2, _ := transformer.Transform(ctx, "data2")

	assert.NotEqual(t, output1, output2)
}

func TestPrivacyTransformer_HashString_ValidatesStringInput(t *testing.T) {
	transformer := NewHashStringTransformer()
	ctx := NewTransformContext()

	output, err := transformer.Transform(ctx, 123)
	assert.Error(t, err)
	assert.Nil(t, output)
}

func TestPrivacyTransformer_HashString_HasCorrectMetadata(t *testing.T) {
	transformer := NewHashStringTransformer()

	assert.Equal(t, "hash_string", transformer.Name())
	assert.Equal(t, "1.0.0", transformer.Version())
	assert.Equal(t, "Hashes a string using SHA256", transformer.Description())
	assert.Equal(t, "privacy", transformer.Category())
}

func TestPrivacyTransformer_TokenizeString_GeneratesRandomTokens(t *testing.T) {
	transformer := NewTokenizeStringTransformer()
	ctx := NewTransformContext()

	input := "sensitive data"
	output1, err1 := transformer.Transform(ctx, input)
	output2, err2 := transformer.Transform(ctx, input)

	assert.NoError(t, err1)
	assert.NoError(t, err2)
	assert.NotEmpty(t, output1)
	assert.NotEmpty(t, output2)
	assert.NotEqual(t, output1, output2)
}

func TestPrivacyTransformer_TokenizeString_ProducesConsistentLength(t *testing.T) {
	transformer := NewTokenizeStringTransformer()
	ctx := NewTransformContext()

	output1, _ := transformer.Transform(ctx, "short")
	output2, _ := transformer.Transform(ctx, "much longer input string")

	assert.Equal(t, len(output1.(string)), len(output2.(string)))
}

func TestPrivacyTransformer_TokenizeString_ValidatesStringInput(t *testing.T) {
	transformer := NewTokenizeStringTransformer()
	ctx := NewTransformContext()

	output, err := transformer.Transform(ctx, 123)
	assert.Error(t, err)
	assert.Nil(t, output)
}

func TestPrivacyTransformer_TokenizeString_HasCorrectMetadata(t *testing.T) {
	transformer := NewTokenizeStringTransformer()

	assert.Equal(t, "tokenize_string", transformer.Name())
	assert.Equal(t, "1.0.0", transformer.Version())
	assert.Equal(t, "Replaces input with a random token", transformer.Description())
	assert.Equal(t, "privacy", transformer.Category())
}

func TestPrivacyTransformers_AllImplementInterface(t *testing.T) {
	transformers := []Transformer{
		NewMaskEmailTransformer(),
		NewMaskPhoneTransformer(),
		NewHashStringTransformer(),
		NewTokenizeStringTransformer(),
	}

	for _, transformer := range transformers {
		assert.NotEmpty(t, transformer.Name())
		assert.NotEmpty(t, transformer.Version())
		assert.NotEmpty(t, transformer.Description())
		assert.NotEmpty(t, transformer.Category())
	}
}

func TestPrivacyTransformers_ReturnsString(t *testing.T) {
	transformers := []Transformer{
		NewMaskEmailTransformer(),
		NewMaskPhoneTransformer(),
		NewHashStringTransformer(),
		NewTokenizeStringTransformer(),
	}

	ctx := NewTransformContext()

	for _, transformer := range transformers {
		output, err := transformer.Transform(ctx, "test input")
		assert.NoError(t, err)

		// All privacy transformers return string
		_, ok := output.(string)
		assert.True(t, ok)
	}
}

// ============================================================================
// Utility Transformer Tests
// ============================================================================

func TestUtilityTransformer_Reverse_ReversesString(t *testing.T) {
	transformer := NewReverseTransformer()
	ctx := NewTransformContext()

	tests := []struct {
		input    string
		expected string
	}{
		{"hello", "olleh"},
		{"abc", "cba"},
		{"a", "a"},
		{"", ""},
		{"12345", "54321"},
	}

	for _, test := range tests {
		output, err := transformer.Transform(ctx, test.input)
		assert.NoError(t, err)
		assert.Equal(t, test.expected, output)
	}
}

func TestUtilityTransformer_Reverse_ValidatesStringInput(t *testing.T) {
	transformer := NewReverseTransformer()
	ctx := NewTransformContext()

	output, err := transformer.Transform(ctx, 123)
	assert.Error(t, err)
	assert.Nil(t, output)
}

func TestUtilityTransformer_Reverse_HasCorrectMetadata(t *testing.T) {
	transformer := NewReverseTransformer()

	assert.Equal(t, "reverse", transformer.Name())
	assert.Equal(t, "1.0.0", transformer.Version())
	assert.Equal(t, "Reverses a string", transformer.Description())
	assert.Equal(t, "utility", transformer.Category())
}

func TestUtilityTransformer_RepeatString_RepeatsNTimes(t *testing.T) {
	transformer := NewRepeatStringTransformer(3)
	ctx := NewTransformContext()

	tests := []struct {
		input    string
		expected string
	}{
		{"a", "aaa"},
		{"hi", "hihihi"},
		{"", ""},
	}

	for _, test := range tests {
		output, err := transformer.Transform(ctx, test.input)
		assert.NoError(t, err)
		assert.Equal(t, test.expected, output)
	}
}

func TestUtilityTransformer_RepeatString_ZeroTimes(t *testing.T) {
	transformer := NewRepeatStringTransformer(0)
	ctx := NewTransformContext()

	output, err := transformer.Transform(ctx, "hello")
	assert.NoError(t, err)
	assert.Equal(t, "", output)
}

func TestUtilityTransformer_RepeatString_ValidatesStringInput(t *testing.T) {
	transformer := NewRepeatStringTransformer(2)
	ctx := NewTransformContext()

	output, err := transformer.Transform(ctx, 123)
	assert.Error(t, err)
	assert.Nil(t, output)
}

func TestUtilityTransformer_RepeatString_HasCorrectMetadata(t *testing.T) {
	transformer := NewRepeatStringTransformer(2)

	assert.Equal(t, "repeat_string", transformer.Name())
	assert.Equal(t, "1.0.0", transformer.Version())
	assert.Equal(t, "Repeats a string N times", transformer.Description())
	assert.Equal(t, "utility", transformer.Category())
}

func TestUtilityTransformer_CountCharacters_CountsCorrectly(t *testing.T) {
	transformer := NewCountCharactersTransformer()
	ctx := NewTransformContext()

	tests := []struct {
		input    string
		expected float64
	}{
		{"hello", 5},
		{"", 0},
		{"12345", 5},
		{"こんにちは", 5},
	}

	for _, test := range tests {
		output, err := transformer.Transform(ctx, test.input)
		assert.NoError(t, err)
		assert.Equal(t, test.expected, output)
	}
}

func TestUtilityTransformer_CountCharacters_ValidatesStringInput(t *testing.T) {
	transformer := NewCountCharactersTransformer()
	ctx := NewTransformContext()

	output, err := transformer.Transform(ctx, 123)
	assert.Error(t, err)
	assert.Nil(t, output)
}

func TestUtilityTransformer_CountCharacters_HasCorrectMetadata(t *testing.T) {
	transformer := NewCountCharactersTransformer()

	assert.Equal(t, "count_characters", transformer.Name())
	assert.Equal(t, "1.0.0", transformer.Version())
	assert.Equal(t, "Counts the number of characters in a string", transformer.Description())
	assert.Equal(t, "utility", transformer.Category())
}

func TestUtilityTransformer_ReplaceWhitespace_ReplacesWithCharacter(t *testing.T) {
	transformer := NewReplaceWhitespaceTransformer("_")
	ctx := NewTransformContext()

	tests := []struct {
		input    string
		expected string
	}{
		{"hello world", "hello_world"},
		{"a b c", "a_b_c"},
		{"  multiple  spaces  ", "__multiple__spaces__"},
		{"no spaces", "no_spaces"},
	}

	for _, test := range tests {
		output, err := transformer.Transform(ctx, test.input)
		assert.NoError(t, err)
		assert.Equal(t, test.expected, output)
	}
}

func TestUtilityTransformer_ReplaceWhitespace_ValidatesStringInput(t *testing.T) {
	transformer := NewReplaceWhitespaceTransformer("-")
	ctx := NewTransformContext()

	output, err := transformer.Transform(ctx, 123)
	assert.Error(t, err)
	assert.Nil(t, output)
}

func TestUtilityTransformer_ReplaceWhitespace_HasCorrectMetadata(t *testing.T) {
	transformer := NewReplaceWhitespaceTransformer("-")

	assert.Equal(t, "replace_whitespace", transformer.Name())
	assert.Equal(t, "1.0.0", transformer.Version())
	assert.Equal(t, "Replaces whitespace with a specified character", transformer.Description())
	assert.Equal(t, "utility", transformer.Category())
}

func TestUtilityTransformers_AllImplementInterface(t *testing.T) {
	transformers := []Transformer{
		NewReverseTransformer(),
		NewRepeatStringTransformer(2),
		NewCountCharactersTransformer(),
		NewReplaceWhitespaceTransformer("_"),
	}

	for _, transformer := range transformers {
		assert.NotEmpty(t, transformer.Name())
		assert.NotEmpty(t, transformer.Version())
		assert.NotEmpty(t, transformer.Description())
		assert.NotEmpty(t, transformer.Category())
	}
}

func TestUtilityTransformers_ReturnsExpectedTypes(t *testing.T) {
	reverseTransformer := NewReverseTransformer()
	countTransformer := NewCountCharactersTransformer()
	ctx := NewTransformContext()

	// Reverse returns string
	output1, err1 := reverseTransformer.Transform(ctx, "test")
	assert.NoError(t, err1)
	_, ok1 := output1.(string)
	assert.True(t, ok1)

	// Count returns float64
	output2, err2 := countTransformer.Transform(ctx, "test")
	assert.NoError(t, err2)
	_, ok2 := output2.(float64)
	assert.True(t, ok2)
}

// ============================================================================
// Composition Transformer Tests
// ============================================================================

func TestCompositionTransformer_Chain_AppliesTransformersInOrder(t *testing.T) {
	// Create chain: Trim → ToLower → Reverse
	transformer := NewChainTransformer(
		NewTrimTransformer(),
		NewLowerCaseTransformer(),
		NewReverseTransformer(),
	)
	ctx := NewTransformContext()

	tests := []struct {
		input    string
		expected string
	}{
		{"  HELLO  ", "olleh"},
		{"  WORLD  ", "dlrow"},
		{"ABC", "cba"},
	}

	for _, test := range tests {
		output, err := transformer.Transform(ctx, test.input)
		assert.NoError(t, err)
		assert.Equal(t, test.expected, output)
	}
}

func TestCompositionTransformer_Chain_StopsOnError(t *testing.T) {
	// Chain where second transformer fails
	transformer := NewChainTransformer(
		NewTrimTransformer(),
		NewCountCharactersTransformer(), // Returns float64, breaks chain
		NewReverseTransformer(),
	)
	ctx := NewTransformContext()

	output, err := transformer.Transform(ctx, "test")
	assert.Error(t, err)
	assert.Nil(t, output)
}

func TestCompositionTransformer_Chain_ValidatesStringInput(t *testing.T) {
	transformer := NewChainTransformer(NewTrimTransformer())
	ctx := NewTransformContext()

	output, err := transformer.Transform(ctx, 123)
	assert.Error(t, err)
	assert.Nil(t, output)
}

func TestCompositionTransformer_Chain_HasCorrectMetadata(t *testing.T) {
	transformer := NewChainTransformer(
		NewTrimTransformer(),
		NewLowerCaseTransformer(),
	)

	assert.Equal(t, "chain", transformer.Name())
	assert.Equal(t, "1.0.0", transformer.Version())
	assert.Contains(t, transformer.Description(), "chain")
	assert.Equal(t, "composition", transformer.Category())
}

func TestCompositionTransformer_Conditional_AppliesTrueTransformer(t *testing.T) {
	// If length > 5, uppercase; else lowercase
	transformer := NewConditionalTransformer(
		func(input any) bool {
			str, ok := input.(string)
			return ok && len(str) > 5
		},
		NewUpperCaseTransformer(),
		NewLowerCaseTransformer(),
	)
	ctx := NewTransformContext()

	tests := []struct {
		input    string
		expected string
	}{
		{"HELLO WORLD", "HELLO WORLD"},
		{"HI", "hi"},
		{"TOOLONG", "TOOLONG"},
	}

	for _, test := range tests {
		output, err := transformer.Transform(ctx, test.input)
		assert.NoError(t, err)
		assert.Equal(t, test.expected, output)
	}
}

func TestCompositionTransformer_Conditional_AppliesFalseTransformer(t *testing.T) {
	transformer := NewConditionalTransformer(
		func(input any) bool {
			str, ok := input.(string)
			return ok && len(str) > 10
		},
		NewUpperCaseTransformer(),
		NewLowerCaseTransformer(),
	)
	ctx := NewTransformContext()

	output, err := transformer.Transform(ctx, "short")
	assert.NoError(t, err)
	assert.Equal(t, "short", output)
}

func TestCompositionTransformer_Conditional_ValidatesStringInput(t *testing.T) {
	transformer := NewConditionalTransformer(
		func(input any) bool { return true },
		NewTrimTransformer(),
		NewTrimTransformer(),
	)
	ctx := NewTransformContext()

	output, err := transformer.Transform(ctx, 123)
	assert.Error(t, err)
	assert.Nil(t, output)
}

func TestCompositionTransformer_Conditional_HasCorrectMetadata(t *testing.T) {
	transformer := NewConditionalTransformer(
		func(input any) bool { return true },
		NewTrimTransformer(),
		NewTrimTransformer(),
	)

	assert.Equal(t, "conditional", transformer.Name())
	assert.Equal(t, "1.0.0", transformer.Version())
	assert.Contains(t, transformer.Description(), "conditional")
	assert.Equal(t, "composition", transformer.Category())
}

func TestCompositionTransformer_Branch_AppliesMultiplePaths(t *testing.T) {
	// Branch transformer that applies multiple transformers in parallel paths
	transformer := NewBranchTransformer(
		NewUpperCaseTransformer(),
		NewLowerCaseTransformer(),
		NewReverseTransformer(),
	)
	ctx := NewTransformContext()

	output, err := transformer.Transform(ctx, "Hello")
	assert.NoError(t, err)

	// Output should contain results from all branches
	results, ok := output.([]any)
	assert.True(t, ok)
	assert.Len(t, results, 3)
	assert.Equal(t, "HELLO", results[0])
	assert.Equal(t, "hello", results[1])
	assert.Equal(t, "olleH", results[2])
}

func TestCompositionTransformer_Branch_HandlesErrors(t *testing.T) {
	// All branches succeed and return mixed types
	transformer := NewBranchTransformer(
		NewUpperCaseTransformer(),
		NewCountCharactersTransformer(), // Returns float64
		NewLowerCaseTransformer(),
	)
	ctx := NewTransformContext()

	output, err := transformer.Transform(ctx, "test")
	assert.NoError(t, err)
	assert.NotNil(t, output)

	results, ok := output.([]any)
	assert.True(t, ok)
	assert.Len(t, results, 3)
	assert.Equal(t, "TEST", results[0])
	assert.Equal(t, float64(4), results[1])
	assert.Equal(t, "test", results[2])
}

func TestCompositionTransformer_Branch_ValidatesStringInput(t *testing.T) {
	transformer := NewBranchTransformer(NewTrimTransformer())
	ctx := NewTransformContext()

	output, err := transformer.Transform(ctx, 123)
	assert.Error(t, err)
	assert.Nil(t, output)
}

func TestCompositionTransformer_Branch_HasCorrectMetadata(t *testing.T) {
	transformer := NewBranchTransformer(
		NewUpperCaseTransformer(),
		NewLowerCaseTransformer(),
	)

	assert.Equal(t, "branch", transformer.Name())
	assert.Equal(t, "1.0.0", transformer.Version())
	assert.Contains(t, transformer.Description(), "branch")
	assert.Equal(t, "composition", transformer.Category())
}

func TestCompositionTransformer_Pipeline_ProcessesComplexFlow(t *testing.T) {
	// Pipeline: Trim → Lowercase → Count
	pipeline := NewPipelineTransformer(
		NewTrimTransformer(),
		NewLowerCaseTransformer(),
		NewCountCharactersTransformer(),
	)
	ctx := NewTransformContext()

	output, err := pipeline.Transform(ctx, "  HELLO WORLD  ")
	assert.NoError(t, err)

	// Should return count of lowercased, trimmed string
	count, ok := output.(float64)
	assert.True(t, ok)
	assert.Equal(t, float64(11), count) // "hello world" = 11 chars
}

func TestCompositionTransformer_Pipeline_ValidatesStringInput(t *testing.T) {
	pipeline := NewPipelineTransformer(NewTrimTransformer())
	ctx := NewTransformContext()

	output, err := pipeline.Transform(ctx, 123)
	assert.Error(t, err)
	assert.Nil(t, output)
}

func TestCompositionTransformer_Pipeline_HasCorrectMetadata(t *testing.T) {
	pipeline := NewPipelineTransformer(
		NewTrimTransformer(),
		NewLowerCaseTransformer(),
	)

	assert.Equal(t, "pipeline", pipeline.Name())
	assert.Equal(t, "1.0.0", pipeline.Version())
	assert.Contains(t, pipeline.Description(), "pipeline")
	assert.Equal(t, "composition", pipeline.Category())
}

func TestCompositionTransformers_AllImplementInterface(t *testing.T) {
	transformers := []Transformer{
		NewChainTransformer(NewTrimTransformer()),
		NewConditionalTransformer(
			func(i any) bool { return true },
			NewTrimTransformer(),
			NewTrimTransformer(),
		),
		NewBranchTransformer(NewTrimTransformer()),
		NewPipelineTransformer(NewTrimTransformer()),
	}

	for _, transformer := range transformers {
		assert.NotEmpty(t, transformer.Name())
		assert.NotEmpty(t, transformer.Version())
		assert.NotEmpty(t, transformer.Description())
		assert.NotEmpty(t, transformer.Category())
	}
}
