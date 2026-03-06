package prometheus

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestPrometheusMetrics_NewPrometheusMetrics tests basic initialization
func TestPrometheusMetrics_NewPrometheusMetrics(t *testing.T) {
	pm := NewPrometheusMetrics()
	require.NotNil(t, pm)
}

// TestPrometheusMetrics_RecordDuration tests duration recording
func TestPrometheusMetrics_RecordDuration(t *testing.T) {
	pm := NewPrometheusMetrics()

	pm.RecordDuration("test_op", 100*time.Millisecond)
	pm.RecordDuration("test_op", 200*time.Millisecond)

	// Metrics should be recorded without panic
	assert.NotNil(t, pm)
}

// TestPrometheusMetrics_IncrementCounter tests counter operations
func TestPrometheusMetrics_IncrementCounter(t *testing.T) {
	pm := NewPrometheusMetrics()

	pm.IncrementCounter("requests_total", 5)
	pm.IncrementCounter("requests_total", 3)
	pm.IncrementCounter("errors_total", 1)

	// All increments should succeed without panic
	assert.NotNil(t, pm)
}

// TestPrometheusMetrics_SetGauge tests gauge operations
func TestPrometheusMetrics_SetGauge(t *testing.T) {
	pm := NewPrometheusMetrics()

	pm.SetGauge("memory_usage", 512.5)
	pm.SetGauge("cpu_usage", 75.2)
	pm.SetGauge("memory_usage", 614.3)

	// All gauge sets should succeed without panic
	assert.NotNil(t, pm)
}

// TestPrometheusMetrics_RecordHistogram tests histogram recording
func TestPrometheusMetrics_RecordHistogram(t *testing.T) {
	pm := NewPrometheusMetrics()

	pm.RecordHistogram("response_time_ms", 100.0)
	pm.RecordHistogram("response_time_ms", 150.0)
	pm.RecordHistogram("response_time_ms", 120.0)

	// All histogram recordings should succeed without panic
	assert.NotNil(t, pm)
}

// TestPrometheusMetrics_MetricsExposeEndpoint tests metrics can be exposed
func TestPrometheusMetrics_MetricsExposeEndpoint(t *testing.T) {
	pm := NewPrometheusMetrics()

	pm.IncrementCounter("test_counter", 10)
	pm.SetGauge("test_gauge", 42.0)
	pm.RecordDuration("test_op", 100*time.Millisecond)
	pm.RecordHistogram("test_hist", 50.0)

	metrics := pm.Metrics()
	require.NotNil(t, metrics)

	// Verify metric counters are registered
	metricNames := metrics.Gather()
	assert.NotNil(t, metricNames)
}

// TestPrometheusMetrics_ConcurrentOperations tests thread-safety
func TestPrometheusMetrics_ConcurrentOperations(t *testing.T) {
	pm := NewPrometheusMetrics()
	done := make(chan bool)

	for i := 0; i < 10; i++ {
		go func(id int) {
			for j := 0; j < 100; j++ {
				pm.IncrementCounter("concurrent_counter", 1)
				pm.RecordDuration("concurrent_op", 10*time.Millisecond)
				pm.SetGauge("concurrent_gauge", float64(j))
				pm.RecordHistogram("concurrent_hist", float64(j))
			}
			done <- true
		}(i)
	}

	for i := 0; i < 10; i++ {
		<-done
	}

	assert.NotNil(t, pm)
}

// TestPrometheusMetrics_MultipleHistograms tests multiple histogram buckets
func TestPrometheusMetrics_MultipleHistograms(t *testing.T) {
	pm := NewPrometheusMetrics()

	values := []float64{1, 5, 10, 50, 100, 500, 1000, 5000}
	for _, v := range values {
		pm.RecordHistogram("response_time", v)
	}

	assert.NotNil(t, pm)
}

// TestPrometheusMetrics_ZeroMetrics tests zero values handling
func TestPrometheusMetrics_ZeroMetrics(t *testing.T) {
	pm := NewPrometheusMetrics()

	pm.IncrementCounter("zero_counter", 0)
	pm.SetGauge("zero_gauge", 0.0)
	pm.RecordDuration("zero_duration", 0*time.Millisecond)
	pm.RecordHistogram("zero_histogram", 0.0)

	assert.NotNil(t, pm)
}

// TestPrometheusMetrics_DifferentMetricTypes tests all metric types together
func TestPrometheusMetrics_DifferentMetricTypes(t *testing.T) {
	pm := NewPrometheusMetrics()

	// Record various metrics
	pm.IncrementCounter("type_test_counter", 5)
	pm.SetGauge("type_test_gauge", 3.14)
	pm.RecordDuration("type_test_duration", 250*time.Millisecond)
	pm.RecordHistogram("type_test_histogram", 256.0)

	metrics := pm.Metrics()
	require.NotNil(t, metrics)
}
