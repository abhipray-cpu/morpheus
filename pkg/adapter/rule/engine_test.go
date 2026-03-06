package rule

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/abhipray-cpu/morpheus/pkg/domain/port"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

// MockCachePort mocks port.CachePort
type MockCachePort struct{ mock.Mock }

func (m *MockCachePort) Get(ctx context.Context, key string) (any, error) {
	args := m.Called(ctx, key)
	return args.Get(0), args.Error(1)
}

func (m *MockCachePort) Set(ctx context.Context, key string, value any, ttl time.Duration) error {
	return m.Called(ctx, key, value, ttl).Error(0)
}

func (m *MockCachePort) Delete(ctx context.Context, key string) error {
	return m.Called(ctx, key).Error(0)
}

func (m *MockCachePort) Clear(ctx context.Context) error {
	return m.Called(ctx).Error(0)
}

func (m *MockCachePort) Stats() *port.CacheStats {
	args := m.Called()
	if args.Get(0) == nil {
		return nil
	}
	return args.Get(0).(*port.CacheStats)
}

// MockTransformerPort mocks port.TransformerPort
type MockTransformerPort struct{ mock.Mock }

func (m *MockTransformerPort) Transform(ctx context.Context, name string, value any, params map[string]any) (any, error) {
	args := m.Called(ctx, name, value, params)
	return args.Get(0), args.Error(1)
}

func (m *MockTransformerPort) CanTransform(name string) bool {
	return m.Called(name).Bool(0)
}

func (m *MockTransformerPort) List() []string {
	return m.Called().Get(0).([]string)
}

func newTestEngine() (*RuleEngine, *MockCachePort, *MockTransformerPort) {
	mockCache := new(MockCachePort)
	mockCache.On("Get", mock.Anything, mock.Anything).Return(nil, nil)
	mockCache.On("Set", mock.Anything, mock.Anything, mock.Anything, mock.Anything).Return(nil)

	mockTransformer := new(MockTransformerPort)
	// By default, any call that's not mocked will return the zero value (false, nil, etc)
	// This allows tests to only mock what they actually need
	mockTransformer.On("List").Return([]string{})

	engine := NewRuleEngine(mockCache, mockTransformer)
	return engine, mockCache, mockTransformer
}

// Core tests
func TestRuleEngine_ImplementsRuleEnginePort(t *testing.T) {
	engine, _, _ := newTestEngine()
	var _ port.RuleEnginePort = engine
}

func TestRuleEngine_CompileSimpleRule(t *testing.T) {
	engine, _, _ := newTestEngine()
	ctx := context.Background()

	rules := []string{`rule: "user_is_premium"
conditions:
  - field: "user_type"
    operator: "equals"
    value: "premium"`}

	err := engine.Compile(ctx, rules)
	require.NoError(t, err)
	assert.Equal(t, int64(1), engine.GetStats().CompiledRulesCount)
}

func TestRuleEngine_EvaluateSimpleCondition(t *testing.T) {
	engine, _, _ := newTestEngine()
	ctx := context.Background()

	rules := []string{`rule: "is_active"
conditions:
  - field: "status"
    operator: "equals"
    value: "active"`}

	engine.Compile(ctx, rules)

	_, matched, err := engine.Evaluate(ctx, map[string]any{"status": "active"})
	require.NoError(t, err)
	assert.Len(t, matched, 1)
	assert.Contains(t, matched, "is_active")
}

// Transformation tests
func TestRuleEngine_TransformationsExecuted(t *testing.T) {
	engine, _, mockTransformer := newTestEngine()
	ctx := context.Background()

	mockTransformer.On("CanTransform", "uppercase").Return(true)
	mockTransformer.On("Transform", ctx, "uppercase", mock.Anything, mock.Anything).Return("HELLO", nil)

	rules := []string{`rule: "uppercase_name"
conditions:
  - field: "name"
    operator: "equals"
    value: "apply"
transformations:
  - field: "name"
    transformer: "uppercase"`}

	engine.Compile(ctx, rules)

	transformed, matched, err := engine.Evaluate(ctx, map[string]any{"name": "apply"})
	assert.NoError(t, err)
	assert.Len(t, matched, 1)
	assert.Equal(t, "HELLO", transformed["name"])
}

