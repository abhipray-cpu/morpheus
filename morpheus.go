// Package morpheus provides a single entry point for the Morpheus data transformation library.
//
// Usage:
//
//	m := morpheus.New()
//	result, err := m.Transform("uppercase", "hello world")
//	// result = "HELLO WORLD"
//
//	result, err := m.TransformChain([]string{"trim", "uppercase"}, "  hello  ")
//	// result = "HELLO"
//
//	detections, err := m.DetectPII(data)
//	masked, err := m.MaskPII(data)
//
//	pipeline := morpheus.NewPipeline("etl").
//	    AddStage(morpheus.NewStage("extract", "extractor", nil)).
//	    AddStage(morpheus.NewStage("transform", "transformer", nil).DependsOn("extract"))
//	result, err := m.RunPipeline(pipeline, input)
package morpheus

import (
	"context"
	"fmt"
	"strings"
	"sync"
	"time"

	memory "github.com/abhipray-cpu/morpheus/pkg/adapter/cache/memory"
	"github.com/abhipray-cpu/morpheus/pkg/adapter/privacy"
	"github.com/abhipray-cpu/morpheus/pkg/adapter/rule"
	"github.com/abhipray-cpu/morpheus/pkg/domain/entity"
	"github.com/abhipray-cpu/morpheus/pkg/domain/format"
	"github.com/abhipray-cpu/morpheus/pkg/domain/port"
)

// Morpheus is the main entry point for the library.
// Create one with New() and use it to transform data.
type Morpheus struct {
	registry  *entity.TransformerRegistry
	rule      *rule.RuleEngine
	privacy   *privacyBundle
	converter *format.FormatConverter
	cache     port.CachePort
	metrics   port.MetricsPort
	cacheTTL  time.Duration
	mu        sync.RWMutex
}

type privacyBundle struct {
	detector *privacy.PIIDetector
	masker   *privacy.PIIMasker
}

// New creates a new Morpheus instance with all built-in transformers registered.
// Use functional options to configure caching, metrics, etc.
//
//	m := morpheus.New()
//	m := morpheus.New(morpheus.WithCacheTTL(10 * time.Minute))
func New(opts ...Option) *Morpheus {
	m := &Morpheus{
		registry:  DefaultRegistry(),
		converter: format.NewFormatConverter(),
		cacheTTL:  5 * time.Minute,
	}

	// Apply options
	for _, opt := range opts {
		opt(m)
	}

	// Initialize privacy bundle with defaults
	m.privacy = &privacyBundle{
		detector: privacy.NewPIIDetector(),
		masker:   privacy.NewPIIMasker(privacy.NewPIIDetector()),
	}

	return m
}

// Transform applies a named transformer to the input value.
//
//	result, err := m.Transform("upper_case", "hello")
//	// result = "HELLO"
//
//	result, err := m.Transform("add", 5, morpheus.Params{"amount": 3})
//	// result = 8
func (m *Morpheus) Transform(name string, input any, params ...Params) (any, error) {
	t, err := m.registry.Get(name)
	if err != nil {
		return nil, fmt.Errorf("transformer %q not found: %w", name, err)
	}

	ctx := entity.NewTransformContext()

	// Apply params to context if provided
	if len(params) > 0 {
		for k, v := range params[0] {
			ctx.Set(k, v)
		}
	}

	return t.Transform(ctx, input)
}

// TransformChain applies multiple transformers in sequence.
// The output of each transformer becomes the input of the next.
//
//	result, err := m.TransformChain([]string{"trim", "upper_case", "slug"}, "  Hello World  ")
//	// result = "hello-world"
func (m *Morpheus) TransformChain(names []string, input any) (any, error) {
	current := input

	for _, name := range names {
		result, err := m.Transform(name, current)
		if err != nil {
			return nil, fmt.Errorf("transformer %q failed: %w", name, err)
		}
		current = result
	}

	return current, nil
}

