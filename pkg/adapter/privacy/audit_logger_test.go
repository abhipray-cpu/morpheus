// pkg/adapter/privacy/audit_logger_test.go
package privacy

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/abhipray-cpu/morpheus/pkg/domain/port"
)

// TestAuditLogDetection tests logging PII detection events
func TestAuditLogDetection(t *testing.T) {
	logger := NewAuditLogger()

	detections := []port.PIIDetectionResult{
		{
			Type:       port.PIITypeEmail,
			Value:      "john@example.com",
			Confidence: 0.99,
			Field:      "email",
		},
	}

	err := logger.LogDetection(context.Background(), "user_123", detections)
	require.NoError(t, err)

	// Verify log contains detection info
	logs := logger.GetLogs()
	assert.NotEmpty(t, logs)
	assert.Equal(t, 1, len(logs))
	assert.Equal(t, "detection", logs[0]["action"])
	assert.Equal(t, "user_123", logs[0]["user_id"])
	assert.Equal(t, 1, logs[0]["pii_count"])
}

// TestAuditLogMasking tests logging masking events
func TestAuditLogMasking(t *testing.T) {
	logger := NewAuditLogger()

	err := logger.LogMasking(context.Background(), "user_456", "customer_data", 5)
	require.NoError(t, err)

	logs := logger.GetLogs()
	assert.NotEmpty(t, logs)
	assert.Equal(t, "masking", logs[0]["action"])
	assert.Equal(t, "user_456", logs[0]["user_id"])
	assert.Equal(t, "customer_data", logs[0]["resource"])
	assert.Equal(t, 5, logs[0]["pii_count"])
}

// TestAuditLogTokenization tests logging tokenization events
func TestAuditLogTokenization(t *testing.T) {
	logger := NewAuditLogger()

	err := logger.LogTokenization(context.Background(), "user_789", "payment_info", 3)
	require.NoError(t, err)

	logs := logger.GetLogs()
	assert.NotEmpty(t, logs)
	assert.Equal(t, "tokenization", logs[0]["action"])
	assert.Equal(t, "user_789", logs[0]["user_id"])
	assert.Equal(t, "payment_info", logs[0]["resource"])
	assert.Equal(t, 3, logs[0]["pii_count"])
}

// TestAuditLogDetokenization tests logging detokenization events
func TestAuditLogDetokenization(t *testing.T) {
	logger := NewAuditLogger()

	err := logger.LogDetokenization(context.Background(), "admin_user", "audit_query", 2)
	require.NoError(t, err)

	logs := logger.GetLogs()
	assert.NotEmpty(t, logs)
	assert.Equal(t, "detokenization", logs[0]["action"])
	assert.Equal(t, "admin_user", logs[0]["user_id"])
	assert.Equal(t, "audit_query", logs[0]["resource"])
	assert.Equal(t, 2, logs[0]["pii_count"])
}

// TestAuditLogError tests logging error events
func TestAuditLogError(t *testing.T) {
	logger := NewAuditLogger()

	err := logger.LogError(context.Background(), "user_999", "decryption_failed", "invalid token format")
	require.NoError(t, err)

	logs := logger.GetLogs()
	assert.NotEmpty(t, logs)
	assert.Equal(t, "error", logs[0]["action"])
	assert.Equal(t, "user_999", logs[0]["user_id"])
	assert.Equal(t, "decryption_failed", logs[0]["error_type"])
	assert.Equal(t, "invalid token format", logs[0]["error_message"])
}

// TestAuditLogContextCancellation tests context cancellation
func TestAuditLogContextCancellation(t *testing.T) {
	logger := NewAuditLogger()
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	err := logger.LogDetection(ctx, "user_123", []port.PIIDetectionResult{})
	assert.Error(t, err)
	assert.Equal(t, context.Canceled, err)
}

// TestAuditLogTimestamp tests that logs have proper timestamps
func TestAuditLogTimestamp(t *testing.T) {
	logger := NewAuditLogger()

	beforeTime := time.Now()
	logger.LogMasking(context.Background(), "user_123", "data", 1)
	afterTime := time.Now()

	logs := logger.GetLogs()
	assert.NotEmpty(t, logs)

	timestamp := logs[0]["timestamp"].(time.Time)
	assert.True(t, timestamp.After(beforeTime.Add(-1*time.Second)))
	assert.True(t, timestamp.Before(afterTime.Add(1*time.Second)))
}

