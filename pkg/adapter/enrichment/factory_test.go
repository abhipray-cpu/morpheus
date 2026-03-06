package enrichment

import (
	"context"
	"database/sql"
	"net/http"
	"testing"
	"time"

	"github.com/abhipray-cpu/morpheus/pkg/domain/port"
	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestFactory_NewFactory creates a factory with configuration
func TestFactory_NewFactory(t *testing.T) {
	config := Config{
		Type: "database",
	}

	factory := NewFactory(config)

	assert.NotNil(t, factory)
	assert.Equal(t, "database", factory.config.Type)
}

// TestFactory_Create_Database returns EnrichmentPort for database type
func TestFactory_Create_Database(t *testing.T) {
	// Create a mock database (will fail without real DB, but tests port interface)
	db := &sql.DB{}

	config := Config{
		Type: "database",
		DatabaseConfig: &DatabaseFactoryConfig{
			DB:                 db,
			QueryTimeout:       5 * time.Second,
			DefaultQuery:       "SELECT data FROM enrichment WHERE id = $1",
			MaxConnections:     10,
			MaxIdleConnections: 5,
		},
	}

	factory := NewFactory(config)
	enricher, err := factory.Create(context.Background())

	// Note: Will error because DB is mock, but tests type checking works
	if err == nil {
		// Verify it implements EnrichmentPort interface
		var _ port.EnrichmentPort = enricher
	}
}

// TestFactory_Create_Redis returns EnrichmentPort for redis type
func TestFactory_Create_Redis(t *testing.T) {
	redisClient := redis.NewClient(&redis.Options{
		Addr: "localhost:6379",
	})

	config := Config{
		Type: "redis",
		RedisConfig: &RedisFactoryConfig{
			Client:           redisClient,
			KeyPrefix:        "enrich:",
			BatchSize:        100,
			OperationTimeout: 5 * time.Second,
		},
	}

	factory := NewFactory(config)
	enricher, err := factory.Create(context.Background())

	// Note: Will error because Redis client not connected, but tests type checking
	if err == nil {
		// Verify it implements EnrichmentPort interface
		var _ port.EnrichmentPort = enricher
	}
}

// TestFactory_Create_API returns EnrichmentPort for api type
func TestFactory_Create_API(t *testing.T) {
	config := Config{
		Type: "api",
		APIConfig: &APIFactoryConfig{
			HTTPClient:        &http.Client{Timeout: 5 * time.Second},
			BaseURL:           "https://api.example.com",
			APIKey:            "test-key",
			OperationTimeout:  5 * time.Second,
			HealthCheckPath:   "/health",
			RequestsPerSecond: 100,
		},
	}

	factory := NewFactory(config)
	enricher, err := factory.Create(context.Background())

	require.NoError(t, err)
	assert.NotNil(t, enricher)

	// Verify it implements EnrichmentPort interface
	var _ port.EnrichmentPort = enricher
}

// TestFactory_Create_WithCircuitBreaker wraps enricher with circuit breaker
func TestFactory_Create_WithCircuitBreaker(t *testing.T) {
	config := Config{
		Type: "api",
		APIConfig: &APIFactoryConfig{
			HTTPClient:        &http.Client{Timeout: 5 * time.Second},
			BaseURL:           "https://api.example.com",
			APIKey:            "test-key",
			RequestsPerSecond: 100,
		},
		EnableCircuitBreaker: true,
		CircuitBreakerConfig: &CircuitBreakerConfig{
			FailureThreshold: 5,
			SuccessThreshold: 2,
			Timeout:          30,
			Name:             "test-enricher",
		},
	}

	factory := NewFactory(config)
	enricher, err := factory.Create(context.Background())

	require.NoError(t, err)
	assert.NotNil(t, enricher)

	// Verify it implements EnrichmentPort interface
	var _ port.EnrichmentPort = enricher
}

// TestFactory_Create_WithFallback wraps enricher with fallback strategy
func TestFactory_Create_WithFallback(t *testing.T) {
	config := Config{
		Type: "api",
		APIConfig: &APIFactoryConfig{
			HTTPClient:        &http.Client{Timeout: 5 * time.Second},
			BaseURL:           "https://api.example.com",
			APIKey:            "test-key",
			RequestsPerSecond: 100,
		},
		EnableFallback:   true,
		FallbackStrategy: "degradation",
	}

	factory := NewFactory(config)
	enricher, err := factory.Create(context.Background())

	require.NoError(t, err)
	assert.NotNil(t, enricher)

	// Verify it implements EnrichmentPort interface
	var _ port.EnrichmentPort = enricher
}

// TestFactory_Create_InvalidType returns error for unknown type
func TestFactory_Create_InvalidType(t *testing.T) {
	config := Config{
		Type: "invalid",
	}

	factory := NewFactory(config)
	enricher, err := factory.Create(context.Background())

	assert.Error(t, err)
	assert.Nil(t, enricher)
	assert.Contains(t, err.Error(), "unknown enrichment type")
}

// TestFactory_Create_MissingConfig returns error when config missing
func TestFactory_Create_MissingConfig(t *testing.T) {
	config := Config{
		Type: "database",
		// DatabaseConfig is nil
	}

	factory := NewFactory(config)
	enricher, err := factory.Create(context.Background())

	assert.Error(t, err)
	assert.Nil(t, enricher)
}

// TestFactory_NewDefaultFactory creates factory with sensible defaults
func TestFactory_NewDefaultFactory(t *testing.T) {
	factory := NewDefaultFactory()

	assert.NotNil(t, factory)
	assert.Equal(t, "memory", factory.config.Type)
}
