package queue

import (
	"fmt"

	"github.com/abhipray-cpu/morpheus/pkg/adapter/queue/memory"
	"github.com/abhipray-cpu/morpheus/pkg/adapter/queue/redis"
	"github.com/abhipray-cpu/morpheus/pkg/adapter/queue/shared"
	"github.com/abhipray-cpu/morpheus/pkg/domain/port"
)

// Factory creates queue adapters based on configuration
type Factory struct {
	config shared.QueueConfig
}

// NewFactory creates a new queue factory with given config
func NewFactory(config shared.QueueConfig) *Factory {
	return &Factory{
		config: config,
	}
}

// NewDefaultFactory creates a factory with default configuration
func NewDefaultFactory() *Factory {
	return NewFactory(shared.DefaultConfig())
}

// Create returns a QueuePort implementation based on factory configuration
// Supported types: "memory", "redis"
func (f *Factory) Create(queueType string) (port.QueuePort, error) {
	switch queueType {
	case "memory":
		return f.createMemoryQueue()
	case "redis":
		return f.createRedisQueue()
	default:
		return nil, fmt.Errorf("unknown queue type: %s", queueType)
	}
}

// createMemoryQueue creates an in-memory queue adapter
func (f *Factory) createMemoryQueue() (port.QueuePort, error) {
	// Convert shared config to memory config
	memConfig := memory.QueueConfig{
		QueueCapacity:              f.config.QueueCapacity,
		MinWorkers:                 f.config.MinWorkers,
		MaxWorkers:                 f.config.MaxWorkers,
		EnableComplexityRouting:    f.config.EnableComplexityRouting,
		SimpleJobThresholdMs:       f.config.SimpleJobThresholdMs,
		MediumJobThresholdMs:       f.config.MediumJobThresholdMs,
		EnableFastPath:             f.config.EnableFastPath,
		FastPathThresholdMs:        f.config.FastPathThresholdMs,
		EnableBackpressure:         f.config.EnableBackpressure,
		MaxMemoryMB:                f.config.MaxMemoryMB,
		EnableCircuitBreaker:       f.config.EnableCircuitBreaker,
		CircuitBreakerThreshold:    f.config.CircuitBreakerThreshold,
		CircuitBreakerMinSamples:   f.config.CircuitBreakerMinSamples,
		CircuitBreakerRecoveryTime: f.config.CircuitBreakerRecoveryTime,
	}
	return memory.NewMemoryQueueWithConfig(memConfig), nil
}

// createRedisQueue creates a Redis-backed queue adapter
func (f *Factory) createRedisQueue() (port.QueuePort, error) {
	redisConfig := redis.QueueConfig{
		RedisAddr:     f.config.RedisAddr,
		Client:        f.config.RedisClient,
		QueueName:     f.config.QueueName,
		QueueCapacity: f.config.QueueCapacity,
	}
	return redis.NewRedisQueueWithConfig(redisConfig)
}
