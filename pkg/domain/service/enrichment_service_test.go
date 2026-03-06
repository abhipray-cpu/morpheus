// pkg/domain/service/enrichment_service_test.go
package service_test

import (
	"context"
	"testing"

	"github.com/abhipray-cpu/morpheus/pkg/domain/service"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

type MockEnrichmentPort struct {
	mock.Mock
}

func (m *MockEnrichmentPort) Enrich(ctx context.Context, key string, data map[string]any) (map[string]any, error) {
	args := m.Called(ctx, key, data)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(map[string]any), args.Error(1)
}

func (m *MockEnrichmentPort) BatchEnrich(ctx context.Context, keys []string, data []map[string]any) ([]map[string]any, error) {
	args := m.Called(ctx, keys, data)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]map[string]any), args.Error(1)
}

func (m *MockEnrichmentPort) IsAvailable(ctx context.Context) bool {
	args := m.Called(ctx)
	return args.Bool(0)
}

func TestEnrichmentService_Enrich_ChecksAvailability(t *testing.T) {
	mockEnrichment := new(MockEnrichmentPort)
	mockMetrics := new(MockMetricsPort)

	mockEnrichment.On("IsAvailable", mock.Anything).Return(false)
	mockMetrics.On("RecordDuration", mock.Anything, mock.Anything).Return()
	mockMetrics.On("IncrementCounter", mock.Anything, mock.Anything).Return()

	svc := service.NewEnrichmentService(mockEnrichment, mockMetrics)
	result, err := svc.Enrich(context.Background(), "key1", map[string]any{})

	assert.Nil(t, result)
	assert.Error(t, err)
}

func TestEnrichmentService_Enrich_EnrichesData(t *testing.T) {
	mockEnrichment := new(MockEnrichmentPort)
	mockMetrics := new(MockMetricsPort)

	enriched := map[string]any{"enriched": true}
	mockEnrichment.On("IsAvailable", mock.Anything).Return(true)
	mockEnrichment.On("Enrich", mock.Anything, "key1", mock.Anything).Return(enriched, nil)
	mockMetrics.On("IncrementCounter", mock.Anything, mock.Anything).Return()
	mockMetrics.On("RecordDuration", mock.Anything, mock.Anything).Return()

	svc := service.NewEnrichmentService(mockEnrichment, mockMetrics)
	result, err := svc.Enrich(context.Background(), "key1", map[string]any{})

	assert.NoError(t, err)
	assert.Equal(t, enriched, result)
	mockMetrics.AssertCalled(t, "IncrementCounter", "enrichments_successful", int64(1))
}

func TestEnrichmentService_BatchEnrich_EnrichesMultiple(t *testing.T) {
	mockEnrichment := new(MockEnrichmentPort)
	mockMetrics := new(MockMetricsPort)

	keys := []string{"k1", "k2", "k3"}
	data := []map[string]any{
		{"v": 1},
		{"v": 2},
		{"v": 3},
	}
	enriched := []map[string]any{
		{"enriched": true},
		{"enriched": true},
		{"enriched": true},
	}

	mockEnrichment.On("BatchEnrich", mock.Anything, keys, data).Return(enriched, nil)
	mockMetrics.On("IncrementCounter", mock.Anything, mock.Anything).Return()
	mockMetrics.On("RecordDuration", mock.Anything, mock.Anything).Return()
	mockMetrics.On("RecordHistogram", mock.Anything, mock.Anything).Return()

	svc := service.NewEnrichmentService(mockEnrichment, mockMetrics)
	result, err := svc.BatchEnrich(context.Background(), keys, data)

	assert.NoError(t, err)
	assert.Equal(t, enriched, result)
	mockMetrics.AssertCalled(t, "IncrementCounter", "batch_enrichments_successful", int64(1))
}

func TestEnrichmentService_BatchEnrich_RejectsEmpty(t *testing.T) {
	mockEnrichment := new(MockEnrichmentPort)
	mockMetrics := new(MockMetricsPort)

	mockMetrics.On("RecordDuration", mock.Anything, mock.Anything).Return()
	mockMetrics.On("IncrementCounter", mock.Anything, mock.Anything).Return()
	mockMetrics.On("RecordHistogram", mock.Anything, mock.Anything).Return()

	svc := service.NewEnrichmentService(mockEnrichment, mockMetrics)
	result, err := svc.BatchEnrich(context.Background(), []string{}, []map[string]any{})

	assert.Nil(t, result)
	assert.Error(t, err)
}
