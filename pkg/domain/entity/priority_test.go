package entity

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestPriority_String_ReturnsCorrectName(t *testing.T) {
	tests := []struct {
		name     string
		priority Priority
		expected string
	}{
		{"High priority", PriorityHigh, "HIGH"},
		{"Medium priority", PriorityMedium, "MEDIUM"},
		{"Low priority", PriorityLow, "LOW"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := tt.priority.String()
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestPriority_IsValid_ReturnsTrueForValidPriorities(t *testing.T) {
	assert.True(t, PriorityHigh.IsValid())
	assert.True(t, PriorityMedium.IsValid())
	assert.True(t, PriorityLow.IsValid())
}

func TestPriority_IsValid_ReturnsFalseForInvalidPriority(t *testing.T) {
	invalidPriority := Priority(999)
	assert.False(t, invalidPriority.IsValid())
}

func TestPriority_IsValid_ReturnsFalseForNegative(t *testing.T) {
	invalidPriority := Priority(-1)
	assert.False(t, invalidPriority.IsValid())
}
