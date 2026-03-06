package api

import (
	"context"
	"fmt"
	"net/http"
	"time"
)

// HealthChecker provides health check operations for API
type HealthChecker struct {
	client          *http.Client
	timeout         time.Duration
	baseURL         string
	healthCheckPath string
}

// NewHealthChecker creates a new health checker
func NewHealthChecker(client *http.Client, timeout time.Duration, baseURL, healthCheckPath string) *HealthChecker {
	return &HealthChecker{
		client:          client,
		timeout:         timeout,
		baseURL:         baseURL,
		healthCheckPath: healthCheckPath,
	}
}

// Check performs a health check on API endpoint
// Returns error if connection fails or times out
func (hc *HealthChecker) Check(ctx context.Context) error {
	ctx, cancel := context.WithTimeout(ctx, hc.timeout)
	defer cancel()

	url := fmt.Sprintf("%s%s", hc.baseURL, hc.healthCheckPath)
	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return err
	}

	resp, err := hc.client.Do(req)
	if err != nil {
		return fmt.Errorf("health check failed: %w", err)
	}
	defer func() {
		if err := resp.Body.Close(); err != nil {
			_ = err
		}
	}()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("health check returned status %d", resp.StatusCode)
	}

	return nil
}

// IsHealthy returns bool indicating if API is healthy
func (hc *HealthChecker) IsHealthy(ctx context.Context) bool {
	return hc.Check(ctx) == nil
}
