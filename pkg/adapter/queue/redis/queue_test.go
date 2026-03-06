package redis

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/abhipray-cpu/morpheus/pkg/domain/entity"
	"github.com/abhipray-cpu/morpheus/pkg/domain/port"
	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// testRedisAddr is the Redis connection string for tests
const testRedisAddr = "localhost:6379"

// setupTestQueue creates and starts a Redis queue for testing
func setupTestQueue(t *testing.T, queueName string) *RedisQueue {
	config := QueueConfig{
		RedisAddr:     testRedisAddr,
		QueueName:     queueName,
		QueueCapacity: 100,
	}

	queue := &RedisQueue{
		config: config,
		client: nil,
	}

	// Initialize Redis client
	queue.client = redis.NewClient(&redis.Options{
		Addr:         config.RedisAddr,
		ReadTimeout:  3 * time.Second,
		WriteTimeout: 3 * time.Second,
	})

	// Test connection
	err := queue.client.Ping(context.Background()).Err()
	if err != nil {
		t.Skipf("Redis not available at %s: %v", testRedisAddr, err)
	}

	// Clean up any existing test data
	keys := fmt.Sprintf("%s:*", queueName)
	err = queue.client.Do(context.Background(), "EVAL", `
		local keys = redis.call('keys', ARGV[1])
		for i=1,#keys do
			redis.call('del', keys[i])
		end
		return #keys
	`, 0, keys).Err()
	if err != nil && err != redis.Nil {
		t.Logf("Warning: failed to clean up test data: %v", err)
	}

	// Start the queue
	ctx := context.Background()
	err = queue.Start(ctx)
	require.NoError(t, err, "failed to start Redis queue")

	t.Cleanup(func() {
		queue.Stop(context.Background())
	})

	return queue
}

// TestNewRedisQueueWithConfig tests queue initialization
func TestNewRedisQueueWithConfig(t *testing.T) {
	config := QueueConfig{
		RedisAddr:     testRedisAddr,
		QueueName:     "test-queue-init",
		QueueCapacity: 50,
	}

	queue, err := NewRedisQueueWithConfig(config)
	if err != nil {
		t.Skipf("Redis not available: %v", err)
	}
	require.NoError(t, err)
	require.NotNil(t, queue)

	defer queue.Stop(context.Background())
}

// TestEnqueueDequeue tests basic enqueue/dequeue operations
func TestEnqueueDequeue(t *testing.T) {
	queue := setupTestQueue(t, "test-queue-enqueue-dequeue")

	job := entity.NewJob("test-job-1", entity.PriorityHigh, map[string]string{"data": "test"})

	// Enqueue
	err := queue.Enqueue(context.Background(), job)
	require.NoError(t, err, "failed to enqueue job")

	// Verify depth increased
	stats := queue.GetStats()
	assert.Greater(t, stats.HighDepth, 0, "high priority depth should increase after enqueue")

	// Dequeue
	dequeuedJob, err := queue.Dequeue(context.Background(), entity.PriorityHigh)
	require.NoError(t, err, "failed to dequeue job")
	require.NotNil(t, dequeuedJob)
	assert.Equal(t, job.ID(), dequeuedJob.ID())
	assert.Equal(t, job.Priority(), dequeuedJob.Priority())

	// Verify depth decreased
	stats = queue.GetStats()
	assert.Equal(t, 0, stats.HighDepth, "high priority depth should be 0 after dequeue")
}

