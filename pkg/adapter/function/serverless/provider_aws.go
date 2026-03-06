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

// WARNING: This provider is EXPERIMENTAL. It uses raw HTTP requests without proper
// AWS SigV4 request signing. It will not authenticate against real AWS Lambda endpoints.
// For production use, replace the Invoke method with the AWS SDK v2
// (github.com/aws/aws-sdk-go-v2/service/lambda). This implementation is suitable
// for local testing with tools like LocalStack or SAM CLI.

// AWSLambdaProvider implements ServerlessProvider for AWS Lambda
type AWSLambdaProvider struct {
	region      string
	credentials map[string]string // AccessKeyID, SecretAccessKey, SessionToken
	httpClient  *http.Client
	endpoint    string // AWS Lambda endpoint
}

// AWSProviderConfig contains AWS-specific configuration
type AWSProviderConfig struct {
	Region          string
	AccessKeyID     string
	SecretAccessKey string
	SessionToken    string
	Endpoint        string // Optional: for local testing or custom endpoints
	MaxConnections  int
	Timeout         time.Duration
}

// NewAWSLambdaProvider creates a new AWS Lambda provider
func NewAWSLambdaProvider(config *AWSProviderConfig) *AWSLambdaProvider {
	if config.Endpoint == "" {
		config.Endpoint = fmt.Sprintf("https://lambda.%s.amazonaws.com", config.Region)
	}

	transport := &http.Transport{
		MaxIdleConns:        config.MaxConnections,
		MaxIdleConnsPerHost: config.MaxConnections / 10,
		IdleConnTimeout:     90 * time.Second,
	}

	return &AWSLambdaProvider{
		region: config.Region,
		credentials: map[string]string{
			"AccessKeyID":     config.AccessKeyID,
			"SecretAccessKey": config.SecretAccessKey,
			"SessionToken":    config.SessionToken,
		},
		httpClient: &http.Client{
			Transport: transport,
			Timeout:   config.Timeout,
		},
		endpoint: config.Endpoint,
	}
}

// Invoke calls an AWS Lambda function
func (p *AWSLambdaProvider) Invoke(ctx context.Context, functionName string, payload any) (any, error) {
	// Convert payload to JSON
	payloadBytes, err := json.Marshal(payload)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal payload: %w", err)
	}

	// Create URL for Lambda function invocation
	url := fmt.Sprintf("%s/2015-03-31/functions/%s/invocations", p.endpoint, functionName)

	// Create request with payload body
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	// Add payload to request (in production, use AWS SDK for proper signing)
	req.Body = io.NopCloser(bytes.NewReader(payloadBytes))
	req.ContentLength = int64(len(payloadBytes))

	// Add AWS authentication headers (simplified - use AWS SDK in production)
	req.Header.Set("Content-Type", "application/json")
	if p.credentials["SessionToken"] != "" {
		req.Header.Set("X-Amz-Security-Token", p.credentials["SessionToken"])
	}

	// In production, use AWS SDK v2 (github.com/aws/aws-sdk-go-v2) for proper signing
	// This is a simplified version for demonstration

	// Send request
	resp, err := p.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("lambda invocation failed: %w", err)
	}
	defer func() {
		if err := resp.Body.Close(); err != nil {
			// Silently ignore body close errors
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
		return nil, fmt.Errorf("lambda returned error status %d: %s", resp.StatusCode, string(body))
	}

	// Parse response
	var result any
	if err := json.Unmarshal(body, &result); err != nil {
		// If not JSON, return as string
		return string(body), nil
	}

	return result, nil
}

// IsHealthy checks if AWS Lambda service is available
func (p *AWSLambdaProvider) IsHealthy(ctx context.Context) error {
	// Check if we can reach AWS Lambda service
	url := fmt.Sprintf("%s/", p.endpoint)

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return fmt.Errorf("failed to create health check request: %w", err)
	}

	resp, err := p.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("aws lambda health check failed: %w", err)
	}
	defer func() {
		if err := resp.Body.Close(); err != nil {
			// Silently ignore body close errors
			_ = err
		}
	}()

	if resp.StatusCode >= 500 {
		return fmt.Errorf("aws lambda service unavailable (status %d)", resp.StatusCode)
	}

	return nil
}

// GetRegion returns the configured AWS region
func (p *AWSLambdaProvider) GetRegion() string {
	return p.region
}

// GetEndpoint returns the configured endpoint
func (p *AWSLambdaProvider) GetEndpoint() string {
	return p.endpoint
}
