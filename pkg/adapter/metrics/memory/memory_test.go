package memory

import (
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestMemoryMetrics_RecordDuration tests duration recording
func TestMemoryMetrics_RecordDuration(t *testing.T) {
	m := NewMemoryMetrics()

	m.RecordDuration("operation_a", 100*time.Millisecond)
	m.RecordDuration("operation_a", 200*time.Millisecond)
	m.RecordDuration("operation_b", 50*time.Millisecond)

	stats := m.GetStats()
	require.NotNil(t, stats)

	assert.Equal(t, int64(2), stats.OperationCounts["operation_a"])
	assert.Equal(t, int64(1), stats.OperationCounts["operation_b"])
	assert.Equal(t, 300*time.Millisecond, stats.OperationTotalDuration["operation_a"])
	assert.Equal(t, 50*time.Millisecond, stats.OperationTotalDuration["operation_b"])
}

// TestMemoryMetrics_IncrementCounter tests counter increment
func TestMemoryMetrics_IncrementCounter(t *testing.T) {
	m := NewMemoryMetrics()

	m.IncrementCounter("requests_total", 5)
	m.IncrementCounter("requests_total", 3)
	m.IncrementCounter("errors_total", 1)

	stats := m.GetStats()
	require.NotNil(t, stats)

	assert.Equal(t, int64(8), stats.Counters["requests_total"])
	assert.Equal(t, int64(1), stats.Counters["errors_total"])
}

// TestMemoryMetrics_SetGauge tests gauge setting
func TestMemoryMetrics_SetGauge(t *testing.T) {
	m := NewMemoryMetrics()

	m.SetGauge("memory_usage", 512.5)
	m.SetGauge("cpu_usage", 75.2)
	m.SetGauge("memory_usage", 614.3) // Override

	stats := m.GetStats()
	require.NotNil(t, stats)

	assert.Equal(t, 614.3, stats.Gauges["memory_usage"])
	assert.Equal(t, 75.2, stats.Gauges["cpu_usage"])
}

// TestMemoryMetrics_RecordHistogram tests histogram recording
func TestMemoryMetrics_RecordHistogram(t *testing.T) {
	m := NewMemoryMetrics()

	m.RecordHistogram("response_time_ms", 100.0)
	m.RecordHistogram("response_time_ms", 150.0)
	m.RecordHistogram("response_time_ms", 120.0)
	m.RecordHistogram("latency_ms", 50.0)

	stats := m.GetStats()
	require.NotNil(t, stats)

	assert.Equal(t, int64(3), stats.HistogramCounts["response_time_ms"])
	assert.Equal(t, int64(1), stats.HistogramCounts["latency_ms"])
	assert.Equal(t, 370.0, stats.HistogramSums["response_time_ms"])
	assert.Equal(t, 50.0, stats.HistogramSums["latency_ms"])
}

// TestMemoryMetrics_ConcurrentRecording tests thread-safe concurrent operations
func TestMemoryMetrics_ConcurrentRecording(t *testing.T) {
	m := NewMemoryMetrics()
	goroutines := 10
	opsPerGoroutine := 100

	var wg sync.WaitGroup
	wg.Add(goroutines)

	for g := 0; g < goroutines; g++ {
		go func() {
			defer wg.Done()
			for i := 0; i < opsPerGoroutine; i++ {
				m.IncrementCounter("concurrent_ops", 1)
				m.RecordDuration("concurrent_duration", 10*time.Millisecond)
				m.SetGauge("concurrent_gauge", float64(i))
				m.RecordHistogram("concurrent_histogram", float64(i*10))
			}
		}()
	}

	wg.Wait()

	stats := m.GetStats()
	require.NotNil(t, stats)

	expectedCount := int64(goroutines * opsPerGoroutine)
	assert.Equal(t, expectedCount, stats.Counters["concurrent_ops"])
	assert.Equal(t, expectedCount, stats.OperationCounts["concurrent_duration"])
	assert.Equal(t, expectedCount, stats.HistogramCounts["concurrent_histogram"])
}

// TestMemoryMetrics_Reset tests metrics reset
func TestMemoryMetrics_Reset(t *testing.T) {
	m := NewMemoryMetrics()

	m.IncrementCounter("test", 5)
	m.SetGauge("test_gauge", 42.0)
	m.RecordHistogram("test_hist", 100.0)

	stats := m.GetStats()
	require.NotNil(t, stats)
	require.Greater(t, len(stats.Counters), 0)

	m.Reset()

	statsAfterReset := m.GetStats()
	assert.Equal(t, 0, len(statsAfterReset.Counters))
	assert.Equal(t, 0, len(statsAfterReset.Gauges))
	assert.Equal(t, 0, len(statsAfterReset.HistogramCounts))
}

// TestMemoryMetrics_GetAverageDuration tests average duration calculation
func TestMemoryMetrics_GetAverageDuration(t *testing.T) {
	m := NewMemoryMetrics()

	m.RecordDuration("op", 100*time.Millisecond)
	m.RecordDuration("op", 200*time.Millisecond)
	m.RecordDuration("op", 300*time.Millisecond)

	avg, count := m.GetAverageDuration("op")
	assert.Equal(t, int64(3), count)
	assert.Equal(t, 200*time.Millisecond, avg)

	// Non-existent operation
	avg, count = m.GetAverageDuration("nonexistent")
	assert.Equal(t, int64(0), count)
	assert.Equal(t, 0*time.Millisecond, avg)
}

// TestMemoryMetrics_GetHistogramStats tests histogram statistics
func TestMemoryMetrics_GetHistogramStats(t *testing.T) {
	m := NewMemoryMetrics()

	values := []float64{10, 20, 30, 40, 50}
	for _, v := range values {
		m.RecordHistogram("test_hist", v)
	}

	count, sum, min, max := m.GetHistogramStats("test_hist")
	assert.Equal(t, int64(5), count)
	assert.Equal(t, 150.0, sum)
	assert.Equal(t, 10.0, min)
	assert.Equal(t, 50.0, max)
}

// TestMemoryMetrics_ZeroValues tests handling of zero/empty metrics
func TestMemoryMetrics_ZeroValues(t *testing.T) {
	m := NewMemoryMetrics()

	m.IncrementCounter("zero_counter", 0)
	m.SetGauge("zero_gauge", 0.0)
	m.RecordDuration("zero_duration", 0*time.Millisecond)
	m.RecordHistogram("zero_histogram", 0.0)

	stats := m.GetStats()
	assert.Equal(t, int64(0), stats.Counters["zero_counter"])
	assert.Equal(t, 0.0, stats.Gauges["zero_gauge"])
}

// TestMemoryMetrics_MultipleOperationsPerMetric tests multiple metrics stored
func TestMemoryMetrics_MultipleOperationsPerMetric(t *testing.T) {
	m := NewMemoryMetrics()

	operations := []string{"op1", "op2", "op3", "op4", "op5"}
	for _, op := range operations {
		m.RecordDuration(op, time.Duration(len(op)*100)*time.Millisecond)
	}

	stats := m.GetStats()
	assert.Equal(t, 5, len(stats.OperationCounts))
	assert.Equal(t, 5, len(stats.OperationTotalDuration))
}
