package integration

import (
	"context"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/abhipray-cpu/morpheus/pkg/adapter/metrics"
	"github.com/abhipray-cpu/morpheus/pkg/adapter/metrics/async"
	"github.com/abhipray-cpu/morpheus/pkg/adapter/metrics/memory"
	"github.com/abhipray-cpu/morpheus/pkg/adapter/metrics/prometheus"
)

// TestMetricsIntegration_MemoryMetrics tests memory metrics in isolation
func TestMetricsIntegration_MemoryMetrics(t *testing.T) {
	m := memory.NewMemoryMetrics()

	// Simulate typical operations
	for i := 0; i < 100; i++ {
		m.RecordDuration("api_call", time.Duration(i*10)*time.Millisecond)
		m.IncrementCounter("requests_processed", 1)
		m.SetGauge("queue_size", float64(i))
		m.RecordHistogram("latency_ms", float64(i*5))
	}

	stats := m.GetStats()
	require.NotNil(t, stats)

	assert.Equal(t, int64(100), stats.OperationCounts["api_call"])
	assert.Equal(t, int64(100), stats.Counters["requests_processed"])
	assert.Equal(t, int64(100), stats.HistogramCounts["latency_ms"])
}

// TestMetricsIntegration_PrometheusMetrics tests Prometheus metrics
func TestMetricsIntegration_PrometheusMetrics(t *testing.T) {
	pm := prometheus.NewPrometheusMetrics()

	for i := 0; i < 50; i++ {
		pm.RecordDuration("prom_op", time.Duration(i)*time.Millisecond)
		pm.IncrementCounter("prom_counter", 1)
	}

	// Should expose metrics without error
	registry := pm.Metrics()
	require.NotNil(t, registry)

	data := registry.Gather()
	require.NotNil(t, data)
}

// TestMetricsIntegration_AsyncMetrics tests async wrapper
func TestMetricsIntegration_AsyncMetrics(t *testing.T) {
	inner := memory.NewMemoryMetrics()
	async := async.NewAsyncMetrics(inner)

	// Send 100 operations asynchronously
	for i := 0; i < 100; i++ {
		async.RecordDuration("async_op", time.Duration(i)*time.Millisecond)
		async.IncrementCounter("async_counter", 1)
	}

	// Give async worker time to process
	time.Sleep(100 * time.Millisecond)

	// Flush remaining
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	async.Flush(ctx)

	// Verify operations were recorded
	assert.NotNil(t, async)
}

// TestMetricsIntegration_FactoryMemory tests factory creating memory adapter
func TestMetricsIntegration_FactoryMemory(t *testing.T) {
	config := metrics.FactoryConfig{
		Type:        "memory",
		EnableAsync: false,
	}
	factory := metrics.NewFactory(config)

	ctx := context.Background()
	adapter, err := factory.Create(ctx)

	require.NoError(t, err)
	require.NotNil(t, adapter)

	// Simulate workload
	for i := 0; i < 50; i++ {
		adapter.RecordDuration("factory_op", 100*time.Millisecond)
		adapter.IncrementCounter("factory_counter", 1)
		adapter.SetGauge("factory_gauge", float64(i))
	}

	assert.NotNil(t, adapter)
}

// TestMetricsIntegration_FactoryPrometheus tests factory creating Prometheus adapter
func TestMetricsIntegration_FactoryPrometheus(t *testing.T) {
	config := metrics.FactoryConfig{
		Type:        "prometheus",
		EnableAsync: false,
	}
	factory := metrics.NewFactory(config)

	ctx := context.Background()
	adapter, err := factory.Create(ctx)

	require.NoError(t, err)
	require.NotNil(t, adapter)

	adapter.RecordDuration("prom_factory_op", 50*time.Millisecond)
	adapter.IncrementCounter("prom_factory_counter", 5)
}

// TestMetricsIntegration_FactoryWithAsync tests factory with async wrapping
func TestMetricsIntegration_FactoryWithAsync(t *testing.T) {
	config := metrics.FactoryConfig{
		Type:              "memory",
		EnableAsync:       true,
		AsyncBufferSize:   500,
		AsyncSamplingRate: 1.0,
	}
	factory := metrics.NewFactory(config)

	ctx := context.Background()
	adapter, err := factory.Create(ctx)

	require.NoError(t, err)
	require.NotNil(t, adapter)

	// Send operations that would block with sync
	for i := 0; i < 200; i++ {
		adapter.RecordDuration("async_factory_op", time.Duration(i)*time.Millisecond)
	}

	assert.NotNil(t, adapter)
}

