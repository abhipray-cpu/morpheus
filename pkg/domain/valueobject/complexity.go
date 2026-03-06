package valueobject

import (
	"fmt"
	"time"
)

// ComplexityLevel represents the computational complexity tier
type ComplexityLevel int

const (
	ComplexityVeryLow  ComplexityLevel = iota // 0 - <5ms, <1KB, 1 transform
	ComplexityLow                             // 1 - <10ms, <10KB, 3 transforms
	ComplexityMedium                          // 2 - <100ms, <1MB, 5 transforms
	ComplexityHigh                            // 3 - <500ms, <10MB, 10 transforms
	ComplexityVeryHigh                        // 4 - >=500ms, >=10MB, 15+ transforms
)

// String returns the string representation
func (cl ComplexityLevel) String() string {
	switch cl {
	case ComplexityVeryLow:
		return "VERY_LOW"
	case ComplexityLow:
		return "LOW"
	case ComplexityMedium:
		return "MEDIUM"
	case ComplexityHigh:
		return "HIGH"
	case ComplexityVeryHigh:
		return "VERY_HIGH"
	default:
		return "UNKNOWN"
	}
}

// Complexity represents computational complexity metrics
type Complexity struct {
	EstimatedDuration time.Duration
	PayloadSize       int64
	TransformCount    int
}

// NewComplexity creates a new complexity measurement
func NewComplexity(duration time.Duration, payloadSize int64, transformCount int) *Complexity {
	return &Complexity{
		EstimatedDuration: duration,
		PayloadSize:       payloadSize,
		TransformCount:    transformCount,
	}
}

// Level calculates the complexity level based on all factors
func (c *Complexity) Level() ComplexityLevel {
	// Calculate score based on three factors
	durationScore := c.durationScore()
	sizeScore := c.sizeScore()
	countScore := c.countScore()

	// Take the highest score
	maxScore := durationScore
	if sizeScore > maxScore {
		maxScore = sizeScore
	}
	if countScore > maxScore {
		maxScore = countScore
	}

	return maxScore
}

// durationScore returns complexity level based on duration
func (c *Complexity) durationScore() ComplexityLevel {
	switch {
	case c.EstimatedDuration < 10*time.Millisecond:
		return ComplexityVeryLow
	case c.EstimatedDuration < 50*time.Millisecond:
		return ComplexityLow
	case c.EstimatedDuration < 500*time.Millisecond:
		return ComplexityMedium
	case c.EstimatedDuration < 2*time.Second:
		return ComplexityHigh
	default:
		return ComplexityVeryHigh
	}
}

// sizeScore returns complexity level based on payload size
func (c *Complexity) sizeScore() ComplexityLevel {
	switch {
	case c.PayloadSize < 10*1024: // <10KB
		return ComplexityVeryLow
	case c.PayloadSize < 100*1024: // <100KB
		return ComplexityLow
	case c.PayloadSize < 1*1024*1024: // <1MB
		return ComplexityMedium
	case c.PayloadSize < 10*1024*1024: // <10MB
		return ComplexityHigh
	default:
		return ComplexityVeryHigh
	}
}

// countScore returns complexity level based on transform count
func (c *Complexity) countScore() ComplexityLevel {
	switch {
	case c.TransformCount < 2:
		return ComplexityVeryLow
	case c.TransformCount <= 3:
		return ComplexityLow
	case c.TransformCount <= 5:
		return ComplexityMedium
	case c.TransformCount <= 10:
		return ComplexityHigh
	default:
		return ComplexityVeryHigh
	}
}

// String returns a human-readable complexity description
func (c *Complexity) String() string {
	return fmt.Sprintf("Complexity(%s): %v duration, %d bytes, %d transforms",
		c.Level(), c.EstimatedDuration, c.PayloadSize, c.TransformCount)
}

// IsCheap returns true if complexity is low
func (c *Complexity) IsCheap() bool {
	level := c.Level()
	return level == ComplexityVeryLow || level == ComplexityLow
}

// IsExpensive returns true if complexity is high
func (c *Complexity) IsExpensive() bool {
	level := c.Level()
	return level == ComplexityHigh || level == ComplexityVeryHigh
}
