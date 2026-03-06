package serverless

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

// WARNING: This provider is EXPERIMENTAL. It uses raw HTTP requests for Google
// OAuth2 token acquisition instead of the Google Cloud SDK. It will not handle
// all authentication scenarios (workload identity federation, metadata server, etc.).
// For production use, replace token acquisition with the Google Cloud SDK
// (cloud.google.com/go and golang.org/x/oauth2/google). This implementation is
// suitable for local testing and development only.

// GCPCloudFunctionsProvider implements ServerlessProvider for Google Cloud Functions
type GCPCloudFunctionsProvider struct {
	projectID   string
	region      string
	credentials map[string]string // ServiceAccountJSON base64 encoded
	httpClient  *http.Client
	accessToken string
	tokenExpiry time.Time
}

// GCPProviderConfig contains GCP-specific configuration
type GCPProviderConfig struct {
	ProjectID             string
	Region                string
	ServiceAccountEmail   string
	ServiceAccountKeyJSON string // Base64 encoded or raw JSON
	MaxConnections        int
	Timeout               time.Duration
}

// NewGCPCloudFunctionsProvider creates a new GCP Cloud Functions provider
func NewGCPCloudFunctionsProvider(config *GCPProviderConfig) (*GCPCloudFunctionsProvider, error) {
	transport := &http.Transport{
		MaxIdleConns:        config.MaxConnections,
		MaxIdleConnsPerHost: config.MaxConnections / 10,
		IdleConnTimeout:     90 * time.Second,
	}

	provider := &GCPCloudFunctionsProvider{
		projectID: config.ProjectID,
		region:    config.Region,
		credentials: map[string]string{
			"ServiceAccountEmail": config.ServiceAccountEmail,
			"ServiceAccountKey":   config.ServiceAccountKeyJSON,
		},
		httpClient: &http.Client{
			Transport: transport,
			Timeout:   config.Timeout,
		},
	}

	// Attempt to get access token
	if err := provider.refreshAccessToken(context.Background()); err != nil {
		return nil, fmt.Errorf("failed to obtain GCP access token: %w", err)
	}

	return provider, nil
}

// refreshAccessToken gets a new GCP access token using service account
func (p *GCPCloudFunctionsProvider) refreshAccessToken(ctx context.Context) error {
	// In production, use Google Cloud Go SDK (cloud.google.com/go)
	// This is simplified for demonstration

	// Token endpoint
	tokenURL := "https://oauth2.googleapis.com/token"

	// Create JWT (simplified - use real JWT signing in production)
	grantType := "urn:ietf:params:oauth:grant-type:jwt-bearer"
	scope := "https://www.googleapis.com/auth/cloud-platform"

	data := map[string]string{
		"grant_type": grantType,
		"assertion":  p.credentials["ServiceAccountKey"],
		"scope":      scope,
	}

	payload, _ := json.Marshal(data)

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, tokenURL, bytes.NewReader(payload))
	if err != nil {
		return err
	}

	req.Header.Set("Content-Type", "application/json")

	resp, err := p.httpClient.Do(req)
	if err != nil {
		return err
	}
	defer func() {
		if err := resp.Body.Close(); err != nil {
			_ = err
		}
	}()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("failed to get access token: status %d, body: %s", resp.StatusCode, string(body))
	}

	var result map[string]any
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return err
	}

	p.accessToken, _ = result["access_token"].(string)

	if expiresIn, ok := result["expires_in"].(float64); ok {
		p.tokenExpiry = time.Now().Add(time.Duration(expiresIn) * time.Second)
	} else {
		p.tokenExpiry = time.Now().Add(1 * time.Hour) // Default 1 hour
	}

	return nil
}

// Invoke calls a GCP Cloud Function
func (p *GCPCloudFunctionsProvider) Invoke(ctx context.Context, functionName string, payload any) (any, error) {
	// Check if token needs refresh
	if time.Now().After(p.tokenExpiry) {
		if err := p.refreshAccessToken(ctx); err != nil {
			return nil, fmt.Errorf("token refresh failed: %w", err)
		}
	}

	// Convert payload to JSON
	payloadBytes, err := json.Marshal(payload)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal payload: %w", err)
	}

	// Build GCP Cloud Function URL
	url := fmt.Sprintf(
		"https://%s-run.googleapis.com/%s",
		p.region,
		functionName,
	)

	// Create request
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(payloadBytes))
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	// Add headers
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", p.accessToken))

	// Send request
	resp, err := p.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("gcp cloud function invocation failed: %w", err)
	}
	defer func() {
		if err := resp.Body.Close(); err != nil {
			_ = err
		}
	}()

	// Read response body
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}

	// Check status code
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("gcp cloud function returned error status %d: %s", resp.StatusCode, string(body))
	}

	// Parse response
	var result any
	if err := json.Unmarshal(body, &result); err != nil {
		// If not JSON, return as string
		return string(body), nil
	}

	return result, nil
}

// IsHealthy checks if GCP Cloud Functions service is available
func (p *GCPCloudFunctionsProvider) IsHealthy(ctx context.Context) error {
	// Check access token validity
	if time.Now().After(p.tokenExpiry) {
		if err := p.refreshAccessToken(ctx); err != nil {
			return fmt.Errorf("gcp cloud functions health check failed: %w", err)
		}
	}

	// Verify access to GCP services
	url := "https://www.googleapis.com/discovery/v1/apis/cloudfunctions/v1/rest"

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return fmt.Errorf("failed to create health check request: %w", err)
	}

	req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", p.accessToken))

	resp, err := p.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("gcp cloud functions health check failed: %w", err)
	}
	defer func() {
		if err := resp.Body.Close(); err != nil {
			_ = err
		}
	}()

	if resp.StatusCode >= 500 {
		return fmt.Errorf("gcp cloud functions service unavailable (status %d)", resp.StatusCode)
	}

	return nil
}

// GetProjectID returns the configured GCP project ID
func (p *GCPCloudFunctionsProvider) GetProjectID() string {
	return p.projectID
}

// GetRegion returns the configured GCP region
func (p *GCPCloudFunctionsProvider) GetRegion() string {
	return p.region
}
