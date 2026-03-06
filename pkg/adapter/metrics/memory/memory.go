package memory

import (
	"sync"
	"time"

	"github.com/abhipray-cpu/morpheus/pkg/domain/port"
)

// OperationStats holds statistics for a single operation
type OperationStats struct {
	Count         int64
	TotalDuration time.Duration
	MinDuration   time.Duration
	MaxDuration   time.Duration
}

// HistogramStats holds histogram statistics
type HistogramStats struct {
	Count int64
	Sum   float64
	Min   float64
	Max   float64
}

// MetricsSnapshot represents a snapshot of all metrics
type MetricsSnapshot struct {
	Counters               map[string]int64
	Gauges                 map[string]float64
	OperationCounts        map[string]int64
	OperationTotalDuration map[string]time.Duration
	OperationMinDuration   map[string]time.Duration
	OperationMaxDuration   map[string]time.Duration
	HistogramCounts        map[string]int64
	HistogramSums          map[string]float64
	HistogramMins          map[string]float64
	HistogramMaxs          map[string]float64
	LastResetTime          time.Time
	MetricsCollectedCount  int64
}

// MemoryMetrics implements port.MetricsPort with in-memory storage
type MemoryMetrics struct {
	mu                    sync.RWMutex
	counters              map[string]int64
	gauges                map[string]float64
	operationStats        map[string]*OperationStats
	histogramCounts       map[string]int64
	histogramSums         map[string]float64
	histogramMins         map[string]float64
	histogramMaxs         map[string]float64
	metricsCollectedCount int64
	lastResetTime         time.Time
}

// NewMemoryMetrics creates a new in-memory metrics collector
func NewMemoryMetrics() *MemoryMetrics {
	return &MemoryMetrics{
		counters:        make(map[string]int64),
		gauges:          make(map[string]float64),
		operationStats:  make(map[string]*OperationStats),
		histogramCounts: make(map[string]int64),
		histogramSums:   make(map[string]float64),
		histogramMins:   make(map[string]float64),
		histogramMaxs:   make(map[string]float64),
		lastResetTime:   time.Now(),
	}
}

// RecordDuration implements port.MetricsPort
func (m *MemoryMetrics) RecordDuration(operation string, duration time.Duration) {
	m.mu.Lock()
	defer m.mu.Unlock()

	stats, exists := m.operationStats[operation]
	if !exists {
		stats = &OperationStats{
			MinDuration: duration,
			MaxDuration: duration,
		}
		m.operationStats[operation] = stats
	}

	stats.Count++
	stats.TotalDuration += duration

	if duration < stats.MinDuration {
		stats.MinDuration = duration
	}
	if duration > stats.MaxDuration {
		stats.MaxDuration = duration
	}

	m.metricsCollectedCount++
}

// IncrementCounter implements port.MetricsPort
func (m *MemoryMetrics) IncrementCounter(metric string, value int64) {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.counters[metric] += value
	m.metricsCollectedCount++
}

// SetGauge implements port.MetricsPort
func (m *MemoryMetrics) SetGauge(metric string, value float64) {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.gauges[metric] = value
	m.metricsCollectedCount++
}

// RecordHistogram implements port.MetricsPort
func (m *MemoryMetrics) RecordHistogram(metric string, value float64) {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.histogramCounts[metric]++
	m.histogramSums[metric] += value

	min, hasMin := m.histogramMins[metric]
	if !hasMin || value < min {
		m.histogramMins[metric] = value
	}

	max, hasMax := m.histogramMaxs[metric]
	if !hasMax || value > max {
		m.histogramMaxs[metric] = value
	}

	m.metricsCollectedCount++
}

// GetStats returns a snapshot of all metrics
func (m *MemoryMetrics) GetStats() *MetricsSnapshot {
	m.mu.RLock()
	defer m.mu.RUnlock()

	// Deep copy counters
	counters := make(map[string]int64)
	for k, v := range m.counters {
		counters[k] = v
	}

	// Deep copy gauges
	gauges := make(map[string]float64)
	for k, v := range m.gauges {
		gauges[k] = v
	}

	// Deep copy operation stats
	opCounts := make(map[string]int64)
	opTotals := make(map[string]time.Duration)
	opMins := make(map[string]time.Duration)
	opMaxs := make(map[string]time.Duration)
	for k, v := range m.operationStats {
		opCounts[k] = v.Count
		opTotals[k] = v.TotalDuration
		opMins[k] = v.MinDuration
		opMaxs[k] = v.MaxDuration
	}

	// Deep copy histogram data
	histCounts := make(map[string]int64)
	histSums := make(map[string]float64)
	histMins := make(map[string]float64)
	histMaxs := make(map[string]float64)
	for k, v := range m.histogramCounts {
		histCounts[k] = v
		histSums[k] = m.histogramSums[k]
		histMins[k] = m.histogramMins[k]
		histMaxs[k] = m.histogramMaxs[k]
	}

	return &MetricsSnapshot{
		Counters:               counters,
		Gauges:                 gauges,
		OperationCounts:        opCounts,
		OperationTotalDuration: opTotals,
		OperationMinDuration:   opMins,
		OperationMaxDuration:   opMaxs,
		HistogramCounts:        histCounts,
		HistogramSums:          histSums,
		HistogramMins:          histMins,
		HistogramMaxs:          histMaxs,
		LastResetTime:          m.lastResetTime,
		MetricsCollectedCount:  m.metricsCollectedCount,
	}
}

// Reset clears all metrics
func (m *MemoryMetrics) Reset() {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.counters = make(map[string]int64)
	m.gauges = make(map[string]float64)
	m.operationStats = make(map[string]*OperationStats)
	m.histogramCounts = make(map[string]int64)
	m.histogramSums = make(map[string]float64)
	m.histogramMins = make(map[string]float64)
	m.histogramMaxs = make(map[string]float64)
	m.metricsCollectedCount = 0
	m.lastResetTime = time.Now()
}

// GetAverageDuration returns average duration for an operation
func (m *MemoryMetrics) GetAverageDuration(operation string) (time.Duration, int64) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	stats, exists := m.operationStats[operation]
	if !exists || stats.Count == 0 {
		return 0, 0
	}

	return stats.TotalDuration / time.Duration(stats.Count), stats.Count
}

// GetHistogramStats returns histogram statistics
func (m *MemoryMetrics) GetHistogramStats(metric string) (count int64, sum, min, max float64) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	count = m.histogramCounts[metric]
	sum = m.histogramSums[metric]
	min = m.histogramMins[metric]
	max = m.histogramMaxs[metric]

	return
}

// Verify MemoryMetrics implements port.MetricsPort
var _ port.MetricsPort = (*MemoryMetrics)(nil)
