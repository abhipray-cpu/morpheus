package shared

import goredis "github.com/redis/go-redis/v9"

// QueueConfig holds configuration shared across all queue implementations
type QueueConfig struct {
	// Capacity and workers
	QueueCapacity int
	MinWorkers    int
	MaxWorkers    int

	// Complexity-based routing
	EnableComplexityRouting bool
	SimpleJobThresholdMs    int
	MediumJobThresholdMs    int

	// Fast path
	EnableFastPath      bool
	FastPathThresholdMs int

	// Backpressure management
	EnableBackpressure bool
	MaxMemoryMB        int64

	// Circuit breaker
	EnableCircuitBreaker       bool
	CircuitBreakerThreshold    float64
	CircuitBreakerMinSamples   int
	CircuitBreakerRecoveryTime int

	// Redis-specific (for redis adapter)
	// RedisAddr is used only when RedisClient is nil — creates a standalone connection.
	RedisAddr string
	QueueName string

	// RedisClient is an optional pre-configured redis.UniversalClient.
	// When set, RedisAddr is ignored. Supports standalone, cluster, and sentinel.
	RedisClient goredis.UniversalClient
}

// DefaultConfig returns default queue configuration
func DefaultConfig() QueueConfig {
	return QueueConfig{
		QueueCapacity:              1000,
		MinWorkers:                 2,
		MaxWorkers:                 100,
		EnableComplexityRouting:    false,
		SimpleJobThresholdMs:       10,
		MediumJobThresholdMs:       100,
		EnableFastPath:             false,
		FastPathThresholdMs:        10,
		EnableBackpressure:         true,
		MaxMemoryMB:                512,
		EnableCircuitBreaker:       true,
		CircuitBreakerThreshold:    0.8,
		CircuitBreakerMinSamples:   10,
		CircuitBreakerRecoveryTime: 5,
		RedisAddr:                  "localhost:6379",
		QueueName:                  "morpheus-queue",
	}
}