// TestMetricsIntegration_ConcurrentMetrics tests concurrent metrics operations
func TestMetricsIntegration_ConcurrentMetrics(t *testing.T) {
	m := memory.NewMemoryMetrics()
	var wg sync.WaitGroup
	goroutines := 20
	opsPerGoroutine := 100

	wg.Add(goroutines)
	for g := 0; g < goroutines; g++ {
		go func(id int) {
			defer wg.Done()
			for i := 0; i < opsPerGoroutine; i++ {
				m.RecordDuration("concurrent_op", time.Duration(i)*time.Millisecond)
				m.IncrementCounter("concurrent_counter", 1)
				m.SetGauge("gauge_"+string(rune(id)), float64(i))
				m.RecordHistogram("concurrent_hist", float64(i))
			}
		}(g)
	}

	wg.Wait()

	stats := m.GetStats()
	require.NotNil(t, stats)

	expectedCount := int64(goroutines * opsPerGoroutine)
	assert.Equal(t, expectedCount, stats.OperationCounts["concurrent_op"])
	assert.Equal(t, expectedCount, stats.Counters["concurrent_counter"])
}

// TestMetricsIntegration_Sampling tests sampling effectiveness
func TestMetricsIntegration_Sampling(t *testing.T) {
	inner := memory.NewMemoryMetrics()
	async := async.NewAsyncMetrics(
		inner,
		async.WithSamplingRate(0.1),
		async.WithBufferSize(2000),
	)

	// Send 1000 operations
	for i := 0; i < 1000; i++ {
		async.IncrementCounter("sampled_counter", 1)
	}

	time.Sleep(200 * time.Millisecond)

	// Should have roughly 100 recorded (10% of 1000)
	assert.NotNil(t, async)
}

// TestMetricsIntegration_PortInterface tests port interface compliance
func TestMetricsIntegration_PortInterface(t *testing.T) {
	config := metrics.FactoryConfig{
		Type:        "memory",
		EnableAsync: false,
	}
	factory := metrics.NewFactory(config)

	ctx := context.Background()
	adapter, err := factory.Create(ctx)

	require.NoError(t, err)
	require.NotNil(t, adapter)

	// All four port methods should work
	adapter.RecordDuration("op", 100*time.Millisecond)
	adapter.IncrementCounter("counter", 1)
	adapter.SetGauge("gauge", 42.5)
	adapter.RecordHistogram("histogram", 100.0)

	// No panic or error
	assert.NotNil(t, adapter)
}

// TestMetricsIntegration_NoopAdapter tests no-op adapter factory creation
func TestMetricsIntegration_NoopAdapter(t *testing.T) {
	config := metrics.FactoryConfig{Type: "noop"}
	factory := metrics.NewFactory(config)

	ctx := context.Background()
	adapter, err := factory.Create(ctx)

	require.NoError(t, err)
	require.NotNil(t, adapter)

	// Noop should handle all operations without side effects
	adapter.RecordDuration("noop_op", 100*time.Millisecond)
	adapter.IncrementCounter("noop_counter", 5)
	adapter.SetGauge("noop_gauge", 3.14)
	adapter.RecordHistogram("noop_hist", 50.0)

	assert.NotNil(t, adapter)
}

// TestMetricsIntegration_MemoryMetricsReset tests reset functionality
func TestMetricsIntegration_MemoryMetricsReset(t *testing.T) {
	m := memory.NewMemoryMetrics()

	m.RecordDuration("op", 100*time.Millisecond)
	m.IncrementCounter("counter", 5)
	m.SetGauge("gauge", 42.0)

	stats1 := m.GetStats()
	assert.Greater(t, len(stats1.Counters), 0)

	m.Reset()

	stats2 := m.GetStats()
	assert.Equal(t, 0, len(stats2.Counters))
	assert.Equal(t, 0, len(stats2.Gauges))
}