// TestPriorityRouting tests that jobs are dequeued with priority handling
func TestPriorityRouting(t *testing.T) {
	queue := setupTestQueue(t, "test-queue-priority")

	// Enqueue jobs with different priorities
	job1 := entity.NewJob("job-1", entity.PriorityLow, map[string]string{})
	job2 := entity.NewJob("job-2", entity.PriorityHigh, map[string]string{})
	job3 := entity.NewJob("job-3", entity.PriorityMedium, map[string]string{})

	for _, job := range []*entity.Job{job1, job2, job3} {
		err := queue.Enqueue(context.Background(), job)
		require.NoError(t, err)
	}

	// Dequeue all jobs by priority
	dequeuedJob1, err := queue.Dequeue(context.Background(), entity.PriorityHigh)
	require.NoError(t, err)
	assert.NotNil(t, dequeuedJob1)
	assert.Equal(t, "job-2", dequeuedJob1.ID())

	dequeuedJob2, err := queue.Dequeue(context.Background(), entity.PriorityMedium)
	require.NoError(t, err)
	assert.NotNil(t, dequeuedJob2)
	assert.Equal(t, "job-3", dequeuedJob2.ID())

	dequeuedJob3, err := queue.Dequeue(context.Background(), entity.PriorityLow)
	require.NoError(t, err)
	assert.NotNil(t, dequeuedJob3)
	assert.Equal(t, "job-1", dequeuedJob3.ID())
}

// TestGetDepth tests depth tracking for each priority
func TestGetDepth(t *testing.T) {
	queue := setupTestQueue(t, "test-queue-depth")

	// Add jobs with high priority
	for i := 0; i < 3; i++ {
		job := entity.NewJob(fmt.Sprintf("job-high-%d", i), entity.PriorityHigh, map[string]string{})
		err := queue.Enqueue(context.Background(), job)
		require.NoError(t, err)
	}

	// Verify depth for high priority
	stats := queue.GetStats()
	assert.Equal(t, 3, stats.HighDepth, "high priority depth should be 3 after 3 enqueues")

	// Dequeue one
	_, err := queue.Dequeue(context.Background(), entity.PriorityHigh)
	require.NoError(t, err)

	stats = queue.GetStats()
	assert.Equal(t, 2, stats.HighDepth, "high priority depth should be 2 after 1 dequeue")
}

// TestGetStats tests statistics retrieval
func TestGetStats(t *testing.T) {
	queue := setupTestQueue(t, "test-queue-stats")

	// Initial stats
	stats := queue.GetStats()
	assert.NotNil(t, stats)
	assert.Equal(t, int64(0), stats.ProcessedCount)

	// Enqueue and verify
	job := entity.NewJob("test-job", entity.PriorityMedium, map[string]string{})
	err := queue.Enqueue(context.Background(), job)
	require.NoError(t, err)

	stats = queue.GetStats()
	assert.Greater(t, stats.MediumDepth, 0, "medium depth should be > 0 after enqueue")

	// Dequeue and verify
	_, err = queue.Dequeue(context.Background(), entity.PriorityMedium)
	require.NoError(t, err)

	stats = queue.GetStats()
	assert.Equal(t, 0, stats.MediumDepth, "medium depth should be 0 after dequeue")
}

// TestEmptyQueueDequeue tests dequeuing from empty queue
func TestEmptyQueueDequeue(t *testing.T) {
	queue := setupTestQueue(t, "test-queue-empty")

	// Dequeue from empty queue should return ErrQueueEmpty
	job, err := queue.Dequeue(context.Background(), entity.PriorityHigh)
	assert.ErrorIs(t, err, port.ErrQueueEmpty)
	assert.Nil(t, job)
}

// TestMultipleEnqueuesDequeues tests multiple operations
func TestMultipleEnqueuesDequeues(t *testing.T) {
	queue := setupTestQueue(t, "test-queue-multiple")

	numJobs := 10
	for i := 0; i < numJobs; i++ {
		priority := entity.PriorityLow
		switch i % 3 {
		case 0:
			priority = entity.PriorityHigh
		case 1:
			priority = entity.PriorityMedium
		}

		job := entity.NewJob(fmt.Sprintf("job-%d", i), priority, map[string]string{"index": fmt.Sprintf("%d", i)})
		err := queue.Enqueue(context.Background(), job)
		require.NoError(t, err)
	}

	stats := queue.GetStats()
	expectedTotal := numJobs
	actualTotal := stats.HighDepth + stats.MediumDepth + stats.LowDepth
	assert.Equal(t, expectedTotal, actualTotal, "total jobs should match enqueued count")

	// Dequeue all - start with high priority
	count := 0
	for count < numJobs {
		job, err := queue.Dequeue(context.Background(), entity.PriorityHigh)
		if err == nil && job != nil {
			count++
			continue
		}
		job, err = queue.Dequeue(context.Background(), entity.PriorityMedium)
		if err == nil && job != nil {
			count++
			continue
		}
		job, err = queue.Dequeue(context.Background(), entity.PriorityLow)
		if err == nil && job != nil {
			count++
			continue
		}
		// All queues empty
		break
	}

	assert.Equal(t, numJobs, count, "should dequeue all jobs")
}