func TestRuleEngine_TransformationsSkippedWhenRuleDoesntMatch(t *testing.T) {
	engine, _, mockTransformer := newTestEngine()
	ctx := context.Background()

	mockTransformer.On("CanTransform", "uppercase").Return(true)

	rules := []string{`rule: "uppercase_name"
conditions:
  - field: "name"
    operator: "equals"
    value: "match_me"
transformations:
  - field: "name"
    transformer: "uppercase"`}

	engine.Compile(ctx, rules)

	transformed, matched, _ := engine.Evaluate(ctx, map[string]any{"name": "no_match"})
	assert.Len(t, matched, 0)
	assert.Equal(t, "no_match", transformed["name"])
}

func TestRuleEngine_MultipleTransformationsPerRule(t *testing.T) {
	engine, _, mockTransformer := newTestEngine()
	ctx := context.Background()

	mockTransformer.On("CanTransform", "trim").Return(true)
	mockTransformer.On("CanTransform", "uppercase").Return(true)
	mockTransformer.On("Transform", ctx, "trim", mock.Anything, mock.Anything).Return("applied", nil)
	mockTransformer.On("Transform", ctx, "uppercase", mock.Anything, mock.Anything).Return("APPLIED", nil)

	rules := []string{`rule: "clean_and_uppercase"
conditions:
  - field: "text"
    operator: "equals"
    value: "apply"
transformations:
  - field: "text"
    transformer: "trim"
  - field: "text"
    transformer: "uppercase"`}

	engine.Compile(ctx, rules)

	transformed, matched, _ := engine.Evaluate(ctx, map[string]any{"text": "apply"})
	assert.Len(t, matched, 1)
	assert.Equal(t, "APPLIED", transformed["text"])
}

func TestRuleEngine_TransformationsWithParams(t *testing.T) {
	engine, _, mockTransformer := newTestEngine()
	ctx := context.Background()

	mockTransformer.On("CanTransform", "round").Return(true)
	mockTransformer.On("Transform", ctx, "round", mock.Anything, mock.MatchedBy(func(p map[string]any) bool {
		return p != nil && p["decimals"] == 2
	})).Return(3.14, nil)

	rules := []string{`rule: "round_price"
conditions:
  - field: "price"
    operator: "greater_than"
    value: 0
transformations:
  - field: "price"
    transformer: "round"
    params:
      decimals: 2`}

	engine.Compile(ctx, rules)

	transformed, matched, _ := engine.Evaluate(ctx, map[string]any{"price": 3.14159})
	assert.Len(t, matched, 1)
	assert.Equal(t, 3.14, transformed["price"])
}

func TestRuleEngine_TransformationSkipsUnavailableTransformer(t *testing.T) {
	engine, _, mockTransformer := newTestEngine()
	ctx := context.Background()

	mockTransformer.On("CanTransform", "nonexistent").Return(false)

	rules := []string{`rule: "use_missing_transformer"
conditions:
  - field: "data"
    operator: "equals"
    value: "match"
transformations:
  - field: "data"
    transformer: "nonexistent"`}

	engine.Compile(ctx, rules)

	transformed, matched, _ := engine.Evaluate(ctx, map[string]any{"data": "match"})
	assert.Len(t, matched, 1)
	assert.Equal(t, "match", transformed["data"])
}

func TestRuleEngine_TransformationErrorHandling(t *testing.T) {
	engine, _, mockTransformer := newTestEngine()
	ctx := context.Background()

	mockTransformer.On("CanTransform", "failing").Return(true)
	mockTransformer.On("Transform", ctx, "failing", mock.Anything, mock.Anything).Return(nil, fmt.Errorf("failed"))

	rules := []string{`rule: "failing_transformation"
conditions:
  - field: "data"
    operator: "equals"
    value: "match"
transformations:
  - field: "data"
    transformer: "failing"`}

	engine.Compile(ctx, rules)

	transformed, matched, err := engine.Evaluate(ctx, map[string]any{"data": "match"})
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "transformation warnings")
	assert.Len(t, matched, 1)
	assert.Equal(t, "match", transformed["data"])
}

