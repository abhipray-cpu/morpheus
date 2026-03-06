// pkg/domain/port/privacy_port.go
package port

import "context"

// PIIType represents different types of Personally Identifiable Information
type PIIType string

const (
	PIITypeEmail      PIIType = "email"
	PIITypePhone      PIIType = "phone"
	PIITypeCreditCard PIIType = "credit_card"
	PIITypeSSN        PIIType = "ssn"
	PIITypePassport   PIIType = "passport"
	PIITypeIPAddress  PIIType = "ip_address"
)

// PIIDetectionResult represents a detected PII instance
type PIIDetectionResult struct {
	Type       PIIType `json:"type"`
	Value      string  `json:"value"`
	StartIdx   int     `json:"start_idx"`
	EndIdx     int     `json:"end_idx"`
	Confidence float64 `json:"confidence"` // 0.0 to 1.0
	Field      string  `json:"field"`      // Field name where PII was found
}

// PrivacyPort defines the interface for PII detection and masking operations
type PrivacyPort interface {
	// DetectPII detects all PII types in the given data
	// Returns a list of detected PII instances with their locations
	DetectPII(ctx context.Context, data any) ([]PIIDetectionResult, error)

	// MaskPII returns a masked version of the input data
	// PII values are replaced with masked versions (e.g., u***@domain.com)
	MaskPII(ctx context.Context, data any) (any, error)

	// TokenizePII replaces PII with encrypted tokens
	// The tokens can be later detokenized to recover original values
	TokenizePII(ctx context.Context, data any) (any, error)

	// DetokenizePII recovers original PII from tokens
	DetokenizePII(ctx context.Context, data any, tokens map[string]string) (any, error)
}
