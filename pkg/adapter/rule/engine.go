package rule

import (
	"context"
	"crypto/sha256"
	"fmt"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/abhipray-cpu/morpheus/pkg/domain/port"
	"gopkg.in/yaml.v2"
)

// RuleEngine implements port.RuleEnginePort with pre-compilation and field indexing
type RuleEngine struct {
	cache          port.CachePort
	transformer    port.TransformerPort
	compiledRules  []*CompiledRule
	fieldIndex     map[string][]*CompiledRule // Maps field names to rules that use them
	mu             sync.RWMutex
	evaluatedCount int64
	cacheHits      int64
	cacheMisses    int64
	cacheTTL       time.Duration
}

// CompiledRule represents a pre-compiled rule ready for fast evaluation
type CompiledRule struct {
	Name            string
	Conditions      []*Condition
	FieldSet        map[string]bool // Fields this rule requires
	Transformations []*Transformation
}

// Transformation represents a transformation to apply when rule matches
type Transformation struct {
	Field  string         `yaml:"field"`
	Name   string         `yaml:"transformer"`
	Params map[string]any `yaml:"params,omitempty"`
}

// Condition represents a single condition in a rule
type Condition struct {
	Field    string `yaml:"field"`
	Operator string `yaml:"operator"`
	Value    any    `yaml:"value"`
}

// RuleDefinition represents the YAML structure of a rule
type RuleDefinition struct {
	Rule            string            `yaml:"rule"`
	Conditions      []*Condition      `yaml:"conditions"`
	Transformations []*Transformation `yaml:"transformations,omitempty"`
}

// NewRuleEngine creates a new rule engine with cache and transformer support
func NewRuleEngine(cache port.CachePort, transformer port.TransformerPort) *RuleEngine {
	return &RuleEngine{
		cache:         cache,
		transformer:   transformer,
		compiledRules: make([]*CompiledRule, 0),
		fieldIndex:    make(map[string][]*CompiledRule),
		cacheTTL:      5 * time.Minute,
	}
}

// SetCacheTTL sets the cache TTL for rule evaluation results.
func (re *RuleEngine) SetCacheTTL(ttl time.Duration) {
	re.cacheTTL = ttl
}

// Compile takes rule definitions (YAML strings) and pre-compiles them
func (re *RuleEngine) Compile(ctx context.Context, rules []string) error {
	re.mu.Lock()
	defer re.mu.Unlock()

	re.compiledRules = make([]*CompiledRule, 0)
	re.fieldIndex = make(map[string][]*CompiledRule)

	for _, ruleYAML := range rules {
		var ruleDef RuleDefinition
		if err := yaml.Unmarshal([]byte(ruleYAML), &ruleDef); err != nil {
			return fmt.Errorf("failed to parse rule YAML: %w", err)
		}

		if ruleDef.Rule == "" {
			return fmt.Errorf("rule must have a name")
		}

		if len(ruleDef.Conditions) == 0 {
			return fmt.Errorf("rule %s must have at least one condition", ruleDef.Rule)
		}

		// Create compiled rule
		compiled := &CompiledRule{
			Name:            ruleDef.Rule,
			Conditions:      ruleDef.Conditions,
			Transformations: ruleDef.Transformations,
			FieldSet:        make(map[string]bool),
		}

		// Build field set for indexing
		for _, cond := range ruleDef.Conditions {
			compiled.FieldSet[cond.Field] = true
		}

		re.compiledRules = append(re.compiledRules, compiled)

		// Index by field
		for field := range compiled.FieldSet {
			re.fieldIndex[field] = append(re.fieldIndex[field], compiled)
		}
	}

	return nil
}

// evaluationResult holds both transformed data and matched rule names for caching
type evaluationResult struct {
	Data         map[string]any
	MatchedRules []string
}

