package valueobject

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestStatus_String_ReturnsCorrectName(t *testing.T) {
	tests := []struct {
		name     string
		status   Status
		expected string
	}{
		{"Pending status", StatusPending, "PENDING"},
		{"Processing status", StatusProcessing, "PROCESSING"},
		{"Success status", StatusSuccess, "SUCCESS"},
		{"Failed status", StatusFailed, "FAILED"},
		{"Cancelled status", StatusCancelled, "CANCELLED"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := tt.status.String()
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestStatus_IsValid_ReturnsTrueForValidStatuses(t *testing.T) {
	assert.True(t, StatusPending.IsValid())
	assert.True(t, StatusProcessing.IsValid())
	assert.True(t, StatusSuccess.IsValid())
	assert.True(t, StatusFailed.IsValid())
	assert.True(t, StatusCancelled.IsValid())
}

func TestStatus_IsValid_ReturnsFalseForInvalidStatus(t *testing.T) {
	invalidStatus := Status(999)
	assert.False(t, invalidStatus.IsValid())
}

func TestStatus_IsFinal_ReturnsTrueForFinalStatuses(t *testing.T) {
	assert.True(t, StatusSuccess.IsFinal())
	assert.True(t, StatusFailed.IsFinal())
	assert.True(t, StatusCancelled.IsFinal())
}

func TestStatus_IsFinal_ReturnsFalseForNonFinalStatuses(t *testing.T) {
	assert.False(t, StatusPending.IsFinal())
	assert.False(t, StatusProcessing.IsFinal())
}

func TestStatus_IsTerminal_ReturnsTrueForTerminalStatuses(t *testing.T) {
	assert.True(t, StatusSuccess.IsTerminal())
	assert.True(t, StatusFailed.IsTerminal())
	assert.True(t, StatusCancelled.IsTerminal())
}

func TestStatus_CanTransitionTo_AllowsValidTransitions(t *testing.T) {
	assert.True(t, StatusPending.CanTransitionTo(StatusProcessing))
	assert.True(t, StatusProcessing.CanTransitionTo(StatusSuccess))
	assert.True(t, StatusProcessing.CanTransitionTo(StatusFailed))
	assert.True(t, StatusPending.CanTransitionTo(StatusCancelled))
}

func TestStatus_CanTransitionTo_PreventsInvalidTransitions(t *testing.T) {
	assert.False(t, StatusSuccess.CanTransitionTo(StatusPending))
	assert.False(t, StatusFailed.CanTransitionTo(StatusProcessing))
	assert.False(t, StatusSuccess.CanTransitionTo(StatusSuccess))
}
