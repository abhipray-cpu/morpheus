package integration

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/abhipray-cpu/morpheus/pkg/adapter/metrics/memory"
	"github.com/abhipray-cpu/morpheus/pkg/domain/entity"
	"github.com/abhipray-cpu/morpheus/pkg/domain/port"
	"github.com/abhipray-cpu/morpheus/pkg/domain/service"
)

// MockEnrichmentPort for testing
type MockEnrichmentPort struct {
	available bool
	data      map[string]any
	err       error
}

func (m *MockEnrichmentPort) Enrich(ctx context.Context, key string, data map[string]any) (map[string]any, error) {
	if m.err != nil {
		return nil, m.err
	}
	result := make(map[string]any)
	for k, v := range data {
		result[k] = v
	}
	for k, v := range m.data {
		result[k] = v
	}
	return result, nil
}

func (m *MockEnrichmentPort) BatchEnrich(ctx context.Context, keys []string, data []map[string]any) ([]map[string]any, error) {
	if m.err != nil {
		return nil, m.err
	}
	result := make([]map[string]any, len(data))
	for i, d := range data {
		result[i] = make(map[string]any)
		for k, v := range d {
			result[i][k] = v
		}
		for k, v := range m.data {
			result[i][k] = v
		}
	}
	return result, nil
}

func (m *MockEnrichmentPort) IsAvailable(ctx context.Context) bool {
	return m.available
}

// TestMetricsIntegration_EnrichmentService_RecordsMetrics tests enrichment service metrics
func TestMetricsIntegration_EnrichmentService_RecordsMetrics(t *testing.T) {
	metricsAdapter := memory.NewMemoryMetrics()
	enricher := &MockEnrichmentPort{
		available: true,
		data:      map[string]any{"enriched": true},
	}

	svc := service.NewEnrichmentService(enricher, metricsAdapter)

	ctx := context.Background()
	result, err := svc.Enrich(ctx, "test_key", map[string]any{"key": "value"})

	require.NoError(t, err)
	require.NotNil(t, result)
	assert.Equal(t, true, result["enriched"])

	stats := metricsAdapter.GetStats()
	assert.Greater(t, stats.OperationCounts["enrichment_operation"], int64(0))
	assert.Equal(t, int64(1), stats.Counters["enrichments_successful"])
}

// TestMetricsIntegration_EnrichmentService_RecordsFailures tests failure metrics
func TestMetricsIntegration_EnrichmentService_RecordsFailures(t *testing.T) {
	metricsAdapter := memory.NewMemoryMetrics()
	enricher := &MockEnrichmentPort{
		available: false,
	}

	svc := service.NewEnrichmentService(enricher, metricsAdapter)

	ctx := context.Background()
	_, err := svc.Enrich(ctx, "test_key", map[string]any{})

	require.Error(t, err)

	stats := metricsAdapter.GetStats()
	assert.Equal(t, int64(1), stats.Counters["enrichments_failed"])
}

// TestMetricsIntegration_EnrichmentService_BatchMetrics tests batch metrics
func TestMetricsIntegration_EnrichmentService_BatchMetrics(t *testing.T) {
	metricsAdapter := memory.NewMemoryMetrics()
	enricher := &MockEnrichmentPort{
		available: true,
		data:      map[string]any{"batch": true},
	}

	svc := service.NewEnrichmentService(enricher, metricsAdapter)

	ctx := context.Background()
	data := []map[string]any{
		{"id": 1},
		{"id": 2},
		{"id": 3},
	}
	result, err := svc.BatchEnrich(ctx, []string{"k1", "k2", "k3"}, data)

	require.NoError(t, err)
	require.Len(t, result, 3)

	stats := metricsAdapter.GetStats()
	assert.Greater(t, stats.OperationCounts["batch_enrichment_operation"], int64(0))
	assert.Equal(t, int64(1), stats.Counters["batch_enrichments_successful"])
	assert.Equal(t, int64(3), int64(stats.HistogramSums["batch_enrichment_size"]))
}

