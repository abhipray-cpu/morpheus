// pkg/domain/port/metrics_port.go
package port

import "time"

// MetricsPort defines metrics collection interface
type MetricsPort interface {
	// RecordDuration records operation timing
	RecordDuration(operation string, duration time.Duration)

	// IncrementCounter increments a counter metric
	IncrementCounter(metric string, value int64)

	// SetGauge sets a gauge metric
	SetGauge(metric string, value float64)

	// RecordHistogram records a histogram value
	RecordHistogram(metric string, value float64)
}
