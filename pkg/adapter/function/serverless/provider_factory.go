package serverless

import (
	"fmt"
	"time"
)

// ProviderFactory creates the appropriate ServerlessProvider based on configuration
type ProviderFactory struct{}

// CreateProvider creates a ServerlessProvider instance based on the provided config
func (pf *ProviderFactory) CreateProvider(config *ServerlessConfig) (ServerlessProvider, error) {
	if config == nil {
		return nil, fmt.Errorf("serverless config cannot be nil")
	}

	switch config.Provider {
	case ProviderAWS:
		return pf.createAWSProvider(config)
	case ProviderAzure:
		return pf.createAzureProvider(config)
	case ProviderGCP:
		return pf.createGCPProvider(config)
	default:
		return nil, fmt.Errorf("unsupported provider type: %s", config.Provider)
	}
}

// createAWSProvider creates and initializes an AWS Lambda provider
func (pf *ProviderFactory) createAWSProvider(config *ServerlessConfig) (ServerlessProvider, error) {
	awsConfig := &AWSProviderConfig{
		Region:         config.Region,
		MaxConnections: config.MaxPoolConnections,
		Timeout:        config.DefaultTimeout,
	}

	// Extract AWS credentials from config
	if config.Credentials != nil {
		awsConfig.AccessKeyID = config.Credentials["AccessKeyID"]
		awsConfig.SecretAccessKey = config.Credentials["SecretAccessKey"]
		awsConfig.SessionToken = config.Credentials["SessionToken"]
		if endpoint, ok := config.Credentials["Endpoint"]; ok {
			awsConfig.Endpoint = endpoint
		}
	}

	// Validate required fields
	if awsConfig.Region == "" {
		awsConfig.Region = "us-east-1" // Default region
	}

	provider := NewAWSLambdaProvider(awsConfig)
	return provider, nil
}

// createAzureProvider creates and initializes an Azure Functions provider
func (pf *ProviderFactory) createAzureProvider(config *ServerlessConfig) (ServerlessProvider, error) {
	azureConfig := &AzureProviderConfig{
		MaxConnections: config.MaxPoolConnections,
		Timeout:        config.DefaultTimeout,
	}

	// Extract Azure credentials from config
	if config.Credentials != nil {
		azureConfig.ResourceGroup = config.Credentials["ResourceGroup"]
		azureConfig.FunctionApp = config.Credentials["FunctionApp"]
		azureConfig.SubscriptionID = config.Credentials["SubscriptionID"]
		azureConfig.ClientID = config.Credentials["ClientID"]
		azureConfig.ClientSecret = config.Credentials["ClientSecret"]
		azureConfig.TenantID = config.Credentials["TenantID"]
	}

	// Validate required fields
	if azureConfig.ResourceGroup == "" || azureConfig.FunctionApp == "" {
		return nil, fmt.Errorf("azure requires ResourceGroup and FunctionApp credentials")
	}
	if azureConfig.TenantID == "" || azureConfig.ClientID == "" || azureConfig.ClientSecret == "" {
		return nil, fmt.Errorf("azure requires TenantID, ClientID, and ClientSecret credentials")
	}

	provider, err := NewAzureFunctionsProvider(azureConfig)
	if err != nil {
		return nil, fmt.Errorf("failed to initialize azure provider: %w", err)
	}

	return provider, nil
}

// createGCPProvider creates and initializes a GCP Cloud Functions provider
func (pf *ProviderFactory) createGCPProvider(config *ServerlessConfig) (ServerlessProvider, error) {
	gcpConfig := &GCPProviderConfig{
		Region:         config.Region,
		MaxConnections: config.MaxPoolConnections,
		Timeout:        config.DefaultTimeout,
	}

	// Extract GCP credentials from config
	if config.Credentials != nil {
		gcpConfig.ProjectID = config.Credentials["ProjectID"]
		gcpConfig.ServiceAccountEmail = config.Credentials["ServiceAccountEmail"]
		gcpConfig.ServiceAccountKeyJSON = config.Credentials["ServiceAccountKeyJSON"]
	}

	// Validate required fields
	if gcpConfig.ProjectID == "" || gcpConfig.ServiceAccountEmail == "" || gcpConfig.ServiceAccountKeyJSON == "" {
		return nil, fmt.Errorf("gcp requires ProjectID, ServiceAccountEmail, and ServiceAccountKeyJSON credentials")
	}
	if gcpConfig.Region == "" {
		gcpConfig.Region = "us-central1" // Default region
	}

	provider, err := NewGCPCloudFunctionsProvider(gcpConfig)
	if err != nil {
		return nil, fmt.Errorf("failed to initialize gcp provider: %w", err)
	}

	return provider, nil
}

// NewServerlessExecutorForProvider is a convenience function to create a serverless executor
// with automatic provider initialization
func NewServerlessExecutorForProvider(config *ServerlessConfig) (*ServerlessFunctionExecutor, error) {
	// Set defaults if not provided
	if config.MaxPoolConnections == 0 {
		config.MaxPoolConnections = 100
	}
	if config.DefaultTimeout == 0 {
		config.DefaultTimeout = 30 * time.Second
	}

	// Create appropriate provider
	factory := &ProviderFactory{}
	provider, err := factory.CreateProvider(config)
	if err != nil {
		return nil, fmt.Errorf("failed to create provider: %w", err)
	}

	// Create and return executor
	executor := NewServerlessFunctionExecutor(config, provider)
	return executor, nil
}
