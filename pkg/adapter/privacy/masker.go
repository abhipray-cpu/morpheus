// pkg/adapter/privacy/masker.go
package privacy

import (
	"context"
	"reflect"
	"sort"
	"strings"

	"github.com/abhipray-cpu/morpheus/pkg/domain/port"
)

// PIIMasker implements masking functionality for PII data
type PIIMasker struct {
	detector *PIIDetector
}

// NewPIIMasker creates a new PII masker
func NewPIIMasker(detector *PIIDetector) *PIIMasker {
	return &PIIMasker{
		detector: detector,
	}
}

// MaskPII implements the PrivacyPort.MaskPII method
func (m *PIIMasker) MaskPII(ctx context.Context, data any) (any, error) {
	if ctx.Err() != nil {
		return nil, ctx.Err()
	}

	return m.maskValue(ctx, data, "")
}

// maskValue recursively masks PII in the given value
func (m *PIIMasker) maskValue(ctx context.Context, value any, fieldName string) (any, error) {
	if ctx.Err() != nil {
		return nil, ctx.Err()
	}

	v := reflect.ValueOf(value)
	switch v.Kind() {
	case reflect.String:
		return m.maskString(ctx, v.String(), fieldName)
	case reflect.Map:
		return m.maskMap(ctx, v.Interface().(map[string]any))
	case reflect.Slice, reflect.Array:
		return m.maskSlice(ctx, v.Interface().([]any))
	default:
		return value, nil
	}
}

// maskString masks PII in a string value.
// fieldName is used for field-name-based PII inference: if the field is named
// "email", "ssn", etc., the entire value is masked as that PII type even when
// the regex detector doesn't fire (e.g. partial or unconventional values).
func (m *PIIMasker) maskString(ctx context.Context, s string, fieldName string) (string, error) {
	if ctx.Err() != nil {
		return "", ctx.Err()
	}

	// Detect PII in the string
	detections, err := m.detector.DetectPII(ctx, s)
	if err != nil {
		return "", err
	}

	// If no regex detection but the field name strongly suggests a PII type,
	// treat the entire value as that PII type.
	if len(detections) == 0 && fieldName != "" {
		if piiType, ok := inferPIITypeFromFieldName(fieldName); ok {
			return m.maskPIIValue(s, piiType), nil
		}
		return s, nil
	}

	if len(detections) == 0 {
		return s, nil
	}

	// Sort detections by start position (ascending) to enable reverse-order masking
	sortedDetections := make([]port.PIIDetectionResult, len(detections))
	copy(sortedDetections, detections)
	sort.Slice(sortedDetections, func(i, j int) bool {
		return sortedDetections[i].StartIdx < sortedDetections[j].StartIdx
	})

	// Apply masking in reverse order
	result := s
	for i := len(sortedDetections) - 1; i >= 0; i-- {
		detection := sortedDetections[i]
		maskedValue := m.maskPIIValue(detection.Value, detection.Type)
		result = result[:detection.StartIdx] + maskedValue + result[detection.EndIdx:]
	}

	return result, nil
}

// maskMap masks PII in a map
func (m *PIIMasker) maskMap(ctx context.Context, data map[string]any) (map[string]any, error) {
	if ctx.Err() != nil {
		return nil, ctx.Err()
	}

	result := make(map[string]any)
	for key, value := range data {
		maskedValue, err := m.maskValue(ctx, value, key)
		if err != nil {
			return nil, err
		}
		result[key] = maskedValue
	}
	return result, nil
}

// maskSlice masks PII in a slice
func (m *PIIMasker) maskSlice(ctx context.Context, data []any) ([]any, error) {
	if ctx.Err() != nil {
		return nil, ctx.Err()
	}

	result := make([]any, len(data))
	for i, value := range data {
		maskedValue, err := m.maskValue(ctx, value, "")
		if err != nil {
			return nil, err
		}
		result[i] = maskedValue
	}
	return result, nil
}

// maskPIIValue masks a PII value based on its type
func (m *PIIMasker) maskPIIValue(value string, piiType port.PIIType) string {
	switch piiType {
	case port.PIITypeEmail:
		return maskEmail(value)
	case port.PIITypePhone:
		return maskPhone(value)
	case port.PIITypeCreditCard:
		return maskCreditCard(value)
	case port.PIITypeSSN:
		return maskSSN(value)
	case port.PIITypePassport:
		return maskPassport(value)
	case port.PIITypeIPAddress:
		return maskIPAddress(value)
	default:
		return value
	}
}

