package entity

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"strings"

	"github.com/abhipray-cpu/morpheus/pkg/domain/valueobject"
)

// ============================================================================
// MaskEmail Transformer
// ============================================================================

// MaskEmailTransformer masks email addresses
type MaskEmailTransformer struct{}

func NewMaskEmailTransformer() *MaskEmailTransformer {
	return &MaskEmailTransformer{}
}

// Name returns the transformer name
func (t *MaskEmailTransformer) Name() string {
	return "mask_email"
}

// Version returns the transformer version
func (t *MaskEmailTransformer) Version() string {
	return "1.0.0"
}

// Description returns transformer description
func (t *MaskEmailTransformer) Description() string {
	return "Masks email address local part"
}

// Category returns the transformer category
func (t *MaskEmailTransformer) Category() string {
	return "privacy"
}

// Validate checks if the input is valid for this transformer
func (t *MaskEmailTransformer) Validate(input any) error {
	if input == nil {
		return valueobject.NewValidationError("input cannot be nil")
	}

	_, ok := input.(string)
	if !ok {
		return valueobject.NewValidationError("input must be string")
	}

	return nil
}

// Transform applies the transformation
func (t *MaskEmailTransformer) Transform(ctx *TransformContext, input any) (any, error) {
	str, ok := input.(string)
	if !ok {
		return nil, valueobject.NewValidationError("input must be string")
	}

	// Split into local and domain parts
	parts := strings.Split(str, "@")
	if len(parts) != 2 {
		return str, nil // Return as-is if not valid email format
	}

	localPart := parts[0]
	domain := parts[1]

	// Mask local part: first char + asterisks + "@" + domain
	if len(localPart) <= 1 {
		return localPart + "***@" + domain, nil
	}
	if len(localPart) <= 4 {
		masked := string(localPart[0]) + strings.Repeat("*", len(localPart)-1)
		return masked + "@" + domain, nil
	}
	// For longer local parts, show first 2 chars + mask the rest
	masked := localPart[:2] + strings.Repeat("*", len(localPart)-2)
	return masked + "@" + domain, nil
}

// ============================================================================
// MaskPhone Transformer
// ============================================================================

// MaskPhoneTransformer masks phone numbers
type MaskPhoneTransformer struct{}

func NewMaskPhoneTransformer() *MaskPhoneTransformer {
	return &MaskPhoneTransformer{}
}

// Name returns the transformer name
func (t *MaskPhoneTransformer) Name() string {
	return "mask_phone"
}

// Version returns the transformer version
func (t *MaskPhoneTransformer) Version() string {
	return "1.0.0"
}

// Description returns transformer description
func (t *MaskPhoneTransformer) Description() string {
	return "Masks phone number digits"
}

// Category returns the transformer category
func (t *MaskPhoneTransformer) Category() string {
	return "privacy"
}

// Validate checks if the input is valid for this transformer
func (t *MaskPhoneTransformer) Validate(input any) error {
	if input == nil {
		return valueobject.NewValidationError("input cannot be nil")
	}

	_, ok := input.(string)
	if !ok {
		return valueobject.NewValidationError("input must be string")
	}

	return nil
}

// Transform applies the transformation
func (t *MaskPhoneTransformer) Transform(ctx *TransformContext, input any) (any, error) {
	str, ok := input.(string)
	if !ok {
		return nil, valueobject.NewValidationError("input must be string")
	}

	// Mask phone: preserve formatting, mask all but last 4 digits
	digitCount := 0
	for _, r := range str {
		if r >= '0' && r <= '9' {
			digitCount++
		}
	}
	if digitCount < 4 {
		return strings.Repeat("*", len(str)), nil
	}

	visibleTail := 4
	maskCount := digitCount - visibleTail
	maskedIdx := 0
	var result strings.Builder
	for _, r := range str {
		if r >= '0' && r <= '9' {
			if maskedIdx < maskCount {
				result.WriteRune('*')
			} else {
				result.WriteRune(r)
			}
			maskedIdx++
		} else {
			result.WriteRune(r)
		}
	}
	return result.String(), nil
}

// ============================================================================
// HashString Transformer
// ============================================================================

// HashStringTransformer hashes strings using SHA256
type HashStringTransformer struct{}

func NewHashStringTransformer() *HashStringTransformer {
	return &HashStringTransformer{}
}

// Name returns the transformer name
func (t *HashStringTransformer) Name() string {
	return "hash_string"
}

// Version returns the transformer version
func (t *HashStringTransformer) Version() string {
	return "1.0.0"
}

// Description returns transformer description
func (t *HashStringTransformer) Description() string {
	return "Hashes a string using SHA256"
}

// Category returns the transformer category
func (t *HashStringTransformer) Category() string {
	return "privacy"
}

// Validate checks if the input is valid for this transformer
func (t *HashStringTransformer) Validate(input any) error {
	if input == nil {
		return valueobject.NewValidationError("input cannot be nil")
	}

	_, ok := input.(string)
	if !ok {
		return valueobject.NewValidationError("input must be string")
	}

	return nil
}

// Transform applies the transformation
func (t *HashStringTransformer) Transform(ctx *TransformContext, input any) (any, error) {
	str, ok := input.(string)
	if !ok {
		return nil, valueobject.NewValidationError("input must be string")
	}

	// Compute SHA256 hash
	hash := sha256.Sum256([]byte(str))
	return hex.EncodeToString(hash[:]), nil
}

// ============================================================================
// TokenizeString Transformer
// ============================================================================

// TokenizeStringTransformer replaces input with a random token
type TokenizeStringTransformer struct{}

func NewTokenizeStringTransformer() *TokenizeStringTransformer {
	return &TokenizeStringTransformer{}
}

// Name returns the transformer name
func (t *TokenizeStringTransformer) Name() string {
	return "tokenize_string"
}

// Version returns the transformer version
func (t *TokenizeStringTransformer) Version() string {
	return "1.0.0"
}

// Description returns transformer description
func (t *TokenizeStringTransformer) Description() string {
	return "Replaces input with a random token"
}

// Category returns the transformer category
func (t *TokenizeStringTransformer) Category() string {
	return "privacy"
}

// Validate checks if the input is valid for this transformer
func (t *TokenizeStringTransformer) Validate(input any) error {
	if input == nil {
		return valueobject.NewValidationError("input cannot be nil")
	}

	_, ok := input.(string)
	if !ok {
		return valueobject.NewValidationError("input must be string")
	}

	return nil
}

// Transform applies the transformation
func (t *TokenizeStringTransformer) Transform(ctx *TransformContext, input any) (any, error) {
	_, ok := input.(string)
	if !ok {
		return nil, valueobject.NewValidationError("input must be string")
	}

	// Generate a 32-byte random token and encode as hex (64 chars)
	token := make([]byte, 32)
	if _, err := rand.Read(token); err != nil {
		return nil, valueobject.NewValidationError(fmt.Sprintf("failed to generate token: %v", err))
	}

	return hex.EncodeToString(token), nil
}
