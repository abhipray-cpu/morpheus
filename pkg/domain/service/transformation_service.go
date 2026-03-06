// pkg/domain/service/transformation_service.go
package service

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"time"

	"github.com/abhipray-cpu/morpheus/pkg/domain/entity"
	"github.com/abhipray-cpu/morpheus/pkg/domain/port"
)

// TransformationService orchestrates transformations with caching and metrics
type TransformationService struct {
	cachePort   port.CachePort
	metricsPort port.MetricsPort
	cacheTTL    time.Duration
}

// NewTransformationService creates a new service
func NewTransformationService(cachePort port.CachePort, metricsPort port.MetricsPort) *TransformationService {
	return &TransformationService{
		cachePort:   cachePort,
		metricsPort: metricsPort,
		cacheTTL:    5 * time.Minute,
	}
}

// SetCacheTTL sets the cache TTL for transformation results.
func (s *TransformationService) SetCacheTTL(ttl time.Duration) {
	s.cacheTTL = ttl
}

// Execute performs a transformation with caching
func (s *TransformationService) Execute(ctx context.Context, transformer entity.Transformer, input any) *entity.TransformResult {
	startTime := time.Now()
	defer func() {
		s.metricsPort.IncrementCounter("transformations_total", 1)
	}()

	// Validate input
	if err := transformer.Validate(input); err != nil {
		return entity.NewErrorResult(err)
	}

	// Generate cache key
	cacheKey := s.generateCacheKey(transformer, input)

	// Check cache
	if cached, err := s.cachePort.Get(ctx, cacheKey); err == nil && cached != nil {
		s.metricsPort.IncrementCounter("cache_hits", 1)
		duration := time.Since(startTime)
		s.metricsPort.RecordDuration("transformation_execution", duration)

		return entity.NewSuccessResult(cached, &entity.TransformMetrics{
			DurationMs:     float64(duration.Milliseconds()),
			TransformCount: 1,
			CacheHit:       true,
		})
	}

	s.metricsPort.IncrementCounter("cache_misses", 1)

	// Execute transformation
	transformCtx := entity.NewTransformContext()
	output, err := transformer.Transform(transformCtx, input)
	if err != nil {
		duration := time.Since(startTime)
		s.metricsPort.RecordDuration("transformation", duration)
		return entity.NewErrorResult(err)
	}

	// Cache result
	_ = s.cachePort.Set(ctx, cacheKey, output, s.cacheTTL)

	duration := time.Since(startTime)
	s.metricsPort.RecordDuration("transformation", duration)

	return entity.NewSuccessResult(output, &entity.TransformMetrics{
		DurationMs:     float64(duration.Milliseconds()),
		TransformCount: 1,
		CacheHit:       false,
	})
}

// ExecuteChain applies multiple transformers in sequence
func (s *TransformationService) ExecuteChain(ctx context.Context, transformers []entity.Transformer, input any) *entity.TransformResult {
	startTime := time.Now()
	defer func() {
		duration := time.Since(startTime)
		s.metricsPort.RecordDuration("transformation_chain_execution", duration)
		s.metricsPort.RecordHistogram("chain_transformer_count", float64(len(transformers)))
	}()

	current := input

	for _, transformer := range transformers {
		result := s.Execute(ctx, transformer, current)
		if !result.IsSuccess() {
			return result
		}
		current = result.Data
	}

	duration := time.Since(startTime)
	s.metricsPort.RecordDuration("chain_transformation", duration)

	return entity.NewSuccessResult(current, &entity.TransformMetrics{
		DurationMs:     float64(duration.Milliseconds()),
		TransformCount: len(transformers),
	})
}

func (s *TransformationService) generateCacheKey(transformer entity.Transformer, input any) string {
	data, _ := json.Marshal(map[string]any{
		"transformer": transformer.Name(),
		"input":       input,
	})
	hash := sha256.Sum256(data)
	return fmt.Sprintf("transform:%s:%x", transformer.Name(), hash[:8])
}
