package shared

import "github.com/abhipray-cpu/morpheus/pkg/domain/entity"

// PriorityRouter routes jobs to appropriate queues based on priority and complexity
type PriorityRouter struct {
	config QueueConfig
}

// newPriorityRouter creates a new priority router with given config
func newPriorityRouter(config QueueConfig) *PriorityRouter {
	return &PriorityRouter{
		config: config,
	}
}

// NewPriorityRouter creates a new public priority router with given config
func NewPriorityRouter(config QueueConfig) *PriorityRouter {
	return newPriorityRouter(config)
}

// route determines the actual priority for a job
// Uses complexity-based routing if enabled, otherwise returns job's explicit priority
func (pr *PriorityRouter) route(job *entity.Job) entity.Priority {
	// If complexity routing disabled, use job's priority
	if !pr.config.EnableComplexityRouting {
		return job.Priority()
	}

	// Estimate job complexity (simplified - would be more sophisticated in real implementation)
	// For now, use payload size as proxy for complexity
	complexity := pr.estimateComplexity(job)

	// Route based on complexity thresholds
	if complexity <= pr.config.SimpleJobThresholdMs {
		return entity.PriorityHigh
	} else if complexity <= pr.config.MediumJobThresholdMs {
		return entity.PriorityMedium
	}

	return entity.PriorityLow
}

// shouldUseFastPath determines if job should bypass queueing
func (pr *PriorityRouter) shouldUseFastPath(job *entity.Job) bool {
	if !pr.config.EnableFastPath {
		return false
	}

	complexity := pr.estimateComplexity(job)
	return complexity <= pr.config.FastPathThresholdMs
}

// estimateComplexity provides a rough estimate of job complexity in milliseconds
func (pr *PriorityRouter) estimateComplexity(job *entity.Job) int {
	// Basic complexity estimation based on payload characteristics
	// This is a simplified implementation - production would use ML models
	// or historical execution data for more accurate predictions

	if job == nil {
		return 5 // Default complexity
	}

	payload := job.Payload()
	if payload == nil {
		return 5 // Minimal complexity for nil payload
	}

	// Estimate based on payload type and size
	switch p := payload.(type) {
	case string:
		// String length as complexity proxy
		length := len(p)
		if length < 100 {
			return 10 // Simple string
		} else if length < 1000 {
			return 50 // Medium string
		} else {
			return 200 // Complex string
		}

	case []byte:
		// Byte slice size as complexity proxy
		size := len(p)
		if size < 1024 {
			return 15 // Small data
		} else if size < 10240 {
			return 75 // Medium data
		} else {
			return 300 // Large data
		}

	case map[string]any:
		// Map size and nesting as complexity proxy
		size := len(p)
		if size < 5 {
			return 25 // Simple object
		} else if size < 20 {
			return 100 // Complex object
		} else {
			return 400 // Very complex object
		}

	case []any:
		// Array size as complexity proxy
		size := len(p)
		if size < 10 {
			return 20 // Small array
		} else if size < 100 {
			return 150 // Large array
		} else {
			return 500 // Very large array
		}

	default:
		// Unknown type - use reflection or default
		// For now, assume moderate complexity
		return 50
	}
}

// Route determines the actual priority for a job (public wrapper)
func (pr *PriorityRouter) Route(job *entity.Job) entity.Priority {
	return pr.route(job)
}

// ShouldUseFastPath determines if job should bypass queueing (public wrapper)
func (pr *PriorityRouter) ShouldUseFastPath(job *entity.Job) bool {
	return pr.shouldUseFastPath(job)
}

// EstimateComplexity provides a rough estimate of job complexity (public wrapper)
func (pr *PriorityRouter) EstimateComplexity(job *entity.Job) int {
	return pr.estimateComplexity(job)
}