// EvaluateRules compiles YAML rules and evaluates data against them.
// Returns the modified data and a list of matched rule names.
//
//	ctx := context.Background()
//	rules := []string{`
//	rule: high_value
//	conditions:
//	  - field: total
//	    operator: greater_than
//	    value: 1000
//	transformations:
//	  - field: priority
//	    transformer: set_value
//	    params:
//	      value: high
//	`}
//	result, matched, err := m.EvaluateRules(ctx, rules, data)
func (m *Morpheus) EvaluateRules(ctx context.Context, rules []string, data map[string]any) (map[string]any, []string, error) {
	m.mu.Lock()
	if m.rule == nil {
		cache := m.cache
		if cache == nil {
			cache = memory.NewMemoryCache(1000, 5*time.Minute)
		}
		m.rule = rule.NewRuleEngine(cache, &registryTransformerPort{registry: m.registry})
	}
	m.mu.Unlock()

	if err := m.rule.Compile(ctx, rules); err != nil {
		return nil, nil, fmt.Errorf("failed to compile rules: %w", err)
	}

	return m.rule.Evaluate(ctx, data)
}

// DetectPII scans data for personally identifiable information.
// Returns a list of detections with field paths and PII types.
//
//	detections, err := m.DetectPII(ctx, map[string]any{
//	    "email": "john@example.com",
//	    "ssn":   "123-45-6789",
//	})
func (m *Morpheus) DetectPII(ctx context.Context, data any) ([]port.PIIDetectionResult, error) {
	return m.privacy.detector.DetectPII(ctx, data)
}

// MaskPII detects and masks PII in the data.
//
//	masked, err := m.MaskPII(ctx, map[string]any{
//	    "email": "john@example.com",
//	})
//	// masked["email"] = "j***@example.com"
func (m *Morpheus) MaskPII(ctx context.Context, data any) (any, error) {
	return m.privacy.masker.MaskPII(ctx, data)
}

// Convert converts data between formats.
//
//	yaml, err := m.Convert(jsonData, morpheus.JSON, morpheus.YAML)
func (m *Morpheus) Convert(ctx context.Context, input any, from, to Format) (any, error) {
	return m.converter.Convert(ctx, input, format.Format(from), format.Format(to))
}

// Registry returns the transformer registry for advanced usage
// (registering custom transformers, listing available ones, etc.)
func (m *Morpheus) Registry() *entity.TransformerRegistry {
	return m.registry
}

// RegisterTransformer adds a custom transformer to this instance.
//
//	m.RegisterTransformer(myCustomTransformer)
func (m *Morpheus) RegisterTransformer(t entity.Transformer) error {
	return m.registry.Register(t)
}

// ListTransformers returns all available transformer names.
func (m *Morpheus) ListTransformers() []string {
	return m.registry.List()
}

// Params is a convenience type for passing parameters to transformers.
type Params map[string]any

// Format represents a data format for conversion.
type Format string

const (
	JSON Format = "json"
	YAML Format = "yaml"
	XML  Format = "xml"
)

// registryTransformerPort adapts TransformerRegistry to the TransformerPort interface
// so the rule engine can apply registered transformers.
type registryTransformerPort struct {
	registry *entity.TransformerRegistry
}

func (r *registryTransformerPort) Transform(ctx context.Context, name string, value any, params map[string]any) (any, error) {
	t, err := r.registry.Get(name)
	if err != nil {
		return nil, err
	}
	tctx := entity.NewTransformContext()
	for k, v := range params {
		tctx.Set(k, v)
	}
	return t.Transform(tctx, value)
}

func (r *registryTransformerPort) CanTransform(name string) bool {
	_, err := r.registry.Get(name)
	return err == nil
}

func (r *registryTransformerPort) List() []string {
	return r.registry.List()
}

// Closeable is an optional interface that adapters can implement for graceful shutdown.
// If a cache or metrics adapter implements this, Shutdown() will call Close().
type Closeable interface {
	Close() error
}

// Shutdown gracefully shuts down all adapters that support it.
// Call this when your application is terminating.
//
//	m := morpheus.New(morpheus.WithCache(redisCache))
//	defer m.Shutdown()
func (m *Morpheus) Shutdown() error {
	m.mu.Lock()
	defer m.mu.Unlock()

	var errs []string

	if c, ok := m.cache.(Closeable); ok {
		if err := c.Close(); err != nil {
			errs = append(errs, fmt.Sprintf("cache shutdown: %v", err))
		}
	}

	if c, ok := m.metrics.(Closeable); ok {
		if err := c.Close(); err != nil {
			errs = append(errs, fmt.Sprintf("metrics shutdown: %v", err))
		}
	}

	if len(errs) > 0 {
		return fmt.Errorf("shutdown errors: %s", strings.Join(errs, "; "))
	}
	return nil
}
