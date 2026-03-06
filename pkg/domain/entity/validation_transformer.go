package entity

import (
	"net"
	"net/url"
	"regexp"
	"strings"

	"github.com/abhipray-cpu/morpheus/pkg/domain/valueobject"
)

// ============================================================================
// ValidateEmail Transformer
// ============================================================================

// ValidateEmailTransformer validates email addresses
type ValidateEmailTransformer struct{}

// NewValidateEmailTransformer creates a new email validation transformer
func NewValidateEmailTransformer() *ValidateEmailTransformer {
	return &ValidateEmailTransformer{}
}

// Name returns the transformer name
func (t *ValidateEmailTransformer) Name() string {
	return "validate_email"
}

// Version returns the transformer version
func (t *ValidateEmailTransformer) Version() string {
	return "1.0.0"
}

// Description returns transformer description
func (t *ValidateEmailTransformer) Description() string {
	return "Validates if input is a valid email address"
}

// Category returns the transformer category
func (t *ValidateEmailTransformer) Category() string {
	return "validation"
}

// Transform validates the email
func (t *ValidateEmailTransformer) Transform(ctx *TransformContext, input any) (any, error) {
	if err := t.Validate(input); err != nil {
		return nil, err
	}

	email := input.(string)
	return isValidEmail(email), nil
}

// Validate checks if input is valid
func (t *ValidateEmailTransformer) Validate(input any) error {
	if input == nil {
		return valueobject.NewValidationError("input cannot be nil")
	}

	_, ok := input.(string)
	if !ok {
		return valueobject.NewValidationError("input must be string")
	}

	return nil
}

// Pre-compiled patterns for email validation to avoid repeated compilation.
var (
	validLocalPattern  = regexp.MustCompile(`^[a-zA-Z0-9._+-]+$`)
	validDomainPattern = regexp.MustCompile(`^[a-zA-Z0-9.-]+$`)
)

// isValidEmail checks if email is valid
func isValidEmail(email string) bool {
	// Basic email validation: local@domain.tld
	parts := strings.Split(email, "@")
	if len(parts) != 2 {
		return false
	}

	localPart := parts[0]
	domain := parts[1]

	// Check local part
	if len(localPart) == 0 {
		return false
	}

	// Check domain
	if len(domain) == 0 {
		return false
	}

	// Check for at least one dot in domain (TLD requirement)
	if !strings.Contains(domain, ".") {
		return false
	}

	if !validLocalPattern.MatchString(localPart) {
		return false
	}

	return validDomainPattern.MatchString(domain)
}

// ============================================================================
// ValidateURL Transformer
// ============================================================================

// ValidateURLTransformer validates URLs
type ValidateURLTransformer struct{}

// NewValidateURLTransformer creates a new URL validation transformer
func NewValidateURLTransformer() *ValidateURLTransformer {
	return &ValidateURLTransformer{}
}

// Name returns the transformer name
func (t *ValidateURLTransformer) Name() string {
	return "validate_url"
}

// Version returns the transformer version
func (t *ValidateURLTransformer) Version() string {
	return "1.0.0"
}

// Description returns transformer description
func (t *ValidateURLTransformer) Description() string {
	return "Validates if input is a valid URL"
}

// Category returns the transformer category
func (t *ValidateURLTransformer) Category() string {
	return "validation"
}

// Transform validates the URL
func (t *ValidateURLTransformer) Transform(ctx *TransformContext, input any) (any, error) {
	if err := t.Validate(input); err != nil {
		return nil, err
	}

	urlStr := input.(string)
	return isValidURL(urlStr), nil
}

// Validate checks if input is valid
func (t *ValidateURLTransformer) Validate(input any) error {
	if input == nil {
		return valueobject.NewValidationError("input cannot be nil")
	}

	_, ok := input.(string)
	if !ok {
		return valueobject.NewValidationError("input must be string")
	}

	return nil
}