// TestMetricsIntegration_ValidationService_WithoutMetrics tests backward compatibility
func TestMetricsIntegration_ValidationService_WithoutMetrics(t *testing.T) {
	// Without metrics (backward compatible)
	svc := service.NewValidationService()

	err := svc.Validate("valid input")

	require.NoError(t, err)
}

// TestMetricsIntegration_ValidationService_WithMetrics tests with metrics enabled
func TestMetricsIntegration_ValidationService_WithMetrics(t *testing.T) {
	metricsAdapter := memory.NewMemoryMetrics()
	svc := service.NewValidationServiceWithMetrics(metricsAdapter)

	err := svc.Validate("valid input")

	require.NoError(t, err)

	stats := metricsAdapter.GetStats()
	assert.Greater(t, stats.OperationCounts["validation_operation"], int64(0))
	assert.Equal(t, int64(1), stats.Counters["validations_passed"])
}

// TestMetricsIntegration_ValidationService_FailureMetrics tests validation failures
func TestMetricsIntegration_ValidationService_FailureMetrics(t *testing.T) {
	metricsAdapter := memory.NewMemoryMetrics()
	svc := service.NewValidationServiceWithMetrics(metricsAdapter)

	err := svc.Validate(nil)

	require.Error(t, err)

	stats := metricsAdapter.GetStats()
	assert.Equal(t, int64(1), stats.Counters["validations_failed"])
}

// TestMetricsIntegration_ValidationService_ChainMetrics tests chain validation
func TestMetricsIntegration_ValidationService_ChainMetrics(t *testing.T) {
	metricsAdapter := memory.NewMemoryMetrics()
	svc := service.NewValidationServiceWithMetrics(metricsAdapter)

	transformers := []any{
		"transformer1",
		"transformer2",
		"transformer3",
	}
	err := svc.ValidateChain(transformers)

	require.NoError(t, err)

	stats := metricsAdapter.GetStats()
	assert.Greater(t, stats.OperationCounts["chain_validation"], int64(0))
	assert.Equal(t, float64(3), stats.HistogramSums["chain_validator_count"])
}

// TestMetricsIntegration_TransformationService_ExecMetrics tests transform execution metrics
func TestMetricsIntegration_TransformationService_ExecMetrics(t *testing.T) {
	metricsAdapter := memory.NewMemoryMetrics()
	cacheAdapter := NewMockCachePort()

	svc := service.NewTransformationService(cacheAdapter, metricsAdapter)

	transformer := NewMockTransformer("test_transformer")
	ctx := context.Background()

	result := svc.Execute(ctx, transformer, "input_data")

	assert.True(t, result.IsSuccess())

	stats := metricsAdapter.GetStats()
	assert.Equal(t, int64(1), stats.Counters["transformations_total"])
	assert.Greater(t, stats.OperationCounts["transformation"], int64(0))
}

// TestMetricsIntegration_TransformationService_ChainMetrics tests chain execution metrics
func TestMetricsIntegration_TransformationService_ChainMetrics(t *testing.T) {
	metricsAdapter := memory.NewMemoryMetrics()
	cacheAdapter := NewMockCachePort()

	svc := service.NewTransformationService(cacheAdapter, metricsAdapter)

	transformers := []entity.Transformer{
		NewMockTransformer("t1"),
		NewMockTransformer("t2"),
		NewMockTransformer("t3"),
	}

	result := svc.ExecuteChain(context.Background(), transformers, "input_data")

	assert.True(t, result.IsSuccess())

	stats := metricsAdapter.GetStats()
	assert.Greater(t, stats.OperationCounts["transformation_chain_execution"], int64(0))
	assert.Equal(t, float64(3), stats.HistogramSums["chain_transformer_count"])
	assert.Equal(t, int64(3), stats.Counters["transformations_total"])
}

