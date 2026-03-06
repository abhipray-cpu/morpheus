package prometheus

import (
	"sync"
	"time"

	"github.com/abhipray-cpu/morpheus/pkg/domain/port"
)

// PrometheusMetrics implements port.MetricsPort with Prometheus metrics
type PrometheusMetrics struct {
	mu       sync.RWMutex
	counters map[string]float64
	gauges   map[string]float64
	// Histograms stored as buckets for Prometheus export
	histograms map[string]*HistogramMetric
	durations  map[string]*HistogramMetric
}

// HistogramMetric stores histogram data
type HistogramMetric struct {
	sum     float64
	count   int64
	buckets map[float64]int64 // bucket value -> count
}

// NewPrometheusMetrics creates a new Prometheus metrics collector
func NewPrometheusMetrics() *PrometheusMetrics {
	return &PrometheusMetrics{
		counters:   make(map[string]float64),
		gauges:     make(map[string]float64),
		histograms: make(map[string]*HistogramMetric),
		durations:  make(map[string]*HistogramMetric),
	}
}

// RecordDuration implements port.MetricsPort
func (p *PrometheusMetrics) RecordDuration(operation string, duration time.Duration) {
	p.mu.Lock()
	defer p.mu.Unlock()

	if _, exists := p.durations[operation]; !exists {
		p.durations[operation] = &HistogramMetric{
			buckets: make(map[float64]int64),
		}
	}

	millis := float64(duration.Milliseconds())
	hist := p.durations[operation]
	hist.sum += millis
	hist.count++

	// Add to Prometheus histogram buckets
	buckets := []float64{1, 5, 10, 50, 100, 500, 1000, 5000, 10000}
	for _, b := range buckets {
		if millis <= b {
			hist.buckets[b]++
		}
	}
}

// IncrementCounter implements port.MetricsPort
func (p *PrometheusMetrics) IncrementCounter(metric string, value int64) {
	p.mu.Lock()
	defer p.mu.Unlock()

	p.counters[metric] += float64(value)
}

// SetGauge implements port.MetricsPort
func (p *PrometheusMetrics) SetGauge(metric string, value float64) {
	p.mu.Lock()
	defer p.mu.Unlock()

	p.gauges[metric] = value
}

// RecordHistogram implements port.MetricsPort
func (p *PrometheusMetrics) RecordHistogram(metric string, value float64) {
	p.mu.Lock()
	defer p.mu.Unlock()

	if _, exists := p.histograms[metric]; !exists {
		p.histograms[metric] = &HistogramMetric{
			buckets: make(map[float64]int64),
		}
	}

	hist := p.histograms[metric]
	hist.sum += value
	hist.count++

	// Add to Prometheus histogram buckets
	buckets := []float64{0.1, 0.5, 1, 5, 10, 50, 100, 500, 1000}
	for _, b := range buckets {
		if value <= b {
			hist.buckets[b]++
		}
	}
}

// Metrics returns a handle for exposing metrics via Prometheus
func (p *PrometheusMetrics) Metrics() PrometheusRegistry {
	return &prometheusRegistry{parent: p}
}

// PrometheusRegistry defines the interface for Prometheus metric gathering
type PrometheusRegistry interface {
	Gather() any
}

// prometheusRegistry implements PrometheusRegistry
type prometheusRegistry struct {
	parent *PrometheusMetrics
}

// Gather returns gathered metrics in Prometheus format
func (r *prometheusRegistry) Gather() any {
	r.parent.mu.RLock()
	defer r.parent.mu.RUnlock()

	result := make(map[string]any)

	// Counters
	counters := make(map[string]float64)
	for k, v := range r.parent.counters {
		counters[k] = v
	}
	result["counters"] = counters

	// Gauges
	gauges := make(map[string]float64)
	for k, v := range r.parent.gauges {
		gauges[k] = v
	}
	result["gauges"] = gauges

	// Histograms
	histograms := make(map[string]map[string]any)
	for k, h := range r.parent.histograms {
		histograms[k] = map[string]any{
			"sum":   h.sum,
			"count": h.count,
		}
	}
	result["histograms"] = histograms

	// Durations
	durations := make(map[string]map[string]any)
	for k, h := range r.parent.durations {
		durations[k] = map[string]any{
			"sum":   h.sum,
			"count": h.count,
		}
	}
	result["durations"] = durations

	return result
}

// GetCounterValue returns the value of a counter
func (p *PrometheusMetrics) GetCounterValue(metric string) float64 {
	p.mu.RLock()
	defer p.mu.RUnlock()

	return p.counters[metric]
}

// GetGaugeValue returns the value of a gauge
func (p *PrometheusMetrics) GetGaugeValue(metric string) float64 {
	p.mu.RLock()
	defer p.mu.RUnlock()

	return p.gauges[metric]
}

// Verify PrometheusMetrics implements port.MetricsPort
var _ port.MetricsPort = (*PrometheusMetrics)(nil)
