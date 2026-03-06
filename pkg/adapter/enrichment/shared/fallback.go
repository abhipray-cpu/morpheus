package shared

import (
	"context"
)

// FallbackStrategy defines how to handle failures in enrichment
type FallbackStrategy interface {
	// GetFallback returns fallback data when enrichment fails
	GetFallback(ctx context.Context, key string, originalData map[string]any) map[string]any
}

// PartialDataFallback returns the original data unchanged when enrichment fails
type PartialDataFallback struct{}

// GetFallback returns original data as fallback
func (p *PartialDataFallback) GetFallback(ctx context.Context, key string, originalData map[string]any) map[string]any {
	return originalData
}

// StaleDataFallback returns stale cached data when enrichment fails
type StaleDataFallback struct {
	cache map[string]map[string]any
}

// NewStaleDataFallback creates a new stale data fallback strategy
func NewStaleDataFallback() *StaleDataFallback {
	return &StaleDataFallback{
		cache: make(map[string]map[string]any),
	}
}

// SetStaleData stores stale data for a key
func (s *StaleDataFallback) SetStaleData(key string, data map[string]any) {
	s.cache[key] = data
}

// GetFallback returns stale data if available, otherwise original data
func (s *StaleDataFallback) GetFallback(ctx context.Context, key string, originalData map[string]any) map[string]any {
	if stale, ok := s.cache[key]; ok {
		// Merge stale data with original
		result := make(map[string]any)
		for k, v := range originalData {
			result[k] = v
		}
		for k, v := range stale {
			result[k] = v
		}
		return result
	}
	return originalData
}

// EnrichedWithDegradationFlag returns original data with degradation flag
// Signals to caller that enrichment failed and fallback was used
type DegradationFallback struct{}

// GetFallback returns original data with degradation flag
func (d *DegradationFallback) GetFallback(ctx context.Context, key string, originalData map[string]any) map[string]any {
	result := make(map[string]any)
	for k, v := range originalData {
		result[k] = v
	}
	// Mark that enrichment failed and fallback was used
	result["_enrichment_degraded"] = true
	return result
}

// EnrichedFallbackPolicy wraps enrichment with fallback strategy
type EnrichedFallbackPolicy struct {
	fallback FallbackStrategy
}

// NewEnrichedFallbackPolicy creates a new fallback policy
func NewEnrichedFallbackPolicy(fallback FallbackStrategy) *EnrichedFallbackPolicy {
	if fallback == nil {
		fallback = &PartialDataFallback{}
	}
	return &EnrichedFallbackPolicy{
		fallback: fallback,
	}
}

// HandleFailure handles enrichment failure using fallback strategy
func (p *EnrichedFallbackPolicy) HandleFailure(ctx context.Context, key string, originalData map[string]any, err error) map[string]any {
	return p.fallback.GetFallback(ctx, key, originalData)
}