func TestRuleEngine_NoTransformationsInRule(t *testing.T) {
	engine, _, _ := newTestEngine()
	ctx := context.Background()

	rules := []string{`rule: "no_transformations"
conditions:
  - field: "status"
    operator: "equals"
    value: "active"`}

	engine.Compile(ctx, rules)

	transformed, matched, _ := engine.Evaluate(ctx, map[string]any{"status": "active"})
	assert.Len(t, matched, 1)
	assert.Equal(t, "active", transformed["status"])
}

// Edge cases
func TestRuleEngine_NilData(t *testing.T) {
	engine, _, _ := newTestEngine()
	engine.Compile(context.Background(), []string{`rule: "nil_test"
conditions:
  - field: "field_a"
    operator: "equals"
    value: "value_a"`})

	_, matched, err := engine.Evaluate(context.Background(), nil)
	assert.NoError(t, err)
	assert.Len(t, matched, 0)
}

func TestRuleEngine_InvalidYAML(t *testing.T) {
	engine, _, _ := newTestEngine()
	err := engine.Compile(context.Background(), []string{`this is not valid yaml: [`})
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "failed to parse rule YAML")
}

func TestRuleEngine_MissingRuleName(t *testing.T) {
	engine, _, _ := newTestEngine()
	err := engine.Compile(context.Background(), []string{`conditions:
  - field: "field_a"
    operator: "equals"
    value: "value_a"`})
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "rule must have a name")
}

func TestRuleEngine_ComplexAND(t *testing.T) {
	engine, _, _ := newTestEngine()
	ctx := context.Background()

	rules := []string{`rule: "complex_and"
conditions:
  - field: "status"
    operator: "equals"
    value: "active"
  - field: "age"
    operator: "greater_than"
    value: 18
  - field: "country"
    operator: "in"
    value: ["US", "CA"]`}

	engine.Compile(ctx, rules)

	// All conditions met
	_, matched, _ := engine.Evaluate(ctx, map[string]any{"status": "active", "age": 25, "country": "US"})
	assert.Len(t, matched, 1)

	// One condition fails
	_, matched, _ = engine.Evaluate(ctx, map[string]any{"status": "active", "age": 15, "country": "US"})
	assert.Len(t, matched, 0)
}

// Benchmarks
func BenchmarkRuleEngine_Compilation(b *testing.B) {
	rule := `rule: "bench_rule"
conditions:
  - field: "field_a"
    operator: "equals"
    value: "value_a"`

	b.ReportAllocs()
	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		engine, _, _ := newTestEngine()
		engine.Compile(context.Background(), []string{rule})
	}
}

func BenchmarkRuleEngine_Evaluation(b *testing.B) {
	engine, _, _ := newTestEngine()
	ctx := context.Background()

	engine.Compile(ctx, []string{`rule: "bench_rule"
conditions:
  - field: "field_a"
    operator: "equals"
    value: "value_a"`})

	data := map[string]any{"field_a": "value_a"}

	b.ReportAllocs()
	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		engine.Evaluate(ctx, data)
	}
}

func BenchmarkRuleEngine_EvaluationWithTransformations(b *testing.B) {
	engine, _, mockTransformer := newTestEngine()
	ctx := context.Background()

	mockTransformer.On("CanTransform", "uppercase").Return(true)
	mockTransformer.On("Transform", ctx, "uppercase", "test", mock.Anything).Return("TEST", nil)

	engine.Compile(ctx, []string{`rule: "bench_rule"
conditions:
  - field: "text"
    operator: "equals"
    value: "test"
transformations:
  - field: "text"
    transformer: "uppercase"`})

	data := map[string]any{"text": "test"}

	b.ReportAllocs()
	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		engine.Evaluate(ctx, data)
	}
}

// Operator edge cases - ALL OPERATORS
func TestRuleEngine_Operator_LessThan(t *testing.T) {
	engine, _, _ := newTestEngine()
	ctx := context.Background()

	engine.Compile(ctx, []string{`rule: "less_than_test"
conditions:
  - field: "age"
    operator: "less_than"
    value: 18`})

	_, matched, _ := engine.Evaluate(ctx, map[string]any{"age": 15})
	assert.Len(t, matched, 1)

	_, matched, _ = engine.Evaluate(ctx, map[string]any{"age": 18})
	assert.Len(t, matched, 0)

	_, matched, _ = engine.Evaluate(ctx, map[string]any{"age": 20})
	assert.Len(t, matched, 0)
}