// TestAuditLogMultipleEvents tests logging multiple events
func TestAuditLogMultipleEvents(t *testing.T) {
	logger := NewAuditLogger()

	logger.LogDetection(context.Background(), "user_1", []port.PIIDetectionResult{
		{Type: port.PIITypeEmail},
	})
	logger.LogMasking(context.Background(), "user_1", "data", 1)
	logger.LogTokenization(context.Background(), "user_1", "data", 1)

	logs := logger.GetLogs()
	assert.Equal(t, 3, len(logs))
	assert.Equal(t, "detection", logs[0]["action"])
	assert.Equal(t, "masking", logs[1]["action"])
	assert.Equal(t, "tokenization", logs[2]["action"])
}

// TestAuditLogClearLogs tests clearing logs
func TestAuditLogClearLogs(t *testing.T) {
	logger := NewAuditLogger()

	logger.LogDetection(context.Background(), "user_1", []port.PIIDetectionResult{})
	assert.NotEmpty(t, logger.GetLogs())

	logger.ClearLogs()
	assert.Empty(t, logger.GetLogs())
}

// TestAuditLogPIITypeCounting tests that PII type counting works
func TestAuditLogPIITypeCounting(t *testing.T) {
	logger := NewAuditLogger()

	detections := []port.PIIDetectionResult{
		{Type: port.PIITypeEmail},
		{Type: port.PIITypeEmail},
		{Type: port.PIITypePhone},
		{Type: port.PIITypeCreditCard},
	}

	logger.LogDetection(context.Background(), "user_1", detections)

	logs := logger.GetLogs()
	assert.NotEmpty(t, logs)
	assert.Equal(t, 4, logs[0]["pii_count"])
	assert.Equal(t, 2, logs[0]["pii_type_counts"].(map[port.PIIType]int)[port.PIITypeEmail])
	assert.Equal(t, 1, logs[0]["pii_type_counts"].(map[port.PIIType]int)[port.PIITypePhone])
	assert.Equal(t, 1, logs[0]["pii_type_counts"].(map[port.PIIType]int)[port.PIITypeCreditCard])
}

// TestAuditLogExport tests exporting logs
func TestAuditLogExport(t *testing.T) {
	logger := NewAuditLogger()

	logger.LogDetection(context.Background(), "user_1", []port.PIIDetectionResult{})
	logger.LogMasking(context.Background(), "user_1", "data", 1)

	exported := logger.ExportLogs()
	assert.NotEmpty(t, exported)
	assert.Contains(t, exported, "detection")
	assert.Contains(t, exported, "masking")
}

// TestAuditLogIsCompliant tests compliance checking
func TestAuditLogIsCompliant(t *testing.T) {
	logger := NewAuditLogger()

	// All operations logged should be compliant
	logger.LogDetection(context.Background(), "user_1", []port.PIIDetectionResult{})
	logger.LogMasking(context.Background(), "user_1", "data", 1)

	isCompliant := logger.IsCompliant()
	assert.True(t, isCompliant)

	// An error doesn't make it non-compliant, just logs the error
	logger.LogError(context.Background(), "user_1", "test_error", "test message")
	isCompliant = logger.IsCompliant()
	assert.True(t, isCompliant) // Still compliant
}

// TestAuditLogGetStatistics tests statistics retrieval
func TestAuditLogGetStatistics(t *testing.T) {
	logger := NewAuditLogger()

	logger.LogDetection(context.Background(), "user_1", []port.PIIDetectionResult{
		{Type: port.PIITypeEmail},
		{Type: port.PIITypePhone},
	})
	logger.LogMasking(context.Background(), "user_1", "data", 2)
	logger.LogTokenization(context.Background(), "user_1", "data", 2)

	stats := logger.GetStatistics()
	assert.NotNil(t, stats)
	assert.Equal(t, 3, stats["total_events"])
	assert.Equal(t, 1, stats["detection_count"])
	assert.Equal(t, 1, stats["masking_count"])
	assert.Equal(t, 1, stats["tokenization_count"])
}
