package valueobject

import (
	"time"
)

// TransformConfig holds transformation configuration
type TransformConfig struct {
	CacheEnabled       bool
	CacheTTL           time.Duration
	MaxTransformCount  int
	MaxPayloadSize     int64
	Timeout            time.Duration
	RetryAttempts      int
	CircuitBreakerOpen bool
}

// NewTransformConfig creates a config with sensible defaults
func NewTransformConfig() *TransformConfig {
	return &TransformConfig{
		CacheEnabled:       true,
		CacheTTL:           5 * time.Minute,
		MaxTransformCount:  100,
		MaxPayloadSize:     int64(100 * 1024 * 1024), // 100MB as int64
		Timeout:            10 * time.Second,
		RetryAttempts:      3,
		CircuitBreakerOpen: false,
	}
}

// Validate checks if config values are valid
func (c *TransformConfig) Validate() error {
	if c.CacheTTL <= 0 {
		return NewValidationError("cache TTL must be greater than 0")
	}

	if c.MaxTransformCount <= 0 {
		return NewValidationError("max transform count must be greater than 0")
	}

	if c.MaxPayloadSize <= 0 {
		return NewValidationError("max payload size must be greater than 0")
	}

	if c.Timeout <= 0 {
		return NewValidationError("timeout must be greater than 0")
	}

	if c.RetryAttempts < 0 {
		return NewValidationError("retry attempts cannot be negative")
	}

	return nil
}

// WithCacheTTL returns a new config with updated cache TTL
func (c *TransformConfig) WithCacheTTL(ttl time.Duration) *TransformConfig {
	config := c.Clone()
	config.CacheTTL = ttl
	return config
}

// WithMaxTransformCount returns a new config with updated max transform count
func (c *TransformConfig) WithMaxTransformCount(count int) *TransformConfig {
	config := c.Clone()
	config.MaxTransformCount = count
	return config
}

// WithCacheDisabled returns a new config with cache disabled
func (c *TransformConfig) WithCacheDisabled() *TransformConfig {
	config := c.Clone()
	config.CacheEnabled = false
	return config
}

// WithMaxPayloadSize returns a new config with updated max payload size
func (c *TransformConfig) WithMaxPayloadSize(size int64) *TransformConfig {
	config := c.Clone()
	config.MaxPayloadSize = size
	return config
}

// WithTimeout returns a new config with updated timeout
func (c *TransformConfig) WithTimeout(timeout time.Duration) *TransformConfig {
	config := c.Clone()
	config.Timeout = timeout
	return config
}

// Clone creates an independent copy of the config
func (c *TransformConfig) Clone() *TransformConfig {
	return &TransformConfig{
		CacheEnabled:       c.CacheEnabled,
		CacheTTL:           c.CacheTTL,
		MaxTransformCount:  c.MaxTransformCount,
		MaxPayloadSize:     c.MaxPayloadSize,
		Timeout:            c.Timeout,
		RetryAttempts:      c.RetryAttempts,
		CircuitBreakerOpen: c.CircuitBreakerOpen,
	}
}
