package redis

import (
	"context"
	"encoding/json"
	"fmt"
	"sync"

	"github.com/abhipray-cpu/morpheus/pkg/domain/entity"
	"github.com/abhipray-cpu/morpheus/pkg/domain/port"
	"github.com/redis/go-redis/v9"
)

// QueueConfig holds configuration for the Redis queue adapter.
type QueueConfig struct {
	// RedisAddr is the address of a standalone Redis server (e.g. "localhost:6379").
	// Used only when Client is nil — a standalone redis.Client is created from this address.
	// For Redis Cluster or Sentinel, set Client directly instead.
	RedisAddr string

	// Client is an optional pre-configured redis.UniversalClient.
	// When set, RedisAddr is ignored. This allows passing in:
	//   - redis.NewClient() for standalone Redis
	//   - redis.NewClusterClient() for Redis Cluster
	//   - redis.NewFailoverClient() for Redis Sentinel
	//   - redis.NewUniversalClient() for auto-detection
	Client redis.UniversalClient

	QueueName     string
	QueueCapacity int
}

// RedisQueue implements port.QueuePort backed by Redis.
//
// Supports standalone Redis, Redis Cluster, and Redis Sentinel via redis.UniversalClient.
type RedisQueue struct {
	config QueueConfig
	stats  *port.QueueStats
	mu     sync.RWMutex
	client redis.UniversalClient
	ctx    context.Context
	cancel context.CancelFunc
}

func NewRedisQueueWithConfig(config QueueConfig) (port.QueuePort, error) {
	rq := &RedisQueue{
		config: config,
		stats: &port.QueueStats{
			HighDepth:      0,
			MediumDepth:    0,
			LowDepth:       0,
			ProcessedCount: 0,
			FailedCount:    0,
			AvgLatencyMs:   0.0,
			MemoryUsageMB:  0,
		},
	}
	return rq, nil
}

func (rq *RedisQueue) Enqueue(ctx context.Context, job *entity.Job) error {
	rq.mu.RLock()
	if rq.client == nil {
		rq.mu.RUnlock()
		return fmt.Errorf("redis queue not started")
	}
	rq.mu.RUnlock()

	jobJSON, err := json.Marshal(job)
	if err != nil {
		return fmt.Errorf("failed to marshal job: %w", err)
	}

	key := rq.getQueueKey(job.Priority())

	if err := rq.client.LPush(ctx, key, jobJSON).Err(); err != nil {
		rq.mu.Lock()
		rq.stats.FailedCount++
		rq.mu.Unlock()
		return fmt.Errorf("failed to enqueue job: %w", err)
	}

	rq.incrementDepth(job.Priority())
	return nil
}

func (rq *RedisQueue) Dequeue(ctx context.Context, priority entity.Priority) (*entity.Job, error) {
	rq.mu.RLock()
	if rq.client == nil {
		rq.mu.RUnlock()
		return nil, fmt.Errorf("redis queue not started")
	}
	rq.mu.RUnlock()

	key := rq.getQueueKey(priority)
	result, err := rq.client.RPop(ctx, key).Result()
	if err == redis.Nil {
		return nil, port.ErrQueueEmpty
	}
	if err != nil {
		return nil, fmt.Errorf("failed to dequeue job: %w", err)
	}

	var job entity.Job
	if err := json.Unmarshal([]byte(result), &job); err != nil {
		return nil, fmt.Errorf("failed to unmarshal job: %w", err)
	}

	rq.decrementDepth(priority)
	return &job, nil
}

func (rq *RedisQueue) GetDepth(priority entity.Priority) int {
	rq.mu.RLock()
	defer rq.mu.RUnlock()

	switch priority {
	case entity.PriorityHigh:
		return rq.stats.HighDepth
	case entity.PriorityMedium:
		return rq.stats.MediumDepth
	case entity.PriorityLow:
		return rq.stats.LowDepth
	default:
		return 0
	}
}

func (rq *RedisQueue) GetStats() *port.QueueStats {
	rq.mu.RLock()
	defer rq.mu.RUnlock()

	statsCopy := *rq.stats
	return &statsCopy
}

func (rq *RedisQueue) Start(ctx context.Context) error {
	rq.mu.Lock()
	defer rq.mu.Unlock()

	if rq.stats == nil {
		rq.stats = &port.QueueStats{}
	}

	// Use pre-configured client if provided, otherwise create standalone client from address
	if rq.config.Client != nil {
		rq.client = rq.config.Client
	} else {
		rq.client = redis.NewClient(&redis.Options{
			Addr:     rq.config.RedisAddr,
			DB:       0,
			PoolSize: 10,
		})
	}

	if err := rq.client.Ping(ctx).Err(); err != nil {
		return fmt.Errorf("failed to connect to Redis: %w", err)
	}

	rq.ctx, rq.cancel = context.WithCancel(ctx)
	return nil
}

func (rq *RedisQueue) Stop(ctx context.Context) error {
	rq.mu.Lock()
	defer rq.mu.Unlock()

	if rq.cancel != nil {
		rq.cancel()
	}

	if rq.client != nil {
		// Only close the client if we created it (i.e., no external client was provided)
		if rq.config.Client == nil {
			if err := rq.client.Close(); err != nil {
				return fmt.Errorf("failed to close Redis client: %w", err)
			}
		}
		rq.client = nil
	}

	return nil
}

func (rq *RedisQueue) getQueueKey(priority entity.Priority) string {
	priorityName := "low"
	switch priority {
	case entity.PriorityHigh:
		priorityName = "high"
	case entity.PriorityMedium:
		priorityName = "medium"
	}
	return fmt.Sprintf("%s:%s:queue", rq.config.QueueName, priorityName)
}

func (rq *RedisQueue) incrementDepth(priority entity.Priority) {
	rq.mu.Lock()
	defer rq.mu.Unlock()

	switch priority {
	case entity.PriorityHigh:
		rq.stats.HighDepth++
	case entity.PriorityMedium:
		rq.stats.MediumDepth++
	case entity.PriorityLow:
		rq.stats.LowDepth++
	}
}

func (rq *RedisQueue) decrementDepth(priority entity.Priority) {
	rq.mu.Lock()
	defer rq.mu.Unlock()

	switch priority {
	case entity.PriorityHigh:
		if rq.stats.HighDepth > 0 {
			rq.stats.HighDepth--
		}
	case entity.PriorityMedium:
		if rq.stats.MediumDepth > 0 {
			rq.stats.MediumDepth--
		}
	case entity.PriorityLow:
		if rq.stats.LowDepth > 0 {
			rq.stats.LowDepth--
		}
	}
}
