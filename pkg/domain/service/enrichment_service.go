// pkg/domain/service/enrichment_service.go
package service

import (
	"context"
	"time"

	"github.com/abhipray-cpu/morpheus/pkg/domain/port"
	"github.com/abhipray-cpu/morpheus/pkg/domain/valueobject"
)

// EnrichmentService manages data enrichment operations
type EnrichmentService struct {
	enrichmentPort port.EnrichmentPort
	metricsPort    port.MetricsPort
}

// NewEnrichmentService creates a new enrichment service
func NewEnrichmentService(enrichmentPort port.EnrichmentPort, metricsPort port.MetricsPort) *EnrichmentService {
	return &EnrichmentService{
		enrichmentPort: enrichmentPort,
		metricsPort:    metricsPort,
	}
}

// Enrich enhances data with external source
func (s *EnrichmentService) Enrich(ctx context.Context, key string, data map[string]any) (map[string]any, error) {
	start := time.Now()
	defer func() {
		s.metricsPort.RecordDuration("enrichment_operation", time.Since(start))
	}()

	if !s.enrichmentPort.IsAvailable(ctx) {
		s.metricsPort.IncrementCounter("enrichments_failed", 1)
		return nil, valueobject.NewEnrichmentError("enrichment_service", "enrichment service not available")
	}

	result, err := s.enrichmentPort.Enrich(ctx, key, data)
	if err != nil {
		s.metricsPort.IncrementCounter("enrichments_failed", 1)
		return nil, valueobject.NewEnrichmentError("enrichment_service", err.Error())
	}

	s.metricsPort.IncrementCounter("enrichments_successful", 1)
	return result, nil
}

// BatchEnrich enhances multiple records
func (s *EnrichmentService) BatchEnrich(ctx context.Context, keys []string, data []map[string]any) ([]map[string]any, error) {
	start := time.Now()
	defer func() {
		s.metricsPort.RecordDuration("batch_enrichment_operation", time.Since(start))
		s.metricsPort.RecordHistogram("batch_enrichment_size", float64(len(keys)))
	}()

	if len(keys) == 0 {
		s.metricsPort.IncrementCounter("batch_enrichments_failed", 1)
		return nil, valueobject.NewValidationError("keys cannot be empty")
	}

	result, err := s.enrichmentPort.BatchEnrich(ctx, keys, data)
	if err != nil {
		s.metricsPort.IncrementCounter("batch_enrichments_failed", 1)
		return nil, valueobject.NewEnrichmentError("enrichment_service", err.Error())
	}

	s.metricsPort.IncrementCounter("batch_enrichments_successful", 1)
	return result, nil
}
