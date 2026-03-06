package async

import (
	"context"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// MockMetricsPort for testing
type MockMetricsPort struct {
	mu              sync.Mutex
	durationCalls   int
	counterCalls    int
	gaugeCalls      int
	histogramCalls  int
	processingDelay time.Duration
}

func (m *MockMetricsPort) RecordDuration(operation string, duration time.Duration) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.durationCalls++
	if m.processingDelay > 0 {
		time.Sleep(m.processingDelay)
	}
}

func (m *MockMetricsPort) IncrementCounter(metric string, value int64) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.counterCalls++
	if m.processingDelay > 0 {
		time.Sleep(m.processingDelay)
	}
}

func (m *MockMetricsPort) SetGauge(metric string, value float64) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.gaugeCalls++
	if m.processingDelay > 0 {
		time.Sleep(m.processingDelay)
	}
}

func (m *MockMetricsPort) RecordHistogram(metric string, value float64) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.histogramCalls++
	if m.processingDelay > 0 {
		time.Sleep(m.processingDelay)
	}
}

// TestAsyncMetrics_NewAsyncMetrics tests initialization
func TestAsyncMetrics_NewAsyncMetrics(t *testing.T) {
	mock := &MockMetricsPort{}
	async := NewAsyncMetrics(mock)
	require.NotNil(t, async)
}

// TestAsyncMetrics_NonBlocking tests that operations don't block
func TestAsyncMetrics_NonBlocking(t *testing.T) {
	mock := &MockMetricsPort{processingDelay: 100 * time.Millisecond}
	async := NewAsyncMetrics(mock)

	start := time.Now()

	async.RecordDuration("slow_op", 100*time.Millisecond)
	async.IncrementCounter("counter", 1)
	async.SetGauge("gauge", 42.0)
	async.RecordHistogram("histogram", 50.0)

	elapsed := time.Since(start)

	// Should be nearly instant, not 400ms + delays
	assert.Less(t, elapsed, 50*time.Millisecond, "async operations should not block")
}

// TestAsyncMetrics_SamplingReduction tests sampling reduces operations
func TestAsyncMetrics_SamplingReduction(t *testing.T) {
	mock := &MockMetricsPort{}
	async := NewAsyncMetrics(mock, WithSamplingRate(0.1))

	// Send 1000 operations
	for i := 0; i < 1000; i++ {
		async.IncrementCounter("counter", 1)
	}

	// Give time for async processing
	time.Sleep(100 * time.Millisecond)

	// Should have sampled down to ~100 calls (10%)
	mock.mu.Lock()
	calls := mock.counterCalls
	mock.mu.Unlock()

	assert.Less(t, calls, 200, "sampling should reduce operation count")
	assert.Greater(t, calls, 50, "sampling should still record some operations")
}

// TestAsyncMetrics_SamplingRateOne tests that 1.0 sampling captures everything
func TestAsyncMetrics_SamplingRateOne(t *testing.T) {
	mock := &MockMetricsPort{}
	async := NewAsyncMetrics(mock, WithSamplingRate(1.0))

	for i := 0; i < 100; i++ {
		async.RecordDuration("op", time.Duration(i)*time.Millisecond)
	}

	time.Sleep(100 * time.Millisecond)

	mock.mu.Lock()
	calls := mock.durationCalls
	mock.mu.Unlock()

	assert.Equal(t, 100, calls, "100% sampling should record all operations")
}

// TestAsyncMetrics_BufferSizeLimit tests queue buffer size
func TestAsyncMetrics_BufferSizeLimit(t *testing.T) {
	mock := &MockMetricsPort{processingDelay: 50 * time.Millisecond}
	async := NewAsyncMetrics(mock, WithBufferSize(10))

	// Send operations that exceed buffer
	operationsSent := 0
	for i := 0; i < 100; i++ {
		async.IncrementCounter("counter", 1)
		operationsSent++
	}

	time.Sleep(200 * time.Millisecond)

	mock.mu.Lock()
	processed := mock.counterCalls
	mock.mu.Unlock()

	// Some operations may be dropped due to buffer limit
	assert.Greater(t, processed, 0)
	assert.Less(t, processed, operationsSent)
}