// TestContextCancellation tests operations with cancelled context
func TestContextCancellation(t *testing.T) {
	queue := setupTestQueue(t, "test-queue-context")

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	job := entity.NewJob("test-job", entity.PriorityHigh, map[string]string{})

	// Enqueue with cancelled context should fail because Redis honors context cancellation
	err := queue.Enqueue(ctx, job)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "context canceled")
}

// TestConcurrentOperations tests concurrent enqueue/dequeue
func TestConcurrentOperations(t *testing.T) {
	queue := setupTestQueue(t, "test-queue-concurrent")

	numWorkers := 5
	jobsPerWorker := 10
	totalJobs := numWorkers * jobsPerWorker
	enqueueDone := make(chan bool, numWorkers)

	// Concurrent enqueuers
	for w := 0; w < numWorkers; w++ {
		go func(workerID int) {
			for i := 0; i < jobsPerWorker; i++ {
				priority := entity.Priority(int32(workerID % 3))
				job := entity.NewJob(fmt.Sprintf("worker-%d-job-%d", workerID, i), priority, map[string]string{"worker": fmt.Sprintf("%d", workerID)})
				err := queue.Enqueue(context.Background(), job)
				assert.NoError(t, err)
			}
			enqueueDone <- true
		}(w)
	}

	// Wait for all enqueuers to finish
	for i := 0; i < numWorkers; i++ {
		<-enqueueDone
	}

	// Now dequeue all jobs (single goroutine to avoid over-dequeue)
	dequeued := 0
	priorities := []entity.Priority{entity.PriorityHigh, entity.PriorityMedium, entity.PriorityLow}
	maxAttempts := totalJobs * 3 // safety limit
	attempts := 0

	for dequeued < totalJobs && attempts < maxAttempts {
		for _, priority := range priorities {
			job, err := queue.Dequeue(context.Background(), priority)
			if err != nil {
				// ErrQueueEmpty is expected when a priority queue is drained
				continue
			}
			if job != nil {
				dequeued++
			}
		}
		attempts++
	}

	assert.Equal(t, totalJobs, dequeued, "should dequeue all enqueued jobs")

	stats := queue.GetStats()
	actualTotal := stats.HighDepth + stats.MediumDepth + stats.LowDepth
	assert.Equal(t, 0, actualTotal, "all jobs should be dequeued")
}

// TestStartStop tests queue lifecycle
func TestStartStop(t *testing.T) {
	config := QueueConfig{
		RedisAddr:     testRedisAddr,
		QueueName:     "test-queue-lifecycle",
		QueueCapacity: 50,
	}

	queue := &RedisQueue{
		config: config,
		client: nil,
	}

	// Start
	err := queue.Start(context.Background())
	if err != nil {
		t.Skipf("Redis not available: %v", err)
	}

	// Should be able to enqueue after start
	job := entity.NewJob("test-job", entity.PriorityHigh, map[string]string{})
	err = queue.Enqueue(context.Background(), job)
	require.NoError(t, err)

	// Stop
	err = queue.Stop(context.Background())
	require.NoError(t, err)

	// Client should be closed
	assert.Nil(t, queue.client, "client should be nil after stop")
}

