package morpheus

import (
	"context"
	"testing"
	"time"

	"github.com/abhipray-cpu/morpheus/pkg/domain/entity"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNew(t *testing.T) {
	m := New()
	require.NotNil(t, m)
	assert.NotNil(t, m.registry)
	assert.NotNil(t, m.privacy)
	assert.NotNil(t, m.converter)
	assert.Equal(t, 5*time.Minute, m.cacheTTL)
}

func TestNewWithOptions(t *testing.T) {
	m := New(WithCacheTTL(10 * time.Minute))
	assert.Equal(t, 10*time.Minute, m.cacheTTL)
}

func TestTransform_UpperCase(t *testing.T) {
	m := New()
	result, err := m.Transform("uppercase", "hello world")
	require.NoError(t, err)
	assert.Equal(t, "HELLO WORLD", result)
}

func TestTransform_LowerCase(t *testing.T) {
	m := New()
	result, err := m.Transform("lowercase", "HELLO WORLD")
	require.NoError(t, err)
	assert.Equal(t, "hello world", result)
}

func TestTransform_Trim(t *testing.T) {
	m := New()
	result, err := m.Transform("trim", "  hello  ")
	require.NoError(t, err)
	assert.Equal(t, "hello", result)
}

func TestTransform_NotFound(t *testing.T) {
	m := New()
	_, err := m.Transform("nonexistent", "hello")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "not found")
}

func TestTransformChain(t *testing.T) {
	m := New()
	result, err := m.TransformChain([]string{"trim", "uppercase"}, "  hello world  ")
	require.NoError(t, err)
	assert.Equal(t, "HELLO WORLD", result)
}

func TestTransformChain_Empty(t *testing.T) {
	m := New()
	result, err := m.TransformChain([]string{}, "hello")
	require.NoError(t, err)
	assert.Equal(t, "hello", result)
}

func TestTransformChain_ErrorInMiddle(t *testing.T) {
	m := New()
	_, err := m.TransformChain([]string{"trim", "nonexistent", "uppercase"}, "hello")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "nonexistent")
}

func TestDetectPII(t *testing.T) {
	m := New()
	ctx := context.Background()
	detections, err := m.DetectPII(ctx, map[string]any{
		"email": "john@example.com",
	})
	require.NoError(t, err)
	assert.NotEmpty(t, detections)
}

func TestMaskPII(t *testing.T) {
	m := New()
	ctx := context.Background()
	masked, err := m.MaskPII(ctx, map[string]any{
		"email": "john@example.com",
	})
	require.NoError(t, err)
	require.NotNil(t, masked)

	maskedMap, ok := masked.(map[string]any)
	require.True(t, ok)
	// Should be masked, not the original
	assert.NotEqual(t, "john@example.com", maskedMap["email"])
}

func TestConvert_JSONToYAML(t *testing.T) {
	m := New()
	input := `{"name": "test", "value": 42}`
	result, err := m.Convert(context.Background(), input, JSON, YAML)
	require.NoError(t, err)
	assert.NotNil(t, result)
}

func TestDefaultRegistry(t *testing.T) {
	r := DefaultRegistry()
	assert.NotNil(t, r)

	// Should have all zero-param transformers registered
	names := r.List()
	assert.True(t, len(names) >= 25, "expected at least 25 transformers, got %d", len(names))

	// Check specific transformers exist
	expected := []string{
		"uppercase", "lowercase", "trim",
		"validate_email", "validate_url", "validate_phone", "validate_ip",
		"normalize_phone", "normalize_email", "normalize_name", "normalize_address",
		"mask_email", "mask_phone", "hash_string", "tokenize_string",
		"reverse", "count_characters",
		"flatten", "unflatten",
		"aggregate_sum", "aggregate_avg", "aggregate_min", "aggregate_max",
		"aggregate_count", "aggregate_median",
	}

	for _, name := range expected {
		_, err := r.Get(name)
		assert.NoError(t, err, "transformer %q should be registered", name)
	}
}

func TestRegisterTransformer(t *testing.T) {
	m := New()

	// Count before
	before := len(m.ListTransformers())

	// Register a custom transformer (re-register an existing one is fine)
	err := m.RegisterTransformer(NewMockTransformer("custom_test"))
	require.NoError(t, err)

	after := len(m.ListTransformers())
	assert.Equal(t, before+1, after)
}

func TestListTransformers(t *testing.T) {
	m := New()
	names := m.ListTransformers()
	assert.NotEmpty(t, names)
}

func TestEvaluateRules(t *testing.T) {
	m := New()

	rules := []string{`
rule: high_value
conditions:
  - field: total
    operator: greater_than
    value: 1000
transformations:
  - field: priority
    transformer: set_value
    params:
      value: high
`}

	data := map[string]any{
		"total": 1500,
	}

	result, matched, err := m.EvaluateRules(context.Background(), rules, data)
	require.NoError(t, err)
	assert.NotEmpty(t, matched)
	assert.Contains(t, matched, "high_value")
	assert.NotNil(t, result)
}

// mockTransformer is a simple transformer for testing registration
type mockTransformer struct {
	name string
}

func NewMockTransformer(name string) *mockTransformer {
	return &mockTransformer{name: name}
}

func (m *mockTransformer) Name() string        { return m.name }
func (m *mockTransformer) Version() string     { return "1.0.0" }
func (m *mockTransformer) Description() string { return "test" }
func (m *mockTransformer) Category() string    { return "test" }
func (m *mockTransformer) Transform(_ *entity.TransformContext, input any) (any, error) {
	return input, nil
}
func (m *mockTransformer) Validate(_ any) error { return nil }
