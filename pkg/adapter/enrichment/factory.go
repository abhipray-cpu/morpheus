package enrichment

import (
	"context"
	"database/sql"
	"fmt"
	"net/http"
	"time"

	"github.com/abhipray-cpu/morpheus/pkg/adapter/enrichment/api"
	"github.com/abhipray-cpu/morpheus/pkg/adapter/enrichment/database"
	"github.com/abhipray-cpu/morpheus/pkg/adapter/enrichment/redis"
	"github.com/abhipray-cpu/morpheus/pkg/adapter/enrichment/shared"
	"github.com/abhipray-cpu/morpheus/pkg/domain/port"
	goredis "github.com/redis/go-redis/v9"
)

// Config holds enrichment factory configuration
type Config struct {
	// Type of enricher: "database", "redis", or "api"
	Type string

	// Adapter-specific configurations
	DatabaseConfig *DatabaseFactoryConfig
	RedisConfig    *RedisFactoryConfig
	APIConfig      *APIFactoryConfig

	// Resilience settings
	EnableCircuitBreaker bool
	CircuitBreakerConfig *CircuitBreakerConfig
	EnableFallback       bool
	FallbackStrategy     string // "partial", "stale", "degradation"
}

// DatabaseFactoryConfig for creating database enricher
type DatabaseFactoryConfig struct {
	DB                 *sql.DB
	QueryTimeout       time.Duration
	DefaultQuery       string
	MaxConnections     int
	MaxIdleConnections int
	ConnectTimeout     time.Duration
}

// RedisFactoryConfig for creating redis enricher.
// Client accepts redis.UniversalClient for standalone, cluster, or sentinel Redis.
type RedisFactoryConfig struct {
	Client           goredis.UniversalClient
	KeyPrefix        string
	BatchSize        int
	OperationTimeout time.Duration
}

// APIFactoryConfig for creating api enricher
type APIFactoryConfig struct {
	HTTPClient        *http.Client
	BaseURL           string
	APIKey            string
	OperationTimeout  time.Duration
	HealthCheckPath   string
	RequestsPerSecond float64
}

// CircuitBreakerConfig holds circuit breaker settings
type CircuitBreakerConfig struct {
	FailureThreshold int
	SuccessThreshold int
	Timeout          int // seconds
	Name             string
}

// Factory creates enrichment adapters
type Factory struct {
	config Config
}

// NewFactory creates a new enrichment factory
func NewFactory(config Config) *Factory {
	return &Factory{
		config: config,
	}
}

// NewDefaultFactory creates factory with sensible defaults
func NewDefaultFactory() *Factory {
	return NewFactory(Config{
		Type: "memory", // Placeholder for default
	})
}

// Create creates an EnrichmentPort adapter based on configuration
func (f *Factory) Create(ctx context.Context) (port.EnrichmentPort, error) {
	// Validate type
	if f.config.Type == "" {
		return nil, fmt.Errorf("enrichment type is required")
	}

	var enricher port.EnrichmentPort
	var err error

	// Create base adapter based on type
	switch f.config.Type {
	case "database":
		enricher, err = f.createDatabaseEnricher()
	case "redis":
		enricher, err = f.createRedisEnricher()
	case "api":
		enricher, err = f.createAPIEnricher()
	default:
		return nil, fmt.Errorf("unknown enrichment type: %s", f.config.Type)
	}

	if err != nil {
		return nil, err
	}

	// Wrap with circuit breaker if enabled
	if f.config.EnableCircuitBreaker && f.config.CircuitBreakerConfig != nil {
		enricher = f.wrapWithCircuitBreaker(enricher)
	}

	// Wrap with fallback strategy if enabled
	if f.config.EnableFallback {
		enricher = f.wrapWithFallback(enricher)
	}

	return enricher, nil
}

// createDatabaseEnricher creates a database enrichment adapter
func (f *Factory) createDatabaseEnricher() (port.EnrichmentPort, error) {
	if f.config.DatabaseConfig == nil {
		return nil, fmt.Errorf("database config is required for database enricher")
	}

	cfg := f.config.DatabaseConfig
	if cfg.DB == nil {
		return nil, fmt.Errorf("database connection is required")
	}

	// Convert to database adapter config with defaults
	dbConfig := database.Config{
		QueryTimeout:       cfg.QueryTimeout,
		DefaultQuery:       cfg.DefaultQuery,
		MaxConnections:     cfg.MaxConnections,
		MaxIdleConnections: cfg.MaxIdleConnections,
		ConnectTimeout:     cfg.ConnectTimeout,
	}

	// Apply defaults
	if dbConfig.QueryTimeout == 0 {
		dbConfig.QueryTimeout = 5 * time.Second
	}
	if dbConfig.MaxConnections == 0 {
		dbConfig.MaxConnections = 25
	}
	if dbConfig.MaxIdleConnections == 0 {
		dbConfig.MaxIdleConnections = 5
	}
	if dbConfig.ConnectTimeout == 0 {
		dbConfig.ConnectTimeout = 3 * time.Second
	}

	return database.NewDatabaseEnricher(cfg.DB, dbConfig), nil
}

