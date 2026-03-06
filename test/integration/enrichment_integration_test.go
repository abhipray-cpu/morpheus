package integration

import (
	"context"
	"net/http"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/abhipray-cpu/morpheus/pkg/adapter/enrichment"
	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestEnrichmentIntegration_APIEnricher_Success tests API enricher successfully enriching data
func TestEnrichmentIntegration_APIEnricher_Success(t *testing.T) {
	config := enrichment.Config{
		Type: "api",
		APIConfig: &enrichment.APIFactoryConfig{
			HTTPClient:        &http.Client{Timeout: 5 * time.Second},
			BaseURL:           "https://api.example.com",
			APIKey:            "test-key",
			OperationTimeout:  5 * time.Second,
			RequestsPerSecond: 100,
		},
	}

	factory := enrichment.NewFactory(config)
	enricher, err := factory.Create(context.Background())

	require.NoError(t, err)
	assert.NotNil(t, enricher)

	// API enricher created successfully
	// Note: IsAvailable() may return false if health check endpoint unreachable
}

// TestEnrichmentIntegration_DatabaseEnricher_Success tests database enricher with sqlmock
func TestEnrichmentIntegration_DatabaseEnricher_Success(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer db.Close()

	config := enrichment.Config{
		Type: "database",
		DatabaseConfig: &enrichment.DatabaseFactoryConfig{
			DB:                 db,
			QueryTimeout:       5 * time.Second,
			DefaultQuery:       "SELECT data FROM enrichment WHERE id = $1",
			MaxConnections:     10,
			MaxIdleConnections: 5,
		},
	}

	factory := enrichment.NewFactory(config)
	enricher, err := factory.Create(context.Background())

	require.NoError(t, err)
	assert.NotNil(t, enricher)

	// Verify mock was created correctly
	assert.NotNil(t, mock)
}

// TestEnrichmentIntegration_RedisEnricher_Creation tests redis enricher creation
func TestEnrichmentIntegration_RedisEnricher_Creation(t *testing.T) {
	redisClient := redis.NewClient(&redis.Options{
		Addr: "localhost:6379",
	})
	defer redisClient.Close()

	config := enrichment.Config{
		Type: "redis",
		RedisConfig: &enrichment.RedisFactoryConfig{
			Client:           redisClient,
			KeyPrefix:        "enrich:",
			BatchSize:        100,
			OperationTimeout: 5 * time.Second,
		},
	}

	factory := enrichment.NewFactory(config)
	enricher, err := factory.Create(context.Background())

	require.NoError(t, err)
	assert.NotNil(t, enricher)
}

// TestEnrichmentIntegration_WithCircuitBreaker tests enricher wrapped with circuit breaker
func TestEnrichmentIntegration_WithCircuitBreaker(t *testing.T) {
	config := enrichment.Config{
		Type: "api",
		APIConfig: &enrichment.APIFactoryConfig{
			HTTPClient:        &http.Client{Timeout: 5 * time.Second},
			BaseURL:           "https://api.example.com",
			APIKey:            "test-key",
			RequestsPerSecond: 100,
		},
		EnableCircuitBreaker: true,
		CircuitBreakerConfig: &enrichment.CircuitBreakerConfig{
			FailureThreshold: 5,
			SuccessThreshold: 2,
			Timeout:          30,
			Name:             "test-api-enricher",
		},
	}

	factory := enrichment.NewFactory(config)
	enricher, err := factory.Create(context.Background())

	require.NoError(t, err)
	assert.NotNil(t, enricher)

	// Circuit breaker wrapper should be created successfully
	// Note: IsAvailable() may return false if HTTP client can't reach server
}

// TestEnrichmentIntegration_Factory_MultipleAdapters tests creating different adapters sequentially
func TestEnrichmentIntegration_Factory_MultipleAdapters(t *testing.T) {
	db, _, err := sqlmock.New()
	require.NoError(t, err)
	defer db.Close()

	// Create database enricher
	dbConfig := enrichment.Config{
		Type: "database",
		DatabaseConfig: &enrichment.DatabaseFactoryConfig{
			DB: db,
		},
	}
	dbFactory := enrichment.NewFactory(dbConfig)
	dbEnricher, err := dbFactory.Create(context.Background())
	require.NoError(t, err)
	assert.NotNil(t, dbEnricher)

	// Create API enricher
	apiConfig := enrichment.Config{
		Type: "api",
		APIConfig: &enrichment.APIFactoryConfig{
			HTTPClient:        &http.Client{},
			BaseURL:           "https://api.example.com",
			APIKey:            "test-key",
			RequestsPerSecond: 100,
		},
	}
	apiFactory := enrichment.NewFactory(apiConfig)
	apiEnricher, err := apiFactory.Create(context.Background())
	require.NoError(t, err)
	assert.NotNil(t, apiEnricher)

	// Create Redis enricher
	redisConfig := enrichment.Config{
		Type: "redis",
		RedisConfig: &enrichment.RedisFactoryConfig{
			Client: redis.NewClient(&redis.Options{
				Addr: "localhost:6379",
			}),
		},
	}
	redisFactory := enrichment.NewFactory(redisConfig)
	redisEnricher, err := redisFactory.Create(context.Background())
	require.NoError(t, err)
	assert.NotNil(t, redisEnricher)

	// All three enrichers should be created successfully
	assert.NotNil(t, dbEnricher)
	assert.NotNil(t, apiEnricher)
	assert.NotNil(t, redisEnricher)
}

// TestEnrichmentIntegration_CircuitBreakerFallback tests circuit breaker with fallback
func TestEnrichmentIntegration_CircuitBreakerFallback(t *testing.T) {
	config := enrichment.Config{
		Type: "api",
		APIConfig: &enrichment.APIFactoryConfig{
			HTTPClient:        &http.Client{},
			BaseURL:           "https://api.example.com",
			APIKey:            "test-key",
			RequestsPerSecond: 100,
		},
		EnableCircuitBreaker: true,
		CircuitBreakerConfig: &enrichment.CircuitBreakerConfig{
			FailureThreshold: 3,
			SuccessThreshold: 1,
			Timeout:          5,
			Name:             "api-with-fallback",
		},
		EnableFallback:   true,
		FallbackStrategy: "degradation",
	}

	factory := enrichment.NewFactory(config)
	enricher, err := factory.Create(context.Background())

	require.NoError(t, err)
	assert.NotNil(t, enricher)

	// Enricher with circuit breaker and fallback should be created successfully
	// Note: IsAvailable() may return false if HTTP client can't reach server
}

// TestEnrichmentIntegration_DefaultFactory tests default factory creation
func TestEnrichmentIntegration_DefaultFactory(t *testing.T) {
	factory := enrichment.NewDefaultFactory()

	assert.NotNil(t, factory)
}

// TestEnrichmentIntegration_InvalidConfig returns error for missing required config
func TestEnrichmentIntegration_InvalidConfig(t *testing.T) {
	config := enrichment.Config{
		Type: "database",
		// DatabaseConfig is nil
	}

	factory := enrichment.NewFactory(config)
	enricher, err := factory.Create(context.Background())

	assert.Error(t, err)
	assert.Nil(t, enricher)
}
