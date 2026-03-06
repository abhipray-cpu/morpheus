// pkg/domain/port/enrichment_port.go
package port

import "context"

// EnrichmentPort defines data enrichment interface
type EnrichmentPort interface {
	// Enrich enhances single data with external source
	Enrich(ctx context.Context, key string, data map[string]any) (map[string]any, error)

	// BatchEnrich enhances multiple records
	BatchEnrich(ctx context.Context, keys []string, data []map[string]any) ([]map[string]any, error)

	// IsAvailable checks if enrichment service is available
	IsAvailable(ctx context.Context) bool
}