// createRedisEnricher creates a Redis enrichment adapter
func (f *Factory) createRedisEnricher() (port.EnrichmentPort, error) {
	if f.config.RedisConfig == nil {
		return nil, fmt.Errorf("redis config is required for redis enricher")
	}

	cfg := f.config.RedisConfig
	if cfg.Client == nil {
		return nil, fmt.Errorf("redis client is required")
	}

	// Convert to redis adapter config with defaults
	redisConfig := redis.Config{
		Client:           cfg.Client,
		KeyPrefix:        cfg.KeyPrefix,
		BatchSize:        cfg.BatchSize,
		OperationTimeout: cfg.OperationTimeout,
	}

	// Apply defaults
	if redisConfig.KeyPrefix == "" {
		redisConfig.KeyPrefix = "enrich:"
	}
	if redisConfig.BatchSize == 0 {
		redisConfig.BatchSize = 100
	}
	if redisConfig.OperationTimeout == 0 {
		redisConfig.OperationTimeout = 5 * time.Second
	}

	return redis.NewRedisEnricher(redisConfig)
}

// createAPIEnricher creates an API enrichment adapter
func (f *Factory) createAPIEnricher() (port.EnrichmentPort, error) {
	if f.config.APIConfig == nil {
		return nil, fmt.Errorf("api config is required for api enricher")
	}

	cfg := f.config.APIConfig
	if cfg.HTTPClient == nil {
		cfg.HTTPClient = &http.Client{}
	}
	if cfg.BaseURL == "" {
		return nil, fmt.Errorf("api base URL is required")
	}
	if cfg.APIKey == "" {
		return nil, fmt.Errorf("api key is required")
	}

	// Convert to api adapter config with defaults
	apiConfig := api.Config{
		Client:            cfg.HTTPClient,
		BaseURL:           cfg.BaseURL,
		APIKey:            cfg.APIKey,
		OperationTimeout:  cfg.OperationTimeout,
		HealthCheckPath:   cfg.HealthCheckPath,
		RequestsPerSecond: cfg.RequestsPerSecond,
	}

	// Apply defaults
	if apiConfig.OperationTimeout == 0 {
		apiConfig.OperationTimeout = 5 * time.Second
	}
	if apiConfig.HealthCheckPath == "" {
		apiConfig.HealthCheckPath = "/health"
	}
	if apiConfig.RequestsPerSecond == 0 {
		apiConfig.RequestsPerSecond = 100
	}

	return api.NewAPIEnricher(apiConfig)
}

// wrapWithCircuitBreaker wraps enricher with circuit breaker protection
func (f *Factory) wrapWithCircuitBreaker(enricher port.EnrichmentPort) port.EnrichmentPort {
	cbConfig := shared.DefaultCircuitBreakerConfig(f.config.CircuitBreakerConfig.Name)
	if f.config.CircuitBreakerConfig.FailureThreshold > 0 {
		cbConfig.FailureThreshold = f.config.CircuitBreakerConfig.FailureThreshold
	}
	if f.config.CircuitBreakerConfig.SuccessThreshold > 0 {
		cbConfig.SuccessThreshold = f.config.CircuitBreakerConfig.SuccessThreshold
	}
	if f.config.CircuitBreakerConfig.Timeout > 0 {
		cbConfig.Timeout = time.Duration(f.config.CircuitBreakerConfig.Timeout) * time.Second
	}

	cb := shared.NewCircuitBreaker(cbConfig)
	return &circuitBreakerWrapper{
		underlying: enricher,
		breaker:    cb,
	}
}

// wrapWithFallback wraps enricher with fallback strategy (Future enhancement)
func (f *Factory) wrapWithFallback(enricher port.EnrichmentPort) port.EnrichmentPort {
	// For now, return enricher as-is
	// Fallback handling can be implemented in application layer
	return enricher
}

// circuitBreakerWrapper wraps an enricher with circuit breaker
type circuitBreakerWrapper struct {
	underlying port.EnrichmentPort
	breaker    *shared.CircuitBreaker
}

// Enrich wraps enrichment with circuit breaker
func (cbw *circuitBreakerWrapper) Enrich(ctx context.Context, key string, data map[string]any) (map[string]any, error) {
	var result map[string]any
	err := cbw.breaker.Call(ctx, func(c context.Context) error {
		var enrichErr error
		result, enrichErr = cbw.underlying.Enrich(c, key, data)
		return enrichErr
	})
	return result, err
}

// BatchEnrich wraps batch enrichment with circuit breaker
func (cbw *circuitBreakerWrapper) BatchEnrich(ctx context.Context, keys []string, data []map[string]any) ([]map[string]any, error) {
	var result []map[string]any
	err := cbw.breaker.Call(ctx, func(c context.Context) error {
		var enrichErr error
		result, enrichErr = cbw.underlying.BatchEnrich(c, keys, data)
		return enrichErr
	})
	return result, err
}

// IsAvailable checks if enricher is available
func (cbw *circuitBreakerWrapper) IsAvailable(ctx context.Context) bool {
	// If circuit is open, not available
	if cbw.breaker.GetState() == shared.StateOpen {
		return false
	}
	return cbw.underlying.IsAvailable(ctx)
}