func TestRuleEngine_Operator_GreaterThanOrEqual(t *testing.T) {
	engine, _, _ := newTestEngine()
	ctx := context.Background()

	engine.Compile(ctx, []string{`rule: "gte_test"
conditions:
  - field: "score"
    operator: "greater_than_or_equal"
    value: 80`})

	_, matched, _ := engine.Evaluate(ctx, map[string]any{"score": 75})
	assert.Len(t, matched, 0)

	_, matched, _ = engine.Evaluate(ctx, map[string]any{"score": 80})
	assert.Len(t, matched, 1)

	_, matched, _ = engine.Evaluate(ctx, map[string]any{"score": 90})
	assert.Len(t, matched, 1)
}

func TestRuleEngine_Operator_LessThanOrEqual(t *testing.T) {
	engine, _, _ := newTestEngine()
	ctx := context.Background()

	engine.Compile(ctx, []string{`rule: "lte_test"
conditions:
  - field: "score"
    operator: "less_than_or_equal"
    value: 80`})

	_, matched, _ := engine.Evaluate(ctx, map[string]any{"score": 75})
	assert.Len(t, matched, 1)

	_, matched, _ = engine.Evaluate(ctx, map[string]any{"score": 80})
	assert.Len(t, matched, 1)

	_, matched, _ = engine.Evaluate(ctx, map[string]any{"score": 90})
	assert.Len(t, matched, 0)
}

func TestRuleEngine_Operator_NotEquals(t *testing.T) {
	engine, _, _ := newTestEngine()
	ctx := context.Background()

	engine.Compile(ctx, []string{`rule: "not_equals_test"
conditions:
  - field: "status"
    operator: "not_equals"
    value: "inactive"`})

	_, matched, _ := engine.Evaluate(ctx, map[string]any{"status": "active"})
	assert.Len(t, matched, 1)

	_, matched, _ = engine.Evaluate(ctx, map[string]any{"status": "inactive"})
	assert.Len(t, matched, 0)
}

func TestRuleEngine_Operator_NotIn(t *testing.T) {
	engine, _, _ := newTestEngine()
	ctx := context.Background()

	engine.Compile(ctx, []string{`rule: "not_in_test"
conditions:
  - field: "country"
    operator: "not_in"
    value: ["US", "CA", "MX"]`})

	_, matched, _ := engine.Evaluate(ctx, map[string]any{"country": "US"})
	assert.Len(t, matched, 0)

	_, matched, _ = engine.Evaluate(ctx, map[string]any{"country": "UK"})
	assert.Len(t, matched, 1)
}

func TestRuleEngine_Operator_Contains(t *testing.T) {
	engine, _, _ := newTestEngine()
	ctx := context.Background()

	engine.Compile(ctx, []string{`rule: "contains_test"
conditions:
  - field: "email"
    operator: "contains"
    value: "@gmail.com"`})

	_, matched, _ := engine.Evaluate(ctx, map[string]any{"email": "user@gmail.com"})
	assert.Len(t, matched, 1)

	_, matched, _ = engine.Evaluate(ctx, map[string]any{"email": "user@outlook.com"})
	assert.Len(t, matched, 0)
}

func TestRuleEngine_Operator_StartsWith(t *testing.T) {
	engine, _, _ := newTestEngine()
	ctx := context.Background()

	engine.Compile(ctx, []string{`rule: "starts_with_test"
conditions:
  - field: "code"
    operator: "starts_with"
    value: "ERR"`})

	_, matched, _ := engine.Evaluate(ctx, map[string]any{"code": "ERR_001"})
	assert.Len(t, matched, 1)

	_, matched, _ = engine.Evaluate(ctx, map[string]any{"code": "WARN_001"})
	assert.Len(t, matched, 0)
}

