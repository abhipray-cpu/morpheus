// pkg/domain/port/audit_port.go
package port

import (
	"context"
)

// AuditPort defines the interface for audit logging operations
// This port is implemented by audit loggers to track privacy-related operations
// for compliance with regulations like GDPR, HIPAA, and SOC 2.
type AuditPort interface {
	// LogDetection logs PII detection events
	// Records what PII was detected, where, and when
	LogDetection(ctx context.Context, userID string, detections []PIIDetectionResult) error

	// LogMasking logs PII masking events
	// Records when PII was masked and in what context
	LogMasking(ctx context.Context, userID string, resource string, count int) error

	// LogTokenization logs tokenization events
	// Records when PII was tokenized (encrypted)
	LogTokenization(ctx context.Context, userID string, resource string, count int) error

	// LogDetokenization logs detokenization events
	// Records when tokens were decrypted back to original PII
	LogDetokenization(ctx context.Context, userID string, resource string, count int) error

	// LogAccess logs data access events
	// Records who accessed what data and when (for audit trail)
	LogAccess(ctx context.Context, userID string, action string, resource string) error

	// LogError logs privacy-related errors
	// Records when privacy operations failed and why
	LogError(ctx context.Context, userID string, errorType string, message string) error

	// GetLogs returns all logged events
	// Used for retrieving audit trail for compliance reports
	GetLogs() []map[string]any

	// ExportLogs exports logs for compliance
	// Returns logs in a format suitable for external auditors
	ExportLogs() string

	// IsCompliant checks if operations are compliant
	// Validates that all required privacy operations were logged
	IsCompliant() bool
}
