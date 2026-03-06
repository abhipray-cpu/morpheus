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

// WARNING: This provider is EXPERIMENTAL. It uses raw HTTP requests for Azure AD
// OAuth token acquisition instead of the Azure Identity SDK. It will not handle
// all authentication scenarios (managed identity, certificate-based auth, etc.).
// For production use, replace token acquisition with the Azure Identity SDK
// (github.com/Azure/azure-sdk-for-go/sdk/azidentity). This implementation is
// suitable for local testing and development only.

// AzureFunctionsProvider implements ServerlessProvider for Azure Functions
type AzureFunctionsProvider struct {
	resourceGroup string
	functionApp   string
	credentials   map[string]string // SubscriptionID, ClientID, ClientSecret, TenantID
	httpClient    *http.Client
	accessToken   string
	tokenExpiry   time.Time
}

// AzureProviderConfig contains Azure-specific configuration
type AzureProviderConfig struct {
	ResourceGroup  string
	FunctionApp    string
	SubscriptionID string
	ClientID       string
	ClientSecret   string
	TenantID       string
	MaxConnections int
	Timeout        time.Duration
}

// NewAzureFunctionsProvider creates a new Azure Functions provider
func NewAzureFunctionsProvider(config *AzureProviderConfig) (*AzureFunctionsProvider, error) {
	transport := &http.Transport{
		MaxIdleConns:        config.MaxConnections,
		MaxIdleConnsPerHost: config.MaxConnections / 10,
		IdleConnTimeout:     90 * time.Second,
	}

	provider := &AzureFunctionsProvider{
		resourceGroup: config.ResourceGroup,
		functionApp:   config.FunctionApp,
		credentials: map[string]string{
			"SubscriptionID": config.SubscriptionID,
			"ClientID":       config.ClientID,
			"ClientSecret":   config.ClientSecret,
			"TenantID":       config.TenantID,
		},
		httpClient: &http.Client{
			Transport: transport,
			Timeout:   config.Timeout,
		},
	}

	// Attempt to get access token
	if err := provider.refreshAccessToken(context.Background()); err != nil {
		return nil, fmt.Errorf("failed to obtain Azure access token: %w", err)
	}

	return provider, nil
}

// refreshAccessToken gets a new Azure access token
func (p *AzureFunctionsProvider) refreshAccessToken(ctx context.Context) error {
	// In production, use Azure SDK (github.com/Azure/azure-sdk-for-go)
	// This is simplified for demonstration

	// Token endpoint
	tokenURL := fmt.Sprintf("https://login.microsoftonline.com/%s/oauth2/v2.0/token", p.credentials["TenantID"])

	// Request body
	data := map[string]string{
		"grant_type":    "client_credentials",
		"client_id":     p.credentials["ClientID"],
		"client_secret": p.credentials["ClientSecret"],
		"scope":         "https://management.azure.com/.default",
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
			// Silently ignore body close errors
			_ = err
		}
	}()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("failed to get access token: status %d", resp.StatusCode)
	}

	var result map[string]any
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return err
	}

	p.accessToken, _ = result["access_token"].(string)
	p.tokenExpiry = time.Now().Add(time.Duration(result["expires_in"].(float64)) * time.Second)

	return nil
}

// Invoke calls an Azure Function
func (p *AzureFunctionsProvider) Invoke(ctx context.Context, functionName string, payload any) (any, error) {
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

	// Build Azure Function URL
	url := fmt.Sprintf(
		"https://%s.azurewebsites.net/api/%s",
		p.functionApp,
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
		return nil, fmt.Errorf("azure function invocation failed: %w", err)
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
		return nil, fmt.Errorf("azure function returned error status %d: %s", resp.StatusCode, string(body))
	}

	// Parse response
	var result any
	if err := json.Unmarshal(body, &result); err != nil {
		// If not JSON, return as string
		return string(body), nil
	}

	return result, nil
}

// IsHealthy checks if Azure Functions service is available
func (p *AzureFunctionsProvider) IsHealthy(ctx context.Context) error {
	// Check access token validity
	if time.Now().After(p.tokenExpiry) {
		if err := p.refreshAccessToken(ctx); err != nil {
			return fmt.Errorf("azure functions health check failed: %w", err)
		}
	}

	// Check if we can reach the function app
	url := fmt.Sprintf("https://%s.azurewebsites.net/health", p.functionApp)

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return fmt.Errorf("failed to create health check request: %w", err)
	}

	req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", p.accessToken))

	resp, err := p.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("azure functions health check failed: %w", err)
	}
	defer func() {
		if err := resp.Body.Close(); err != nil {
			_ = err
		}
	}()

	if resp.StatusCode >= 500 {
		return fmt.Errorf("azure functions service unavailable (status %d)", resp.StatusCode)
	}

	return nil
}

// GetResourceGroup returns the configured resource group
func (p *AzureFunctionsProvider) GetResourceGroup() string {
	return p.resourceGroup
}

// GetFunctionApp returns the configured function app name
func (p *AzureFunctionsProvider) GetFunctionApp() string {
	return p.functionApp
}
