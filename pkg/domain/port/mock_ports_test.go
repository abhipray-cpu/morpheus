// pkg/domain/port/mock_ports_test.go
package port_test

import (
	"context"
	"testing"
	"time"

	"github.com/abhipray-cpu/morpheus/pkg/domain/entity"
	"github.com/abhipray-cpu/morpheus/pkg/domain/port"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

// MockQueuePort mocks QueuePort interface
type MockQueuePort struct {
	mock.Mock
}

func (m *MockQueuePort) Enqueue(ctx context.Context, job *entity.Job) error {
	args := m.Called(ctx, job)
	return args.Error(0)
}

func (m *MockQueuePort) Dequeue(ctx context.Context, priority entity.Priority) (*entity.Job, error) {
	args := m.Called(ctx, priority)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*entity.Job), args.Error(1)
}

func (m *MockQueuePort) GetDepth(priority entity.Priority) int {
	args := m.Called(priority)
	return args.Int(0)
}

func (m *MockQueuePort) GetStats() *port.QueueStats {
	args := m.Called()
	if args.Get(0) == nil {
		return nil
	}
	return args.Get(0).(*port.QueueStats)
}

func (m *MockQueuePort) Start(ctx context.Context) error {
	args := m.Called(ctx)
	return args.Error(0)
}

func (m *MockQueuePort) Stop(ctx context.Context) error {
	args := m.Called(ctx)
	return args.Error(0)
}

// MockCachePort mocks CachePort interface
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
	if args.Get(0) == nil {
		return nil
	}
	return args.Get(0).(*port.CacheStats)
}

// MockMetricsPort mocks MetricsPort interface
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

// MockEnrichmentPort mocks EnrichmentPort interface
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

// MockStoragePort mocks StoragePort interface
type MockStoragePort struct {
	mock.Mock
}

func (m *MockStoragePort) Save(ctx context.Context, key string, data any) error {
	args := m.Called(ctx, key, data)
	return args.Error(0)
}

func (m *MockStoragePort) Load(ctx context.Context, key string) (any, error) {
	args := m.Called(ctx, key)
	return args.Get(0), args.Error(1)
}

func (m *MockStoragePort) Delete(ctx context.Context, key string) error {
	args := m.Called(ctx, key)
	return args.Error(0)
}

func (m *MockStoragePort) List(ctx context.Context, prefix string) ([]string, error) {
	args := m.Called(ctx, prefix)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]string), args.Error(1)
}

// Port interface tests
func TestQueuePort_Interface_Exists(t *testing.T) {
	mock := new(MockQueuePort)
	var _ port.QueuePort = mock
	assert.NotNil(t, mock)
}

func TestCachePort_Interface_Exists(t *testing.T) {
	mock := new(MockCachePort)
	var _ port.CachePort = mock
	assert.NotNil(t, mock)
}

func TestMetricsPort_Interface_Exists(t *testing.T) {
	mock := new(MockMetricsPort)
	var _ port.MetricsPort = mock
	assert.NotNil(t, mock)
}

func TestEnrichmentPort_Interface_Exists(t *testing.T) {
	mock := new(MockEnrichmentPort)
	var _ port.EnrichmentPort = mock
	assert.NotNil(t, mock)
}

func TestStoragePort_Interface_Exists(t *testing.T) {
	mock := new(MockStoragePort)
	var _ port.StoragePort = mock
	assert.NotNil(t, mock)
}
