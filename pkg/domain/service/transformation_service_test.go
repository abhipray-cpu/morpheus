// pkg/domain/service/transformation_service_test.go
package service_test

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/abhipray-cpu/morpheus/pkg/domain/entity"
	"github.com/abhipray-cpu/morpheus/pkg/domain/port"
	"github.com/abhipray-cpu/morpheus/pkg/domain/service"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

// Use mocks from port package
type MockCachePort struct {
	mock.Mock
}

func (m *MockCachePort) Get(ctx context.Context, key string) (any, error) {
	args := m.Called(ctx, key)
	return args.Get(0), args.Error(1)
}

func (m *MockCachePort) Set(ctx context.Context, key string, value any, ttl time.Duration) error {
	args := m.Called(ctx, key, value, ttl)
	return args.Error(0)
}

func (m *MockCachePort) Delete(ctx context.Context, key string) error {
	args := m.Called(ctx, key)
	return args.Error(0)
}

func (m *MockCachePort) Clear(ctx context.Context) error {
	args := m.Called(ctx)
	return args.Error(0)
}

func (m *MockCachePort) Stats() *port.CacheStats {
	args := m.Called()
	fmt.Println(args...)
	return nil
}

type MockMetricsPort struct {
	mock.Mock
}

func (m *MockMetricsPort) RecordDuration(operation string, duration time.Duration) {
	m.Called(operation, duration)
}

func (m *MockMetricsPort) IncrementCounter(metric string, value int64) {
	m.Called(metric, value)
}

func (m *MockMetricsPort) SetGauge(metric string, value float64) {
	m.Called(metric, value)
}

func (m *MockMetricsPort) RecordHistogram(metric string, value float64) {
	m.Called(metric, value)
}

// Tests
func TestTransformationService_NewService_CreatesInstance(t *testing.T) {
	mockCache := new(MockCachePort)
	mockMetrics := new(MockMetricsPort)

	svc := service.NewTransformationService(mockCache, mockMetrics)

	assert.NotNil(t, svc)
}

func TestTransformationService_Execute_ChecksCacheFirst(t *testing.T) {
	mockCache := new(MockCachePort)
	mockMetrics := new(MockMetricsPort)

	// Transformer
	transformer := entity.NewUpperCaseTransformer()
	input := "hello"

	// Cache hit
	mockCache.On("Get", mock.Anything, mock.Anything).Return("HELLO", nil)
	mockMetrics.On("IncrementCounter", mock.Anything, mock.Anything).Return()
	mockMetrics.On("RecordDuration", mock.Anything, mock.Anything).Return()

	svc := service.NewTransformationService(mockCache, mockMetrics)
	result := svc.Execute(context.Background(), transformer, input)

	assert.NotNil(t, result)
	assert.True(t, result.IsSuccess())
	assert.True(t, result.Metrics.CacheHit)
	mockCache.AssertCalled(t, "Get", mock.Anything, mock.Anything)
}

func TestTransformationService_Execute_ProcessesOnCacheMiss(t *testing.T) {
	mockCache := new(MockCachePort)
	mockMetrics := new(MockMetricsPort)

	transformer := entity.NewUpperCaseTransformer()
	input := "hello"

	// Cache miss
	mockCache.On("Get", mock.Anything, mock.Anything).Return(nil, nil)
	mockCache.On("Set", mock.Anything, mock.Anything, mock.Anything, mock.Anything).Return(nil)
	mockMetrics.On("IncrementCounter", mock.Anything, mock.Anything).Return()
	mockMetrics.On("RecordDuration", mock.Anything, mock.Anything).Return()

	svc := service.NewTransformationService(mockCache, mockMetrics)
	result := svc.Execute(context.Background(), transformer, input)

	assert.NotNil(t, result)
	assert.True(t, result.IsSuccess())
	assert.False(t, result.Metrics.CacheHit)
	mockCache.AssertCalled(t, "Set", mock.Anything, mock.Anything, mock.Anything, mock.Anything)
}

func TestTransformationService_Execute_ValidatesInput(t *testing.T) {
	mockCache := new(MockCachePort)
	mockMetrics := new(MockMetricsPort)

	transformer := entity.NewUpperCaseTransformer()

	mockMetrics.On("RecordDuration", mock.Anything, mock.Anything).Return()
	mockMetrics.On("IncrementCounter", mock.Anything, mock.Anything).Return()

	svc := service.NewTransformationService(mockCache, mockMetrics)
	result := svc.Execute(context.Background(), transformer, 123) // Invalid input

	assert.NotNil(t, result)
	assert.False(t, result.IsSuccess())
	assert.NotNil(t, result.Error)
}

func TestTransformationService_Execute_RecordsMetrics(t *testing.T) {
	mockCache := new(MockCachePort)
	mockMetrics := new(MockMetricsPort)

	transformer := entity.NewUpperCaseTransformer()
	input := "hello"

	mockCache.On("Get", mock.Anything, mock.Anything).Return(nil, nil)
	mockCache.On("Set", mock.Anything, mock.Anything, mock.Anything, mock.Anything).Return(nil)
	mockMetrics.On("IncrementCounter", mock.Anything, mock.Anything).Return()
	mockMetrics.On("RecordDuration", mock.Anything, mock.Anything).Return()

	svc := service.NewTransformationService(mockCache, mockMetrics)
	svc.Execute(context.Background(), transformer, input)

	mockMetrics.AssertCalled(t, "RecordDuration", mock.Anything, mock.Anything)
}

func TestTransformationService_ExecuteChain_AppliesTransformersInOrder(t *testing.T) {
	mockCache := new(MockCachePort)
	mockMetrics := new(MockMetricsPort)

	transformers := []entity.Transformer{
		entity.NewTrimTransformer(),
		entity.NewUpperCaseTransformer(),
	}
	input := "  hello  "

	mockCache.On("Get", mock.Anything, mock.Anything).Return(nil, nil)
	mockCache.On("Set", mock.Anything, mock.Anything, mock.Anything, mock.Anything).Return(nil)
	mockMetrics.On("IncrementCounter", mock.Anything, mock.Anything).Return()
	mockMetrics.On("RecordDuration", mock.Anything, mock.Anything).Return()
	mockMetrics.On("RecordHistogram", mock.Anything, mock.Anything).Return()

	svc := service.NewTransformationService(mockCache, mockMetrics)
	result := svc.ExecuteChain(context.Background(), transformers, input)

	assert.NotNil(t, result)
	assert.True(t, result.IsSuccess())
	assert.Equal(t, 2, result.Metrics.TransformCount)
}

func TestTransformationService_ExecuteChain_StopsOnError(t *testing.T) {
	mockCache := new(MockCachePort)
	mockMetrics := new(MockMetricsPort)

	transformers := []entity.Transformer{
		entity.NewUpperCaseTransformer(),
	}
	input := 123 // Invalid input

	mockMetrics.On("RecordDuration", mock.Anything, mock.Anything).Return()
	mockMetrics.On("RecordHistogram", mock.Anything, mock.Anything).Return()
	mockMetrics.On("IncrementCounter", mock.Anything, mock.Anything).Return()

	svc := service.NewTransformationService(mockCache, mockMetrics)
	result := svc.ExecuteChain(context.Background(), transformers, input)

	assert.NotNil(t, result)
	assert.False(t, result.IsSuccess())
}
