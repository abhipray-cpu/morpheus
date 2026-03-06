package metrics

import (
	"context"
	"fmt"
	"time"

	"github.com/abhipray-cpu/morpheus/pkg/adapter/metrics/async"
	"github.com/abhipray-cpu/morpheus/pkg/adapter/metrics/memory"
	"github.com/abhipray-cpu/morpheus/pkg/adapter/metrics/prometheus"
	"github.com/abhipray-cpu/morpheus/pkg/domain/port"
)

// FactoryConfig contains configuration for metrics factory
type FactoryConfig struct {
	// Type of metrics adapter: "memory", "prometheus", or "noop"
	Type string

	// EnableAsync wraps the metrics adapter with async behavior
	EnableAsync bool

	// AsyncBufferSize is the size of async operation queue
	AsyncBufferSize int

	// AsyncSamplingRate is sampling rate for async (0.0 to 1.0)
	AsyncSamplingRate float64
}

// Factory creates metrics port implementations
type Factory struct {
	config FactoryConfig
}

// NewFactory creates a new metrics factory
func NewFactory(config FactoryConfig) *Factory {
	if config.Type == "" {
		config.Type = "memory"
	}
	if config.AsyncBufferSize == 0 {
		config.AsyncBufferSize = 1000
	}
	if config.AsyncSamplingRate == 0 {
		config.AsyncSamplingRate = 1.0
	}
	return &Factory{config: config}
}

// Create instantiates a metrics adapter based on configuration
func (f *Factory) Create(ctx context.Context) (port.MetricsPort, error) {
	var adapter port.MetricsPort
	var err error

	switch f.config.Type {
	case "memory":
		adapter = memory.NewMemoryMetrics()
	case "prometheus":
		adapter = prometheus.NewPrometheusMetrics()
	case "noop":
		adapter = NewNoopMetrics()
	default:
		return nil, fmt.Errorf("unknown metrics type: %s", f.config.Type)
	}

	// Wrap with async if enabled
	if f.config.EnableAsync {
		adapter = async.NewAsyncMetrics(
			adapter,
			async.WithBufferSize(f.config.AsyncBufferSize),
			async.WithSamplingRate(f.config.AsyncSamplingRate),
		)
	}

	return adapter, err
}

// NewDefaultFactory creates a factory with sensible defaults
func NewDefaultFactory() *Factory {
	return NewFactory(FactoryConfig{
		Type:              "memory",
		EnableAsync:       false,
		AsyncBufferSize:   1000,
		AsyncSamplingRate: 1.0,
	})
}

// NoopMetrics is a no-op implementation of MetricsPort
type NoopMetrics struct{}

// NewNoopMetrics creates a no-op metrics adapter
func NewNoopMetrics() port.MetricsPort {
	return &NoopMetrics{}
}

// RecordDuration implements port.MetricsPort (no-op)
func (n *NoopMetrics) RecordDuration(operation string, duration time.Duration) {}

// IncrementCounter implements port.MetricsPort (no-op)
func (n *NoopMetrics) IncrementCounter(metric string, value int64) {}

// SetGauge implements port.MetricsPort (no-op)
func (n *NoopMetrics) SetGauge(metric string, value float64) {}

// RecordHistogram implements port.MetricsPort (no-op)
func (n *NoopMetrics) RecordHistogram(metric string, value float64) {}

// Verify NoopMetrics implements port.MetricsPort
var _ port.MetricsPort = (*NoopMetrics)(nil)