// TestAsyncMetrics_Flush tests explicit flushing
func TestAsyncMetrics_Flush(t *testing.T) {
	mock := &MockMetricsPort{}
	async := NewAsyncMetrics(mock, WithBufferSize(100))

	async.RecordDuration("op1", 100*time.Millisecond)
	async.IncrementCounter("counter1", 5)
	async.SetGauge("gauge1", 42.0)

	// Explicit flush should process all
	ctx, cancel := context.WithTimeout(context.Background(), 1*time.Second)
	defer cancel()

	async.Flush(ctx)

	mock.mu.Lock()
	assert.Equal(t, 1, mock.durationCalls)
	assert.Equal(t, 1, mock.counterCalls)
	assert.Equal(t, 1, mock.gaugeCalls)
	mock.mu.Unlock()
}

// TestAsyncMetrics_ConcurrentOperations tests thread-safety
func TestAsyncMetrics_ConcurrentOperations(t *testing.T) {
	mock := &MockMetricsPort{}
	async := NewAsyncMetrics(mock)

	var wg sync.WaitGroup
	goroutines := 10
	opsPerGoroutine := 100

	wg.Add(goroutines)
	for g := 0; g < goroutines; g++ {
		go func() {
			defer wg.Done()
			for i := 0; i < opsPerGoroutine; i++ {
				async.IncrementCounter("counter", 1)
				async.RecordDuration("op", time.Duration(i)*time.Millisecond)
				async.SetGauge("gauge", float64(i))
				async.RecordHistogram("hist", float64(i))
			}
		}()
	}

	wg.Wait()
	time.Sleep(500 * time.Millisecond)

	mock.mu.Lock()
	totalCalls := mock.counterCalls + mock.durationCalls + mock.gaugeCalls + mock.histogramCalls
	mock.mu.Unlock()

	assert.Greater(t, totalCalls, 0, "concurrent operations should be processed")
}

// TestAsyncMetrics_ContextCancellation tests graceful shutdown
func TestAsyncMetrics_ContextCancellation(t *testing.T) {
	mock := &MockMetricsPort{}
	async := NewAsyncMetrics(mock)

	async.RecordDuration("op", 100*time.Millisecond)

	ctx, cancel := context.WithTimeout(context.Background(), 1*time.Second)
	cancel() // Immediately cancel

	// Should handle cancellation gracefully
	async.Flush(ctx)

	assert.NotNil(t, async)
}

// TestAsyncMetrics_DefaultSamplingRate tests default sampling rate
func TestAsyncMetrics_DefaultSamplingRate(t *testing.T) {
	mock := &MockMetricsPort{}
	async := NewAsyncMetrics(mock) // Default 1.0

	for i := 0; i < 50; i++ {
		async.IncrementCounter("counter", 1)
	}

	time.Sleep(100 * time.Millisecond)

	mock.mu.Lock()
	calls := mock.counterCalls
	mock.mu.Unlock()

	assert.Equal(t, 50, calls, "default sampling rate should be 1.0")
}

// TestAsyncMetrics_Performance tests that async overhead is minimal
func TestAsyncMetrics_Performance(t *testing.T) {
	mock := &MockMetricsPort{}
	async := NewAsyncMetrics(mock)

	start := time.Now()
	iterations := 10000

	for i := 0; i < iterations; i++ {
		async.IncrementCounter("perf_test", 1)
	}

	elapsed := time.Since(start)

	// Should be very fast since it's just queueing
	avgPerOp := elapsed / time.Duration(iterations)
	assert.Less(t, avgPerOp, 100*time.Microsecond, "async queueing overhead should be <100µs per operation")
}

// TestAsyncMetrics_DrainQueue tests that queue is properly drained
func TestAsyncMetrics_DrainQueue(t *testing.T) {
	mock := &MockMetricsPort{}
	async := NewAsyncMetrics(mock, WithBufferSize(50))

	// Send operations
	for i := 0; i < 30; i++ {
		async.RecordHistogram("hist", float64(i))
	}

	// Give async worker time to process
	time.Sleep(200 * time.Millisecond)

	mock.mu.Lock()
	processed := mock.histogramCalls
	mock.mu.Unlock()

	assert.Greater(t, processed, 0, "queue should be processed")
}
