package api

import (
	"fmt"
	"net/http"
	"time"
)

// Config holds API enricher configuration
type Config struct {
	Client            *http.Client
	BaseURL           string
	APIKey            string
	OperationTimeout  time.Duration
	HealthCheckPath   string
	RequestsPerSecond float64
}

// NewConfig creates a new Config with sensible defaults
func NewConfig(baseURL, apiKey string, client *http.Client) Config {
	return Config{
		Client:            client,
		BaseURL:           baseURL,
		APIKey:            apiKey,
		OperationTimeout:  5 * time.Second,
		HealthCheckPath:   "/health",
		RequestsPerSecond: 100,
	}
}

// Validate checks if configuration is valid
// Returns error if any required field is missing or invalid
func (c Config) Validate() error {
	if c.Client == nil {
		return fmt.Errorf("client is required")
	}
	if c.BaseURL == "" {
		return fmt.Errorf("BaseURL is required")
	}
	if c.APIKey == "" {
		return fmt.Errorf("APIKey is required")
	}
	if c.OperationTimeout == 0 {
		return fmt.Errorf("OperationTimeout is required")
	}
	if c.HealthCheckPath == "" {
		return fmt.Errorf("HealthCheckPath is required")
	}
	if c.RequestsPerSecond <= 0 {
		return fmt.Errorf("RequestsPerSecond must be > 0")
	}
	return nil
}