// TestMetricsIntegration_DomainServices_Concurrency tests concurrent operations with metrics
func TestMetricsIntegration_DomainServices_Concurrency(t *testing.T) {
	metricsAdapter := memory.NewMemoryMetrics()
	enricher := &MockEnrichmentPort{
		available: true,
		data:      map[string]any{"enriched": true},
	}

	svc := service.NewEnrichmentService(enricher, metricsAdapter)

	// Concurrent enrichments
	done := make(chan bool, 10)
	for i := 0; i < 10; i++ {
		go func() {
			ctx := context.Background()
			_, _ = svc.Enrich(ctx, "key", map[string]any{"data": "value"})
			done <- true
		}()
	}

	for i := 0; i < 10; i++ {
		<-done
	}

	stats := metricsAdapter.GetStats()
	assert.Equal(t, int64(10), stats.Counters["enrichments_successful"])
	assert.Greater(t, stats.OperationCounts["enrichment_operation"], int64(0))
}

// TestMetricsIntegration_EndToEnd_Pipeline tests complete flow
func TestMetricsIntegration_EndToEnd_Pipeline(t *testing.T) {
	metricsAdapter := memory.NewMemoryMetrics()

	// Services
	enricher := &MockEnrichmentPort{
		available: true,
		data:      map[string]any{"status": "enriched"},
	}
	enrichmentSvc := service.NewEnrichmentService(enricher, metricsAdapter)
	validationSvc := service.NewValidationServiceWithMetrics(metricsAdapter)
	cacheSvc := NewMockCachePort()
	transformationSvc := service.NewTransformationService(cacheSvc, metricsAdapter)

	// Pipeline: Validate → Enrich → Transform
	ctx := context.Background()

	// Step 1: Validate
	err := validationSvc.Validate("test_data")
	require.NoError(t, err)

	// Step 2: Enrich
	enriched, err := enrichmentSvc.Enrich(ctx, "key", map[string]any{"data": "test"})
	require.NoError(t, err)

	// Step 3: Transform
	result := transformationSvc.Execute(ctx, NewMockTransformer("test"), enriched)
	assert.True(t, result.IsSuccess())

	// Verify metrics recorded
	stats := metricsAdapter.GetStats()
	assert.Greater(t, len(stats.OperationCounts), 0)
	assert.Greater(t, len(stats.Counters), 0)
	assert.Equal(t, int64(1), stats.Counters["validations_passed"])
	assert.Equal(t, int64(1), stats.Counters["enrichments_successful"])
}

// MockCachePort for testing
type MockCachePort struct {
	cache map[string]any
}

func NewMockCachePort() port.CachePort {
	return &MockCachePort{
		cache: make(map[string]any),
	}
}

func (m *MockCachePort) Get(ctx context.Context, key string) (any, error) {
	val, exists := m.cache[key]
	if !exists {
		return nil, nil
	}
	return val, nil
}

func (m *MockCachePort) Set(ctx context.Context, key string, value any, ttl time.Duration) error {
	m.cache[key] = value
	return nil
}

func (m *MockCachePort) Delete(ctx context.Context, key string) error {
	delete(m.cache, key)
	return nil
}

func (m *MockCachePort) Clear(ctx context.Context) error {
	m.cache = make(map[string]any)
	return nil
}

func (m *MockCachePort) Stats() *port.CacheStats {
	return &port.CacheStats{
		Hits:      0,
		Misses:    0,
		Evictions: 0,
		Size:      int64(len(m.cache)),
		HitRate:   0.0,
	}
}

// MockTransformer for testing
type MockTransformer struct {
	name string
}

func NewMockTransformer(name string) entity.Transformer {
	return &MockTransformer{name: name}
}

func (m *MockTransformer) Name() string {
	return m.name
}

func (m *MockTransformer) Version() string {
	return "1.0"
}

func (m *MockTransformer) Description() string {
	return "Mock transformer"
}

func (m *MockTransformer) Category() string {
	return "mock"
}

func (m *MockTransformer) Validate(input any) error {
	return nil
}

func (m *MockTransformer) Transform(ctx *entity.TransformContext, input any) (any, error) {
	switch v := input.(type) {
	case string:
		return "transformed_" + v, nil
	case map[string]any:
		result := make(map[string]any)
		for k, val := range v {
			result[k] = val
		}
		result["transformed"] = true
		return result, nil
	default:
		return map[string]any{"value": input, "transformed": true}, nil
	}
}