// Evaluate takes input data, applies matching rules and transformations, returns modified data and rule names
func (re *RuleEngine) Evaluate(ctx context.Context, data map[string]any) (map[string]any, []string, error) {
	re.mu.RLock()

	// Generate cache key from data
	cacheKey := re.generateCacheKey(data)

	re.mu.RUnlock()

	// Try to get from cache (cached result includes transformed data)
	if cached, err := re.cache.Get(ctx, cacheKey); err == nil && cached != nil {
		if result, ok := cached.(*evaluationResult); ok {
			re.recordCacheHit()
			return result.Data, result.MatchedRules, nil
		}
	}

	re.recordCacheMiss()

	// Make a copy of data to avoid modifying the original
	transformedData := make(map[string]any)
	for k, v := range data {
		transformedData[k] = v
	}

	// Evaluate rules and apply transformations
	matched, transformErrs := re.evaluateRulesAndTransform(ctx, transformedData)

	// Cache the result (both data and matched rules)
	result := &evaluationResult{
		Data:         transformedData,
		MatchedRules: matched,
	}
	_ = re.cache.Set(ctx, cacheKey, result, re.cacheTTL)

	re.mu.Lock()
	re.evaluatedCount++
	re.mu.Unlock()

	// Return a joined error if any transformations failed (non-fatal)
	var evalErr error
	if len(transformErrs) > 0 {
		msgs := make([]string, len(transformErrs))
		for i, e := range transformErrs {
			msgs[i] = e.Error()
		}
		evalErr = fmt.Errorf("transformation warnings: %s", strings.Join(msgs, "; "))
	}

	return transformedData, matched, evalErr
}

// evaluateRulesAndTransform evaluates all rules against data, applies transformations, returns matching rule names
func (re *RuleEngine) evaluateRulesAndTransform(ctx context.Context, data map[string]any) ([]string, []error) {
	re.mu.RLock()
	defer re.mu.RUnlock()

	var matched []string
	var allErrs []error

	// Use field indexing to skip irrelevant rules
	relevantRules := make(map[*CompiledRule]bool)

	// Find rules relevant to this data's fields
	for field := range data {
		if rules, ok := re.fieldIndex[field]; ok {
			for _, rule := range rules {
				relevantRules[rule] = true
			}
		}
	}

	// Evaluate only relevant rules
	for rule := range relevantRules {
		if re.evaluateRule(rule, data) {
			matched = append(matched, rule.Name)
			// Apply transformations for this matching rule
			if errs := re.applyTransformations(ctx, rule, data); len(errs) > 0 {
				allErrs = append(allErrs, errs...)
			}
		}
	}

	return matched, allErrs
}

// applyTransformations applies all transformations for a matching rule.
// Returns a list of non-fatal transformation errors for observability.
func (re *RuleEngine) applyTransformations(ctx context.Context, rule *CompiledRule, data map[string]any) []error {
	if re.transformer == nil {
		if len(rule.Transformations) > 0 {
			return []error{fmt.Errorf("rule %q: transformer port not configured, cannot apply transformations", rule.Name)}
		}
		return nil
	}

	var errs []error
	for _, trans := range rule.Transformations {
		if trans == nil {
			continue
		}

		value, ok := data[trans.Field]
		if !ok {
			// Skip if field doesn't exist
			continue
		}

		// Check if transformer exists
		if !re.transformer.CanTransform(trans.Name) {
			errs = append(errs, fmt.Errorf("rule %q: transformer %q not found", rule.Name, trans.Name))
			continue
		}

		// Apply transformation
		transformed, err := re.transformer.Transform(ctx, trans.Name, value, trans.Params)
		if err != nil {
			errs = append(errs, fmt.Errorf("rule %q: transformer %q on field %q: %w", rule.Name, trans.Name, trans.Field, err))
			continue
		}
		data[trans.Field] = transformed
	}
	return errs
}

// evaluateRule checks if all conditions in a rule are satisfied
func (re *RuleEngine) evaluateRule(rule *CompiledRule, data map[string]any) bool {
	// All conditions must be true (AND logic)
	for _, cond := range rule.Conditions {
		if !re.evaluateCondition(cond, data) {
			return false
		}
	}
	return true
}

// evaluateCondition evaluates a single condition
func (re *RuleEngine) evaluateCondition(cond *Condition, data map[string]any) bool {
	value, ok := data[cond.Field]
	if !ok {
		// Field not present in data - condition fails
		return false
	}

	// Handle nil values explicitly
	if value == nil {
		return cond.Operator == "equals" && cond.Value == nil
	}

	switch cond.Operator {
	case "equals":
		return re.equals(value, cond.Value)
	case "not_equals":
		return !re.equals(value, cond.Value)
	case "greater_than":
		return re.greaterThan(value, cond.Value)
	case "less_than":
		return re.lessThan(value, cond.Value)
	case "greater_than_or_equal":
		return re.greaterThan(value, cond.Value) || re.equals(value, cond.Value)
	case "less_than_or_equal":
		return re.lessThan(value, cond.Value) || re.equals(value, cond.Value)
	case "in":
		return re.in(value, cond.Value)
	case "not_in":
		return !re.in(value, cond.Value)
	case "contains":
		return re.contains(value, cond.Value)
	case "starts_with":
		return re.startsWith(value, cond.Value)
	case "ends_with":
		return re.endsWith(value, cond.Value)
	default:
		// Unknown operator - condition fails
		return false
	}
}