func TestRuleEngine_Operator_EndsWith(t *testing.T) {
	engine, _, _ := newTestEngine()
	ctx := context.Background()

	engine.Compile(ctx, []string{`rule: "ends_with_test"
conditions:
  - field: "filename"
    operator: "ends_with"
    value: ".json"`})

	_, matched, _ := engine.Evaluate(ctx, map[string]any{"filename": "config.json"})
	assert.Len(t, matched, 1)

	_, matched, _ = engine.Evaluate(ctx, map[string]any{"filename": "config.yaml"})
	assert.Len(t, matched, 0)
}

// Numeric edge cases
func TestRuleEngine_NumericComparison_FloatValues(t *testing.T) {
	engine, _, _ := newTestEngine()
	ctx := context.Background()

	engine.Compile(ctx, []string{`rule: "float_test"
conditions:
  - field: "price"
    operator: "greater_than"
    value: 99.99`})

	_, matched, _ := engine.Evaluate(ctx, map[string]any{"price": 99.98})
	assert.Len(t, matched, 0)

	_, matched, _ = engine.Evaluate(ctx, map[string]any{"price": 100.00})
	assert.Len(t, matched, 1)
}

func TestRuleEngine_NumericComparison_NegativeNumbers(t *testing.T) {
	engine, _, _ := newTestEngine()
	ctx := context.Background()

	engine.Compile(ctx, []string{`rule: "negative_test"
conditions:
  - field: "balance"
    operator: "less_than"
    value: -100`})

	_, matched, _ := engine.Evaluate(ctx, map[string]any{"balance": -150})
	assert.Len(t, matched, 1)

	_, matched, _ = engine.Evaluate(ctx, map[string]any{"balance": -50})
	assert.Len(t, matched, 0)
}

func TestRuleEngine_NumericComparison_StringNumbers(t *testing.T) {
	engine, _, _ := newTestEngine()
	ctx := context.Background()

	engine.Compile(ctx, []string{`rule: "string_number_test"
conditions:
  - field: "age"
    operator: "greater_than"
    value: 18`})

	_, matched, _ := engine.Evaluate(ctx, map[string]any{"age": "25"})
	assert.Len(t, matched, 1)

	_, matched, _ = engine.Evaluate(ctx, map[string]any{"age": "15"})
	assert.Len(t, matched, 0)
}

// Type mismatches and edge cases
func TestRuleEngine_TypeMismatch_StringToNumber(t *testing.T) {
	engine, _, _ := newTestEngine()
	ctx := context.Background()

	engine.Compile(ctx, []string{`rule: "type_mismatch_test"
conditions:
  - field: "value"
    operator: "greater_than"
    value: 100`})

	_, matched, _ := engine.Evaluate(ctx, map[string]any{"value": "not_a_number"})
	assert.Len(t, matched, 0)
}

func TestRuleEngine_EmptyString(t *testing.T) {
	engine, _, _ := newTestEngine()
	ctx := context.Background()

	engine.Compile(ctx, []string{`rule: "empty_string_test"
conditions:
  - field: "name"
    operator: "equals"
    value: ""`})

	_, matched, _ := engine.Evaluate(ctx, map[string]any{"name": ""})
	assert.Len(t, matched, 1)

	_, matched, _ = engine.Evaluate(ctx, map[string]any{"name": " "})
	assert.Len(t, matched, 0)
}

func TestRuleEngine_ZeroValues(t *testing.T) {
	engine, _, _ := newTestEngine()
	ctx := context.Background()

	engine.Compile(ctx, []string{`rule: "zero_test"
conditions:
  - field: "count"
    operator: "equals"
    value: 0`})

	_, matched, _ := engine.Evaluate(ctx, map[string]any{"count": 0})
	assert.Len(t, matched, 1)

	_, matched, _ = engine.Evaluate(ctx, map[string]any{"count": 1})
	assert.Len(t, matched, 0)
}

func TestRuleEngine_BooleanValues(t *testing.T) {
	engine, _, _ := newTestEngine()
	ctx := context.Background()

	engine.Compile(ctx, []string{`rule: "bool_test"
conditions:
  - field: "active"
    operator: "equals"
    value: true`})

	_, matched, _ := engine.Evaluate(ctx, map[string]any{"active": true})
	assert.Len(t, matched, 1)

	_, matched, _ = engine.Evaluate(ctx, map[string]any{"active": false})
	assert.Len(t, matched, 0)
}