// maskEmail masks an email address
func maskEmail(email string) string {
	parts := strings.Split(email, "@")
	if len(parts) != 2 {
		return email
	}

	local := parts[0]
	domain := parts[1]

	if len(local) <= 1 {
		return "*" + "@" + domain
	}

	if len(local) <= 3 {
		return local[:1] + strings.Repeat("*", len(local)-1) + "@" + domain
	}

	return local[:1] + strings.Repeat("*", 3) + "@" + domain
}

// maskPhone masks a phone number by preserving format and masking middle digits.
func maskPhone(phone string) string {
	// Extract digits
	digits := strings.Map(func(r rune) rune {
		if r >= '0' && r <= '9' {
			return r
		}
		return -1
	}, phone)

	if len(digits) < 4 {
		return strings.Repeat("*", len(digits))
	}

	// Preserve original formatting, mask middle digits.
	// Strategy: keep the last 4 digits visible, mask the rest.
	digitCount := len(digits)
	visibleTail := 4
	maskCount := digitCount - visibleTail
	maskedIdx := 0

	var result strings.Builder
	for _, r := range phone {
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

	return result.String()
}

// maskCreditCard masks a credit card number
func maskCreditCard(card string) string {
	// Remove spaces and non-digit characters
	digits := strings.Map(func(r rune) rune {
		if r >= '0' && r <= '9' {
			return r
		}
		return -1
	}, card)

	if len(digits) < 4 {
		return strings.Repeat("*", len(digits))
	}

	// Keep last 4 digits
	last4 := digits[len(digits)-4:]

	// For all card lengths, format as ****-****-****-XXXX
	return "****-****-****-" + last4
}

// maskSSN masks a Social Security Number
func maskSSN(ssn string) string {
	// Remove non-digit characters
	digits := strings.Map(func(r rune) rune {
		if r >= '0' && r <= '9' {
			return r
		}
		return -1
	}, ssn)

	if len(digits) != 9 {
		return ssn
	}

	return "***-**-" + digits[5:]
}

// maskPassport masks a passport number
func maskPassport(passport string) string {
	if len(passport) <= 2 {
		return strings.Repeat("*", len(passport))
	}

	// Keep first character and last 4 characters: A12345678 -> A***5678
	firstChar := string(passport[0])
	if len(passport) <= 4 {
		// Short passport: just keep first char and mask rest
		return firstChar + strings.Repeat("*", len(passport)-1)
	}

	// Standard passport: first char + *** + last 4 chars
	lastFour := passport[len(passport)-4:]
	return firstChar + "***" + lastFour
}

// maskIPAddress masks an IP address
func maskIPAddress(ip string) string {
	if strings.Contains(ip, ":") {
		// IPv6
		parts := strings.Split(ip, ":")
		if len(parts) <= 2 {
			return ip
		}
		// Mask all but the last part
		return strings.Join(parts[:len(parts)-1], ":") + ":***"
	}

	// IPv4
	parts := strings.Split(ip, ".")
	if len(parts) != 4 {
		return ip
	}

	// Mask last two octets
	return parts[0] + "." + parts[1] + ".***.***"
}

// inferPIITypeFromFieldName returns a PII type if the field name strongly
// suggests the value contains PII even when regex detection misses it.
// Matching is case-insensitive and checks for common suffixes/substrings.
func inferPIITypeFromFieldName(fieldName string) (port.PIIType, bool) {
	lower := strings.ToLower(fieldName)

	switch {
	case strings.Contains(lower, "email") || strings.Contains(lower, "e_mail"):
		return port.PIITypeEmail, true
	case strings.Contains(lower, "phone") || strings.Contains(lower, "mobile") ||
		strings.Contains(lower, "cell") || strings.Contains(lower, "fax"):
		return port.PIITypePhone, true
	case strings.Contains(lower, "ssn") || strings.Contains(lower, "social_security"):
		return port.PIITypeSSN, true
	case strings.Contains(lower, "credit_card") || strings.Contains(lower, "card_number") ||
		strings.Contains(lower, "cc_num"):
		return port.PIITypeCreditCard, true
	case strings.Contains(lower, "passport"):
		return port.PIITypePassport, true
	case lower == "ip" || strings.Contains(lower, "ip_address") ||
		strings.Contains(lower, "ipaddress") || strings.Contains(lower, "ip_addr"):
		return port.PIITypeIPAddress, true
	default:
		return "", false
	}
}
