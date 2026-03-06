package service

import (
	"time"
)

// ServiceConfig holds common configuration for all domain services
type ServiceConfig struct {
	// CacheTTL is the default time-to-live for cached transformation results
	CacheTTL time.Duration

	// MetricsEnabled controls whether services emit metrics
	MetricsEnabled bool

	// RetryAttempts is the number of times to retry failed operations
	RetryAttempts int

	// CircuitBreakerThreshold is the failure threshold before opening circuit
	CircuitBreakerThreshold float64
}

// DefaultServiceConfig returns sensible defaults for service configuration
func DefaultServiceConfig() ServiceConfig {
	return ServiceConfig{
		CacheTTL:                5 * time.Minute,
		MetricsEnabled:          true,
		RetryAttempts:           3,
		CircuitBreakerThreshold: 0.8,
	}
}