// Multiple rules - complex scenarios
func TestRuleEngine_MultipleRules_FirstMatches(t *testing.T) {
	engine, _, _ := newTestEngine()
	ctx := context.Background()

	rules := []string{
		`rule: "rule_1"
conditions:
  - field: "status"
    operator: "equals"
    value: "active"`,
		`rule: "rule_2"
conditions:
  - field: "type"
    operator: "equals"
    value: "admin"`,
	}

	engine.Compile(ctx, rules)

	_, matched, _ := engine.Evaluate(ctx, map[string]any{"status": "active", "type": "user"})
	assert.Len(t, matched, 1)
	assert.Contains(t, matched, "rule_1")
}

func TestRuleEngine_MultipleRules_AllMatch(t *testing.T) {
	engine, _, _ := newTestEngine()
	ctx := context.Background()

	rules := []string{
		`rule: "rule_1"
conditions:
  - field: "status"
    operator: "equals"
    value: "active"`,
		`rule: "rule_2"
conditions:
  - field: "type"
    operator: "equals"
    value: "admin"`,
	}

	engine.Compile(ctx, rules)

	_, matched, _ := engine.Evaluate(ctx, map[string]any{"status": "active", "type": "admin"})
	assert.Len(t, matched, 2)
	assert.Contains(t, matched, "rule_1")
	assert.Contains(t, matched, "rule_2")
}

func TestRuleEngine_MultipleRules_NoneMatch(t *testing.T) {
	engine, _, _ := newTestEngine()
	ctx := context.Background()

	rules := []string{
		`rule: "rule_1"
conditions:
  - field: "status"
    operator: "equals"
    value: "active"`,
		`rule: "rule_2"
conditions:
  - field: "type"
    operator: "equals"
    value: "admin"`,
	}

	engine.Compile(ctx, rules)

	_, matched, _ := engine.Evaluate(ctx, map[string]any{"status": "inactive", "type": "user"})
	assert.Len(t, matched, 0)
}

// Caching edge cases
func TestRuleEngine_Caching_ResultsAreCopied(t *testing.T) {
	engine, _, _ := newTestEngine()
	ctx := context.Background()

	engine.Compile(ctx, []string{`rule: "cache_test"
conditions:
  - field: "id"
    operator: "equals"
    value: 123`})

	data := map[string]any{"id": 123}

	result1, _, _ := engine.Evaluate(ctx, data)
	result1["id"] = 999

	result2, _, _ := engine.Evaluate(ctx, data)
	assert.Equal(t, 123, result2["id"], "Original data should not be modified")
}

func TestRuleEngine_Caching_DifferentDataNotCached(t *testing.T) {
	engine, _, _ := newTestEngine()
	ctx := context.Background()

	engine.Compile(ctx, []string{`rule: "cache_test"
conditions:
  - field: "id"
    operator: "equals"
    value: 123`})

	_, matched1, _ := engine.Evaluate(ctx, map[string]any{"id": 123})
	_, matched2, _ := engine.Evaluate(ctx, map[string]any{"id": 456})

	assert.Len(t, matched1, 1)
	assert.Len(t, matched2, 0)
}

// Concurrent evaluation
func TestRuleEngine_ConcurrentEvaluation(t *testing.T) {
	engine, _, _ := newTestEngine()
	ctx := context.Background()

	engine.Compile(ctx, []string{`rule: "concurrent_test"
conditions:
  - field: "value"
    operator: "greater_than"
    value: 50`})

	done := make(chan bool, 10)
	results := make(chan int, 10)

	for i := 0; i < 10; i++ {
		go func(idx int) {
			_, matched, _ := engine.Evaluate(ctx, map[string]any{"value": idx * 10})
			results <- len(matched)
			done <- true
		}(i)
	}

	for i := 0; i < 10; i++ {
		<-done
	}

	for i := 0; i < 10; i++ {
		len := <-results
		assert.True(t, len >= 0)
	}
}

