package async

import (
	"context"
	"math/rand"
	"sync"
	"time"

	"github.com/abhipray-cpu/morpheus/pkg/domain/port"
)

// MetricsOperation represents a single metrics operation
type MetricsOperation struct {
	Type      string // "duration", "counter", "gauge", "histogram"
	Metric    string
	Operation string
	Duration  time.Duration
	Value     any
}

// AsyncMetrics wraps a MetricsPort for non-blocking async operation
type AsyncMetrics struct {
	inner        port.MetricsPort
	queue        chan MetricsOperation
	samplingRate float64
	done         chan struct{}
	wg           sync.WaitGroup
}

// Options for AsyncMetrics configuration
type Options struct {
	BufferSize   int
	SamplingRate float64
}

// OptionFunc is a function that modifies Options
type OptionFunc func(*Options)

// WithBufferSize sets the buffer size for the operation queue
func WithBufferSize(size int) OptionFunc {
	return func(o *Options) {
		o.BufferSize = size
	}
}

// WithSamplingRate sets the sampling rate (0.0 to 1.0)
func WithSamplingRate(rate float64) OptionFunc {
	return func(o *Options) {
		if rate > 0 && rate <= 1.0 {
			o.SamplingRate = rate
		}
	}
}

// NewAsyncMetrics creates a new async metrics wrapper
func NewAsyncMetrics(inner port.MetricsPort, opts ...OptionFunc) *AsyncMetrics {
	options := &Options{
		BufferSize:   1000,
		SamplingRate: 1.0,
	}

	for _, opt := range opts {
		opt(options)
	}

	am := &AsyncMetrics{
		inner:        inner,
		queue:        make(chan MetricsOperation, options.BufferSize),
		samplingRate: options.SamplingRate,
		done:         make(chan struct{}),
	}

	// Start worker goroutine
	am.wg.Add(1)
	go am.worker()

	return am
}

// shouldSample determines if this operation should be sampled
func (a *AsyncMetrics) shouldSample() bool {
	if a.samplingRate >= 1.0 {
		return true
	}
	return rand.Float64() < a.samplingRate
}

// queueOperation adds an operation to the queue if it passes sampling
func (a *AsyncMetrics) queueOperation(op MetricsOperation) {
	if !a.shouldSample() {
		return
	}

	select {
	case a.queue <- op:
		// Operation queued successfully
	case <-a.done:
		// Already shutting down
	default:
		// Queue is full, drop operation (backpressure)
	}
}

// RecordDuration implements port.MetricsPort
func (a *AsyncMetrics) RecordDuration(operation string, duration time.Duration) {
	a.queueOperation(MetricsOperation{
		Type:      "duration",
		Operation: operation,
		Duration:  duration,
	})
}

// IncrementCounter implements port.MetricsPort
func (a *AsyncMetrics) IncrementCounter(metric string, value int64) {
	a.queueOperation(MetricsOperation{
		Type:   "counter",
		Metric: metric,
		Value:  value,
	})
}

// SetGauge implements port.MetricsPort
func (a *AsyncMetrics) SetGauge(metric string, value float64) {
	a.queueOperation(MetricsOperation{
		Type:   "gauge",
		Metric: metric,
		Value:  value,
	})
}

// RecordHistogram implements port.MetricsPort
func (a *AsyncMetrics) RecordHistogram(metric string, value float64) {
	a.queueOperation(MetricsOperation{
		Type:   "histogram",
		Metric: metric,
		Value:  value,
	})
}

// worker processes operations from the queue
func (a *AsyncMetrics) worker() {
	defer a.wg.Done()

	for {
		select {
		case op := <-a.queue:
			a.processOperation(op)
		case <-a.done:
			// Drain remaining operations on shutdown
			for {
				select {
				case op := <-a.queue:
					a.processOperation(op)
				default:
					return
				}
			}
		}
	}
}

// processOperation executes a single metrics operation
func (a *AsyncMetrics) processOperation(op MetricsOperation) {
	switch op.Type {
	case "duration":
		a.inner.RecordDuration(op.Operation, op.Duration)
	case "counter":
		a.inner.IncrementCounter(op.Metric, op.Value.(int64))
	case "gauge":
		a.inner.SetGauge(op.Metric, op.Value.(float64))
	case "histogram":
		a.inner.RecordHistogram(op.Metric, op.Value.(float64))
	}
}

// Flush waits for all queued operations to complete
func (a *AsyncMetrics) Flush(ctx context.Context) error {
	// Send a sentinel operation to wait for
	done := make(chan struct{})

	go func() {
		// Wait for queue to be empty
		for len(a.queue) > 0 {
			select {
			case <-ctx.Done():
				return
			default:
				time.Sleep(10 * time.Millisecond)
			}
		}
		close(done)
	}()

	select {
	case <-done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// Stop gracefully shuts down the async metrics collector
func (a *AsyncMetrics) Stop(ctx context.Context) error {
	// Signal worker to stop
	close(a.done)

	// Wait for worker to finish with timeout
	done := make(chan struct{})
	go func() {
		a.wg.Wait()
		close(done)
	}()

	select {
	case <-done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// Verify AsyncMetrics implements port.MetricsPort
var _ port.MetricsPort = (*AsyncMetrics)(nil)