// Comparison operators

func (re *RuleEngine) equals(actual, expected any) bool {
	if actual == nil || expected == nil {
		return actual == expected
	}

	// Convert to strings for comparison (simple approach)
	return fmt.Sprintf("%v", actual) == fmt.Sprintf("%v", expected)
}

func (re *RuleEngine) greaterThan(actual, threshold any) bool {
	actualVal := toFloat(actual)
	thresholdVal := toFloat(threshold)

	if actualVal == nil || thresholdVal == nil {
		return false
	}

	return *actualVal > *thresholdVal
}

func (re *RuleEngine) lessThan(actual, threshold any) bool {
	actualVal := toFloat(actual)
	thresholdVal := toFloat(threshold)

	if actualVal == nil || thresholdVal == nil {
		return false
	}

	return *actualVal < *thresholdVal
}

func (re *RuleEngine) in(actual, valueList any) bool {
	// Convert value list to []any
	var list []any

	switch v := valueList.(type) {
	case []any:
		list = v
	case []string:
		for _, s := range v {
			list = append(list, s)
		}
	case []int:
		for _, i := range v {
			list = append(list, i)
		}
	default:
		return false
	}

	for _, item := range list {
		if re.equals(actual, item) {
			return true
		}
	}

	return false
}

func (re *RuleEngine) contains(actual, substring any) bool {
	actualStr := fmt.Sprintf("%v", actual)
	subStr := fmt.Sprintf("%v", substring)

	return len(subStr) > 0 && len(actualStr) > 0 && strings.Contains(actualStr, subStr)
}

func (re *RuleEngine) startsWith(actual, prefix any) bool {
	actualStr := fmt.Sprintf("%v", actual)
	prefixStr := fmt.Sprintf("%v", prefix)

	if len(prefixStr) == 0 {
		return true
	}

	return len(actualStr) >= len(prefixStr) && actualStr[:len(prefixStr)] == prefixStr
}

func (re *RuleEngine) endsWith(actual, suffix any) bool {
	actualStr := fmt.Sprintf("%v", actual)
	suffixStr := fmt.Sprintf("%v", suffix)

	if len(suffixStr) == 0 {
		return true
	}

	return len(actualStr) >= len(suffixStr) && actualStr[len(actualStr)-len(suffixStr):] == suffixStr
}

// Helper functions

func toFloat(val any) *float64 {
	switch v := val.(type) {
	case float64:
		return &v
	case float32:
		f := float64(v)
		return &f
	case int:
		f := float64(v)
		return &f
	case int64:
		f := float64(v)
		return &f
	case string:
		// Try to parse string to float
		if f, err := strconv.ParseFloat(v, 64); err == nil {
			return &f
		}
		return nil
	default:
		return nil
	}
}

func (re *RuleEngine) generateCacheKey(data map[string]any) string {
	// Sort keys for deterministic output regardless of map iteration order.
	keys := make([]string, 0, len(data))
	for k := range data {
		keys = append(keys, k)
	}
	sortStrings(keys)

	hash := sha256.New()
	for _, key := range keys {
		if _, err := fmt.Fprintf(hash, "%s:%v|", key, data[key]); err != nil {
			_ = err
		}
	}
	return fmt.Sprintf("rule-eval:%x", hash.Sum(nil))
}

// sortStrings sorts a string slice in ascending order (insertion sort —
// small slices typical in rule evaluation make this optimal).
func sortStrings(s []string) {
	for i := 1; i < len(s); i++ {
		key := s[i]
		j := i - 1
		for j >= 0 && s[j] > key {
			s[j+1] = s[j]
			j--
		}
		s[j+1] = key
	}
}

func (re *RuleEngine) recordCacheHit() {
	re.mu.Lock()
	defer re.mu.Unlock()
	re.cacheHits++
}

func (re *RuleEngine) recordCacheMiss() {
	re.mu.Lock()
	defer re.mu.Unlock()
	re.cacheMisses++
}

// GetStats returns engine statistics
func (re *RuleEngine) GetStats() *port.RuleEngineStats {
	re.mu.RLock()
	defer re.mu.RUnlock()

	total := re.cacheHits + re.cacheMisses
	hitRate := 0.0
	if total > 0 {
		hitRate = float64(re.cacheHits) / float64(total)
	}

	return &port.RuleEngineStats{
		CompiledRulesCount: int64(len(re.compiledRules)),
		EvaluatedCount:     re.evaluatedCount,
		CacheHitRate:       hitRate,
	}
}
