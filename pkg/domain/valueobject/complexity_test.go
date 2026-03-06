package valueobject

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestComplexity_NewComplexity_InitializesCorrectly(t *testing.T) {
	comp := NewComplexity(5*time.Millisecond, 1024*1024, 3)

	assert.Equal(t, 5*time.Millisecond, comp.EstimatedDuration)
	assert.Equal(t, int64(1024*1024), comp.PayloadSize)
	assert.Equal(t, 3, comp.TransformCount)
}

func TestComplexity_Level_ReturnsCorrectLevelForDuration(t *testing.T) {
	tests := []struct {
		name     string
		duration time.Duration
		expected ComplexityLevel
	}{
		{"Very fast", 1 * time.Millisecond, ComplexityVeryLow},
		{"Fast", 10 * time.Millisecond, ComplexityLow},
		{"Medium", 100 * time.Millisecond, ComplexityMedium},
		{"Complex", 1 * time.Second, ComplexityHigh},
		{"Very complex", 3 * time.Second, ComplexityVeryHigh},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			comp := NewComplexity(tt.duration, 1024, 1)
			assert.Equal(t, tt.expected, comp.Level())
		})
	}
}

func TestComplexity_Level_ReturnsCorrectLevelForPayloadSize(t *testing.T) {
	tests := []struct {
		name        string
		payloadSize int64
		expected    ComplexityLevel
	}{
		{"Small", int64(100), ComplexityVeryLow},
		{"Medium", int64(50 * 1024), ComplexityLow},
		{"Large", int64(500 * 1024), ComplexityMedium},
		{"Very large", int64(5 * 1024 * 1024), ComplexityHigh},
		{"Huge", int64(100 * 1024 * 1024), ComplexityVeryHigh},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			comp := NewComplexity(5*time.Millisecond, tt.payloadSize, 1)
			assert.Equal(t, tt.expected, comp.Level())
		})
	}
}

func TestComplexity_Level_ReturnsCorrectLevelForTransformCount(t *testing.T) {
	tests := []struct {
		name           string
		transformCount int
		expected       ComplexityLevel
	}{
		{"Single", 1, ComplexityVeryLow},
		{"Few", 2, ComplexityLow},
		{"Several", 5, ComplexityMedium},
		{"Many", 8, ComplexityHigh},
		{"Very many", 15, ComplexityVeryHigh},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			comp := NewComplexity(5*time.Millisecond, 1024, tt.transformCount)
			assert.Equal(t, tt.expected, comp.Level())
		})
	}
}

func TestComplexity_String_ReturnsComplexityLevel(t *testing.T) {
	comp := NewComplexity(50*time.Millisecond, 500*1024, 3)
	assert.Contains(t, comp.String(), "MEDIUM")
}

func TestComplexity_IsCheap_ReturnsTrueForLowComplexity(t *testing.T) {
	comp := NewComplexity(2*time.Millisecond, 512, 1)
	assert.True(t, comp.IsCheap())
}

func TestComplexity_IsCheap_ReturnsFalseForHighComplexity(t *testing.T) {
	comp := NewComplexity(500*time.Millisecond, 100*1024*1024, 20)
	assert.False(t, comp.IsCheap())
}

func TestComplexity_IsExpensive_ReturnsTrueForHighComplexity(t *testing.T) {
	comp := NewComplexity(1*time.Second, 50*1024*1024, 15)
	assert.True(t, comp.IsExpensive())
}

func TestComplexity_IsExpensive_ReturnsFalseForLowComplexity(t *testing.T) {
	comp := NewComplexity(3*time.Millisecond, 256, 1)
	assert.False(t, comp.IsExpensive())
}