// isValidURL checks if URL is valid
func isValidURL(urlStr string) bool {
	parsedURL, err := url.Parse(urlStr)
	if err != nil {
		return false
	}

	// Scheme must be http or https
	if parsedURL.Scheme != "http" && parsedURL.Scheme != "https" {
		return false
	}

	// Host must be present
	if parsedURL.Host == "" {
		return false
	}

	return true
}

// ============================================================================
// ValidatePhone Transformer
// ============================================================================

// ValidatePhoneTransformer validates phone numbers
type ValidatePhoneTransformer struct{}

// NewValidatePhoneTransformer creates a new phone validation transformer
func NewValidatePhoneTransformer() *ValidatePhoneTransformer {
	return &ValidatePhoneTransformer{}
}

// Name returns the transformer name
func (t *ValidatePhoneTransformer) Name() string {
	return "validate_phone"
}

// Version returns the transformer version
func (t *ValidatePhoneTransformer) Version() string {
	return "1.0.0"
}

// Description returns transformer description
func (t *ValidatePhoneTransformer) Description() string {
	return "Validates if input is a valid phone number"
}

// Category returns the transformer category
func (t *ValidatePhoneTransformer) Category() string {
	return "validation"
}

// Transform validates the phone number
func (t *ValidatePhoneTransformer) Transform(ctx *TransformContext, input any) (any, error) {
	if err := t.Validate(input); err != nil {
		return nil, err
	}

	phone := input.(string)
	return isValidPhone(phone), nil
}

// Validate checks if input is valid
func (t *ValidatePhoneTransformer) Validate(input any) error {
	if input == nil {
		return valueobject.NewValidationError("input cannot be nil")
	}

	_, ok := input.(string)
	if !ok {
		return valueobject.NewValidationError("input must be string")
	}

	return nil
}

// isValidPhone checks if phone number is valid
func isValidPhone(phone string) bool {
	// Remove common formatting characters
	digits := strings.Map(func(r rune) rune {
		if r >= '0' && r <= '9' || r == '+' {
			return r
		}
		return -1
	}, phone)

	// Count digits (excluding + if present)
	digitCount := len(digits)
	if len(digits) > 0 && digits[0:1] == "+" {
		digitCount--
	}

	// Valid phone should have 7-20 digits
	if digitCount < 7 || digitCount > 20 {
		return false
	}

	return true
}

// ============================================================================
// ValidateIP Transformer
// ============================================================================

// ValidateIPTransformer validates IP addresses
type ValidateIPTransformer struct{}

// NewValidateIPTransformer creates a new IP validation transformer
func NewValidateIPTransformer() *ValidateIPTransformer {
	return &ValidateIPTransformer{}
}

// Name returns the transformer name
func (t *ValidateIPTransformer) Name() string {
	return "validate_ip"
}

// Version returns the transformer version
func (t *ValidateIPTransformer) Version() string {
	return "1.0.0"
}

// Description returns transformer description
func (t *ValidateIPTransformer) Description() string {
	return "Validates if input is a valid IP address (IPv4 or IPv6)"
}

// Category returns the transformer category
func (t *ValidateIPTransformer) Category() string {
	return "validation"
}

// Transform validates the IP address
func (t *ValidateIPTransformer) Transform(ctx *TransformContext, input any) (any, error) {
	if err := t.Validate(input); err != nil {
		return nil, err
	}

	ipStr := input.(string)
	return isValidIP(ipStr), nil
}

// Validate checks if input is valid
func (t *ValidateIPTransformer) Validate(input any) error {
	if input == nil {
		return valueobject.NewValidationError("input cannot be nil")
	}

	_, ok := input.(string)
	if !ok {
		return valueobject.NewValidationError("input must be string")
	}

	return nil
}

// isValidIP checks if IP address is valid
func isValidIP(ipStr string) bool {
	ip := net.ParseIP(ipStr)
	return ip != nil
}
