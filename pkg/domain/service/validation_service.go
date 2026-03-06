// pkg/domain/service/validation_service.go
package service

import (
	"time"

	"github.com/abhipray-cpu/morpheus/pkg/domain/port"
	"github.com/abhipray-cpu/morpheus/pkg/domain/valueobject"
)

// ValidationService validates inputs and rules
type ValidationService struct {
	metricsPort port.MetricsPort
}

// NewValidationService creates a new validation service
func NewValidationService() *ValidationService {
	return &ValidationService{
		metricsPort: &noopMetrics{},
	}
}

// NewValidationServiceWithMetrics creates a new validation service with metrics
func NewValidationServiceWithMetrics(metricsPort port.MetricsPort) *ValidationService {
	return &ValidationService{
		metricsPort: metricsPort,
	}
}

// noopMetrics is a no-op implementation for backward compatibility
type noopMetrics struct{}

func (n *noopMetrics) RecordDuration(operation string, duration time.Duration) {}
func (n *noopMetrics) IncrementCounter(metric string, value int64)             {}
func (n *noopMetrics) SetGauge(metric string, value float64)                   {}
func (n *noopMetrics) RecordHistogram(metric string, value float64)            {}

// Validate checks if input is valid
func (s *ValidationService) Validate(input any) error {
	start := time.Now()
	defer func() {
		s.metricsPort.RecordDuration("validation_operation", time.Since(start))
		s.metricsPort.IncrementCounter("validations_total", 1)
	}()

	if input == nil {
		s.metricsPort.IncrementCounter("validations_failed", 1)
		return valueobject.NewValidationError("input cannot be nil")
	}

	s.metricsPort.IncrementCounter("validations_passed", 1)
	return nil
}

// ValidateTransformer checks if transformer is valid
func (s *ValidationService) ValidateTransformer(transformer any) error {
	start := time.Now()
	defer func() {
		s.metricsPort.RecordDuration("transformer_validation", time.Since(start))
	}()

	if transformer == nil {
		s.metricsPort.IncrementCounter("transformer_validations_failed", 1)
		return valueobject.NewValidationError("transformer cannot be nil")
	}

	s.metricsPort.IncrementCounter("transformer_validations_passed", 1)
	return nil
}

// ValidateChain checks if transformer chain is valid
func (s *ValidationService) ValidateChain(transformers []any) error {
	start := time.Now()
	defer func() {
		s.metricsPort.RecordDuration("chain_validation", time.Since(start))
		s.metricsPort.RecordHistogram("chain_validator_count", float64(len(transformers)))
	}()

	if len(transformers) == 0 {
		s.metricsPort.IncrementCounter("chain_validations_failed", 1)
		return valueobject.NewValidationError("transformer chain cannot be empty")
	}
	for _, t := range transformers {
		if t == nil {
			s.metricsPort.IncrementCounter("chain_validations_failed", 1)
			return valueobject.NewValidationError("transformer at index %d cannot be nil")
		}
	}

	s.metricsPort.IncrementCounter("chain_validations_passed", 1)
	return nil
}
