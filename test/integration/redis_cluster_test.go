package integration

import (
	"context"
	"fmt"
	"os"
	"testing"
	"time"

	cacheredis "github.com/abhipray-cpu/morpheus/pkg/adapter/cache/redis"
	enrichredis "github.com/abhipray-cpu/morpheus/pkg/adapter/enrichment/redis"
	queueredis "github.com/abhipray-cpu/morpheus/pkg/adapter/queue/redis"
	"github.com/abhipray-cpu/morpheus/pkg/domain/entity"
	goredis "github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// skipIfNoRedis skips if standalone Redis is unavailable
func skipIfNoRedis(t *testing.T) *goredis.Client {
	t.Helper()
	addr := os.Getenv("REDIS_ADDR")
	if addr == "" {
		addr = "localhost:6379"
	}
	client := goredis.NewClient(&goredis.Options{Addr: addr})
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	if err := client.Ping(ctx).Err(); err != nil {
		t.Skipf("standalone Redis not available at %s: %v", addr, err)
	}
	return client
}

// skipIfNoRedisCluster skips if Redis Cluster is unavailable
func skipIfNoRedisCluster(t *testing.T) *goredis.ClusterClient {
	t.Helper()
	addrs := []string{"localhost:7000", "localhost:7001", "localhost:7002"}
	client := goredis.NewClusterClient(&goredis.ClusterOptions{
		Addrs: addrs,
	})
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	if err := client.Ping(ctx).Err(); err != nil {
		t.Skipf("Redis Cluster not available at %v: %v", addrs, err)
	}
	return client
}

// ===========================================
// Cache — Standalone Redis
// ===========================================

func TestRedisCache_Standalone_Integration(t *testing.T) {
	client := skipIfNoRedis(t)
	defer client.Close()

	cache, err := cacheredis.NewRedisCacheFromClient(client, 5*time.Minute)
	require.NoError(t, err)

	ctx := context.Background()

	// Set
	err = cache.Set(ctx, "integration:key1", "hello", 30*time.Second)
	require.NoError(t, err)

	// Get
	val, err := cache.Get(ctx, "integration:key1")
	require.NoError(t, err)
	assert.Equal(t, "hello", val)

	// Delete
	err = cache.Delete(ctx, "integration:key1")
	require.NoError(t, err)

	// Get after delete
	val, err = cache.Get(ctx, "integration:key1")
	require.NoError(t, err)
	assert.Nil(t, val)

	// Stats
	stats := cache.Stats()
	assert.Greater(t, stats.Hits, int64(0))
}

// ===========================================
// Cache — Redis Cluster
// ===========================================

func TestRedisCache_Cluster_Integration(t *testing.T) {
	client := skipIfNoRedisCluster(t)
	defer client.Close()

	cache, err := cacheredis.NewRedisCacheFromClient(client, 5*time.Minute)
	require.NoError(t, err)

	ctx := context.Background()

	// Set/Get across cluster
	for i := 0; i < 10; i++ {
		key := fmt.Sprintf("cluster:test:%d", i)
		err := cache.Set(ctx, key, fmt.Sprintf("value-%d", i), 30*time.Second)
		require.NoError(t, err)

		val, err := cache.Get(ctx, key)
		require.NoError(t, err)
		assert.Equal(t, fmt.Sprintf("value-%d", i), val)
	}

	stats := cache.Stats()
	assert.Equal(t, int64(10), stats.Hits)
}

// ===========================================
// Cache — Universal Client (auto-detect)
// ===========================================

func TestRedisCache_UniversalClient_Standalone(t *testing.T) {
	addr := os.Getenv("REDIS_ADDR")
	if addr == "" {
		addr = "localhost:6379"
	}

	// Single address → standalone
	client := goredis.NewUniversalClient(&goredis.UniversalOptions{
		Addrs: []string{addr},
	})
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	if err := client.Ping(ctx).Err(); err != nil {
		t.Skipf("Redis not available: %v", err)
	}
	defer client.Close()

	cache, err := cacheredis.NewRedisCacheFromClient(client, 5*time.Minute)
	require.NoError(t, err)

	err = cache.Set(context.Background(), "universal:key1", "works", 30*time.Second)
	require.NoError(t, err)

	val, err := cache.Get(context.Background(), "universal:key1")
	require.NoError(t, err)
	assert.Equal(t, "works", val)
}

// ===========================================
// Queue — Standalone Redis
// ===========================================

func TestRedisQueue_Standalone_Integration(t *testing.T) {
	client := skipIfNoRedis(t)
	// Don't close — queue takes ownership via Client config

	config := queueredis.QueueConfig{
		Client:        client,
		QueueName:     "integration-test-queue",
		QueueCapacity: 100,
	}

	queue, err := queueredis.NewRedisQueueWithConfig(config)
	require.NoError(t, err)

	ctx := context.Background()
	err = queue.Start(ctx)
	require.NoError(t, err)
	defer queue.Stop(context.Background())

	// Enqueue
	job := entity.NewJob("test-job-1", entity.PriorityHigh, map[string]string{"action": "process"})
	err = queue.Enqueue(ctx, job)
	require.NoError(t, err)

	// Dequeue
	dequeued, err := queue.Dequeue(ctx, entity.PriorityHigh)
	require.NoError(t, err)
	require.NotNil(t, dequeued)
	assert.Equal(t, job.ID(), dequeued.ID())

	// Stats
	stats := queue.GetStats()
	assert.NotNil(t, stats)
}

// ===========================================
// Queue — Redis Cluster
// ===========================================

func TestRedisQueue_Cluster_Integration(t *testing.T) {
	client := skipIfNoRedisCluster(t)

	config := queueredis.QueueConfig{
		Client:        client,
		QueueName:     "cluster-integration-queue",
		QueueCapacity: 100,
	}

	queue, err := queueredis.NewRedisQueueWithConfig(config)
	require.NoError(t, err)

	ctx := context.Background()
	err = queue.Start(ctx)
	require.NoError(t, err)
	defer queue.Stop(context.Background())

	// Enqueue/Dequeue on cluster
	job := entity.NewJob("cluster-job-1", entity.PriorityMedium, map[string]string{"src": "cluster"})
	err = queue.Enqueue(ctx, job)
	require.NoError(t, err)

	dequeued, err := queue.Dequeue(ctx, entity.PriorityMedium)
	require.NoError(t, err)
	require.NotNil(t, dequeued)
	assert.Equal(t, job.ID(), dequeued.ID())
}

// ===========================================
// Enrichment — Standalone Redis
// ===========================================

func TestRedisEnrichment_Standalone_Integration(t *testing.T) {
	client := skipIfNoRedis(t)
	defer client.Close()

	// Seed test data
	ctx := context.Background()
	enrichData := `{"role":"admin","department":"engineering"}`
	err := client.Set(ctx, "enrich:user:42", enrichData, 30*time.Second).Err()
	require.NoError(t, err)

	config := enrichredis.NewConfig(client)
	enricher, err := enrichredis.NewRedisEnricher(config)
	require.NoError(t, err)

	// Enrich with existing key
	result, err := enricher.Enrich(ctx, "user:42", map[string]any{"name": "Alice"})
	require.NoError(t, err)
	assert.Equal(t, "Alice", result["name"])
	assert.Equal(t, "admin", result["role"])
	assert.Equal(t, "engineering", result["department"])

	// Enrich with missing key — returns original data
	result, err = enricher.Enrich(ctx, "user:999", map[string]any{"name": "Bob"})
	require.NoError(t, err)
	assert.Equal(t, "Bob", result["name"])
}

// ===========================================
// Enrichment — Redis Cluster
// ===========================================

func TestRedisEnrichment_Cluster_Integration(t *testing.T) {
	client := skipIfNoRedisCluster(t)
	defer client.Close()

	ctx := context.Background()

	// Seed test data on cluster
	enrichData := `{"tier":"premium"}`
	err := client.Set(ctx, "enrich:account:100", enrichData, 30*time.Second).Err()
	require.NoError(t, err)

	config := enrichredis.NewConfig(client)
	enricher, err := enrichredis.NewRedisEnricher(config)
	require.NoError(t, err)

	result, err := enricher.Enrich(ctx, "account:100", map[string]any{"name": "Acme Corp"})
	require.NoError(t, err)
	assert.Equal(t, "Acme Corp", result["name"])
	assert.Equal(t, "premium", result["tier"])
}