// Transformation with missing fields
func TestRuleEngine_Transformation_FieldDoesntExist(t *testing.T) {
	engine, _, mockTransformer := newTestEngine()
	ctx := context.Background()

	mockTransformer.On("CanTransform", "uppercase").Return(true)

	rules := []string{`rule: "transform_missing_field"
conditions:
  - field: "name"
    operator: "equals"
    value: "test"
transformations:
  - field: "nonexistent"
    transformer: "uppercase"`}

	engine.Compile(ctx, rules)

	transformed, matched, _ := engine.Evaluate(ctx, map[string]any{"name": "test"})
	assert.Len(t, matched, 1)
	assert.NotContains(t, transformed, "nonexistent")
}

// Large rule sets
func TestRuleEngine_LargeRuleSet(t *testing.T) {
	engine, _, _ := newTestEngine()
	ctx := context.Background()

	rules := []string{}
	for i := 0; i < 100; i++ {
		rules = append(rules, fmt.Sprintf(`rule: "rule_%d"
conditions:
  - field: "id"
    operator: "equals"
    value: %d`, i, i))
	}

	err := engine.Compile(ctx, rules)
	require.NoError(t, err)

	_, matched, _ := engine.Evaluate(ctx, map[string]any{"id": 50})
	assert.Len(t, matched, 1)
}

// Complex AND with many conditions
func TestRuleEngine_ComplexAND_ManyConditions(t *testing.T) {
	engine, _, _ := newTestEngine()
	ctx := context.Background()

	engine.Compile(ctx, []string{`rule: "complex_multi_condition"
conditions:
  - field: "status"
    operator: "equals"
    value: "active"
  - field: "age"
    operator: "greater_than"
    value: 18
  - field: "country"
    operator: "in"
    value: ["US", "CA"]
  - field: "verified"
    operator: "equals"
    value: true
  - field: "balance"
    operator: "greater_than_or_equal"
    value: 100`})

	// All conditions met
	_, matched, _ := engine.Evaluate(ctx, map[string]any{
		"status":   "active",
		"age":      25,
		"country":  "US",
		"verified": true,
		"balance":  150,
	})
	assert.Len(t, matched, 1)

	// One condition fails
	_, matched, _ = engine.Evaluate(ctx, map[string]any{
		"status":   "active",
		"age":      25,
		"country":  "US",
		"verified": true,
		"balance":  50,
	})
	assert.Len(t, matched, 0)

	// Multiple conditions fail
	_, matched, _ = engine.Evaluate(ctx, map[string]any{
		"status":   "inactive",
		"age":      15,
		"country":  "UK",
		"verified": false,
		"balance":  50,
	})
	assert.Len(t, matched, 0)
}

// Stats tracking
func TestRuleEngine_StatsTracking(t *testing.T) {
	engine, _, _ := newTestEngine()
	ctx := context.Background()

	engine.Compile(ctx, []string{`rule: "stats_test"
conditions:
  - field: "id"
    operator: "equals"
    value: 1`})

	stats := engine.GetStats()
	assert.Equal(t, int64(1), stats.CompiledRulesCount)

	engine.Evaluate(ctx, map[string]any{"id": 1})
	stats = engine.GetStats()
	assert.True(t, stats.EvaluatedCount > 0)
}

// In operator with different types
func TestRuleEngine_In_WithIntegerList(t *testing.T) {
	engine, _, _ := newTestEngine()
	ctx := context.Background()

	engine.Compile(ctx, []string{`rule: "in_int_test"
conditions:
  - field: "priority"
    operator: "in"
    value: [1, 2, 3]`})

	_, matched, _ := engine.Evaluate(ctx, map[string]any{"priority": 2})
	assert.Len(t, matched, 1)

	_, matched, _ = engine.Evaluate(ctx, map[string]any{"priority": 5})
	assert.Len(t, matched, 0)
}

func TestRuleEngine_In_WithStringList(t *testing.T) {
	engine, _, _ := newTestEngine()
	ctx := context.Background()

	engine.Compile(ctx, []string{`rule: "in_string_test"
conditions:
  - field: "role"
    operator: "in"
    value: ["admin", "user", "guest"]`})

	_, matched, _ := engine.Evaluate(ctx, map[string]any{"role": "admin"})
	assert.Len(t, matched, 1)

	_, matched, _ = engine.Evaluate(ctx, map[string]any{"role": "superuser"})
	assert.Len(t, matched, 0)
}
