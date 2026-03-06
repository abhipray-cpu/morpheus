package redis

import (
	"context"
	"encoding/json"
	"strings"
	"time"

	"github.com/abhipray-cpu/morpheus/pkg/adapter/enrichment/shared"
	errorpkg "github.com/abhipray-cpu/morpheus/pkg/adapter/error"
	"github.com/abhipray-cpu/morpheus/pkg/domain/entity"
	"github.com/abhipray-cpu/morpheus/pkg/domain/port"
	"github.com/redis/go-redis/v9"
)

// RedisEnricher implements the EnrichmentPort interface using Redis as backend.
// Supports single and batch enrichment with pipelining.
//
// Works transparently with standalone Redis, Redis Cluster, and Redis Sentinel
// via the redis.UniversalClient interface.
type RedisEnricher struct {
	client      redis.UniversalClient
	config      Config
	coordinator *errorpkg.Coordinator
}

// NewRedisEnricher creates a new Redis enrichment adapter
// Validates configuration and returns error if invalid
func NewRedisEnricher(config Config) (port.EnrichmentPort, error) {
	if err := config.Validate(); err != nil {
		return nil, err
	}

	// Create retry handler
	retry := errorpkg.NewRetryHandler(errorpkg.RetryConfig{
		MaxAttempts:  3,
		InitialDelay: 100 * time.Millisecond,
		MaxDelay:     5 * time.Second,
		Multiplier:   2.0,
	})

	// Create circuit breaker
	circuit := shared.NewCircuitBreaker(shared.CircuitBreakerConfig{
		FailureThreshold: 5,
		SuccessThreshold: 2,
		Timeout:          30 * time.Second,
	})

	// Create coordinator
	coordinator := errorpkg.NewCoordinator(
		errorpkg.CoordinatorConfig{
			EnableRetry:   true,
			EnableCircuit: true,
			EnableDLQ:     false,
		},
		retry,
		circuit,
		nil, // No DLQ for Redis enricher
	)

	return &RedisEnricher{
		client:      config.Client,
		config:      config,
		coordinator: coordinator,
	}, nil
}

// Enrich fetches enrichment data from Redis for a single key
// Returns original data if key not found, merged data if found
// Uses coordinator for automatic retry, circuit breaking, and error handling
func (re *RedisEnricher) Enrich(ctx context.Context, key string, data map[string]any) (map[string]any, error) {
	// Create job for error handling coordinator
	job := entity.NewJob(key, entity.PriorityHigh, data)

	var result map[string]any

	// Execute with coordinator (handles retry, circuit breaker, DLQ)
	err := re.coordinator.Execute(ctx, job, func(ctx context.Context) error {
		queryCtx, cancel := context.WithTimeout(ctx, re.config.OperationTimeout)
		defer cancel()

		fullKey := re.config.KeyPrefix + key

		val, err := re.client.Get(queryCtx, fullKey).Result()
		if err == redis.Nil {
			result = data
			return nil
		}
		if err != nil {
			// Classify Redis errors
			if isRetriableRedisError(err) {
				return errorpkg.NewRetryableError(err)
			}
			return errorpkg.NewNonRetryableError(err)
		}

		var enrichment map[string]any
		if err := json.Unmarshal([]byte(val), &enrichment); err != nil {
			// JSON unmarshal errors are non-retriable
			return errorpkg.NewNonRetryableError(err)
		}

		result = mergeData(data, enrichment)
		return nil
	})

	if err != nil {
		return nil, err
	}

	return result, nil
}

// isRetriableRedisError determines if a Redis error should be retried
func isRetriableRedisError(err error) bool {
	if err == nil {
		return false
	}
	errStr := strings.ToLower(err.Error())
	// Common retriable Redis errors
	retriableErrors := []string{
		"connection refused",
		"connection reset",
		"connection lost",
		"broken pipe",
		"timeout",
		"temporary",
		"pool exhausted",
		"i/o timeout",
		"network",
	}
	for _, retriable := range retriableErrors {
		if strings.Contains(errStr, retriable) {
			return true
		}
	}
	return false
}

// BatchEnrich fetches enrichment data for multiple keys using pipelining
// More efficient than individual Enrich calls for batch operations
// Uses coordinator for automatic retry, circuit breaking, and error handling
func (re *RedisEnricher) BatchEnrich(ctx context.Context, keys []string, data []map[string]any) ([]map[string]any, error) {
	if len(keys) == 0 {
		return []map[string]any{}, nil
	}

	// Create job for batch operation
	job := entity.NewJob("batch", entity.PriorityMedium, map[string]any{
		"keys": keys,
	})

	var results []map[string]any

	// Execute with coordinator
	err := re.coordinator.Execute(ctx, job, func(ctx context.Context) error {
		queryCtx, cancel := context.WithTimeout(ctx, re.config.OperationTimeout)
		defer cancel()

		// Use pipelining for efficiency
		pipe := re.client.Pipeline()

		cmds := make([]*redis.StringCmd, len(keys))
		for i, key := range keys {
			fullKey := re.config.KeyPrefix + key
			cmds[i] = pipe.Get(queryCtx, fullKey)
		}

		_, pipeErr := pipe.Exec(queryCtx)
		if pipeErr != nil && pipeErr != redis.Nil {
			// Classify pipeline errors
			if isRetriableRedisError(pipeErr) {
				return errorpkg.NewRetryableError(pipeErr)
			}
			return errorpkg.NewNonRetryableError(pipeErr)
		}

		results = make([]map[string]any, len(keys))
		for i, cmd := range cmds {
			val, cmdErr := cmd.Result()
			if cmdErr == redis.Nil {
				results[i] = data[i]
				continue
			}
			if cmdErr != nil {
				results[i] = data[i]
				continue
			}

			var enrichment map[string]any
			if err := json.Unmarshal([]byte(val), &enrichment); err != nil {
				results[i] = data[i]
				continue
			}

			results[i] = mergeData(data[i], enrichment)
		}

		return nil
	})

	if err != nil {
		return nil, err
	}

	return results, nil
}

// IsAvailable checks if Redis is reachable and healthy
func (re *RedisEnricher) IsAvailable(ctx context.Context) bool {
	ctx, cancel := context.WithTimeout(ctx, re.config.OperationTimeout)
	defer cancel()

	return re.client.Ping(ctx).Err() == nil
}

// mergeData merges enrichment data into original data
// Enrichment data takes precedence in case of key conflicts
func mergeData(original, enrichment map[string]any) map[string]any {
	result := make(map[string]any)
	for k, v := range original {
		result[k] = v
	}
	for k, v := range enrichment {
		result[k] = v
	}
	return result
}