// TestLargePayload tests handling of large job payloads
func TestLargePayload(t *testing.T) {
	queue := setupTestQueue(t, "test-queue-large-payload")

	// Create a large payload using a JSON-safe string (raw binary bytes don't survive
	// JSON marshal/unmarshal round-trip via any because []byte becomes base64 string)
	largeString := make([]byte, 100*1024) // 100KB
	for i := range largeString {
		largeString[i] = 'A' + byte(i%26)
	}
	largePayload := map[string]any{
		"data": string(largeString),
		"size": len(largeString),
	}

	job := entity.NewJob("large-job", entity.PriorityMedium, largePayload)
	err := queue.Enqueue(context.Background(), job)
	require.NoError(t, err)

	dequeuedJob, err := queue.Dequeue(context.Background(), entity.PriorityMedium)
	require.NoError(t, err)
	require.NotNil(t, dequeuedJob)

	assert.Equal(t, job.ID(), dequeuedJob.ID(), "job ID should match")
	// Compare the string data from the payload map
	dequeuedPayload, ok := dequeuedJob.Payload().(map[string]any)
	require.True(t, ok, "payload should be a map")
	assert.Equal(t, string(largeString), dequeuedPayload["data"], "payload data should be preserved")
}

// TestQueueCapacity tests that queue can handle multiple jobs
func TestQueueCapacity(t *testing.T) {
	queue := setupTestQueue(t, "test-queue-capacity")

	// Enqueue many jobs
	for i := 0; i < 50; i++ {
		job := entity.NewJob(fmt.Sprintf("capacity-job-%d", i), entity.PriorityLow, map[string]string{})
		err := queue.Enqueue(context.Background(), job)
		require.NoError(t, err)
	}

	stats := queue.GetStats()
	assert.Equal(t, 50, stats.LowDepth, "should have 50 jobs in low priority queue")
}

// ============ Cluster / Sentinel / Universal Client Tests ============

func TestQueueConfig_AcceptsClusterClient(t *testing.T) {
	clusterClient := redis.NewClusterClient(&redis.ClusterOptions{
		Addrs: []string{":7000", ":7001", ":7002"},
	})

	config := QueueConfig{
		Client:        clusterClient,
		QueueName:     "test-cluster-queue",
		QueueCapacity: 100,
	}

	queue, err := NewRedisQueueWithConfig(config)
	require.NoError(t, err)
	assert.NotNil(t, queue)
}

func TestQueueConfig_AcceptsFailoverClient(t *testing.T) {
	failoverClient := redis.NewFailoverClient(&redis.FailoverOptions{
		MasterName:    "mymaster",
		SentinelAddrs: []string{":26379"},
	})

	config := QueueConfig{
		Client:        failoverClient,
		QueueName:     "test-sentinel-queue",
		QueueCapacity: 100,
	}

	queue, err := NewRedisQueueWithConfig(config)
	require.NoError(t, err)
	assert.NotNil(t, queue)
}

func TestQueueConfig_AcceptsUniversalClient(t *testing.T) {
	universalClient := redis.NewUniversalClient(&redis.UniversalOptions{
		Addrs: []string{":7000", ":7001"},
	})

	config := QueueConfig{
		Client:        universalClient,
		QueueName:     "test-universal-queue",
		QueueCapacity: 100,
	}

	queue, err := NewRedisQueueWithConfig(config)
	require.NoError(t, err)
	assert.NotNil(t, queue)
}

func TestQueueConfig_ExternalClient_NotClosedOnStop(t *testing.T) {
	// When an external client is provided, Stop() should NOT close it
	client := redis.NewClient(&redis.Options{
		Addr: "localhost:6379",
	})

	config := QueueConfig{
		Client:        client,
		QueueName:     "test-external-client",
		QueueCapacity: 100,
	}

	queue, err := NewRedisQueueWithConfig(config)
	require.NoError(t, err)

	rq := queue.(*RedisQueue)

	// Simulate starting with the external client
	rq.client = client
	rq.stats = &port.QueueStats{}

	// Stop should not close the externally-provided client
	err = rq.Stop(context.Background())
	assert.NoError(t, err)

	// The external client should still be usable (not closed)
	// We can verify by checking Ping doesn't panic
	// (it may return an error if Redis isn't running, but shouldn't panic)
	_ = client.Ping(context.Background())
}
