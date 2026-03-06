// pkg/adapter/privacy/detector.go
package privacy

import (
	"context"
	"fmt"
	"reflect"

	"github.com/abhipray-cpu/morpheus/pkg/domain/port"
)

// PIIDetector implements the PrivacyPort interface for PII detection
type PIIDetector struct {
	patterns *Patterns
}

// NewPIIDetector creates a new PII detector instance
func NewPIIDetector() *PIIDetector {
	return &PIIDetector{
		patterns: NewPatterns(),
	}
}

// DetectPII detects all types of PII in the given data
// Supports string, map[string]any, and arrays
// Returns all detected PII instances with their locations and types
func (d *PIIDetector) DetectPII(ctx context.Context, data any) ([]port.PIIDetectionResult, error) {
	// Check context cancellation
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	default:
	}

	var results []port.PIIDetectionResult

	// Handle different input types
	switch v := data.(type) {
	case string:
		results = d.scanString(v, "")
		// Remove overlapping matches - keep higher confidence or earlier matches
		results = d.deduplicateResults(results)
	case map[string]any:
		results = d.scanRecursive(v, "")
		results = d.deduplicateResults(results)
	case []any:
		for i, item := range v {
			fieldName := fmt.Sprintf("[%d]", i)
			results = append(results, d.scanItem(item, fieldName)...)
		}
		results = d.deduplicateResults(results)
	default:
		// Try reflection for other types
		results = d.scanValue(reflect.ValueOf(data), "")
		results = d.deduplicateResults(results)
	}

	return results, nil
}

// MaskPII masks all detected PII in the data
// For strings, replaces PII values with masked versions
// For structured data, recursively masks all PII
func (d *PIIDetector) MaskPII(ctx context.Context, data any) (any, error) {
	m := NewPIIMasker(d)
	return m.MaskPII(ctx, data)
}

// TokenizePII replaces PII with encrypted tokens
// Implemented in tokenizer adapter (Day 42)
func (d *PIIDetector) TokenizePII(ctx context.Context, data any) (any, error) {
	t := NewPIITokenizer()
	return t.TokenizePII(ctx, data)
}

// DetokenizePII recovers original PII from tokens
// Implemented in tokenizer adapter (Day 42)
func (d *PIIDetector) DetokenizePII(ctx context.Context, data any, tokens map[string]string) (any, error) {
	t := NewPIITokenizer()
	return t.DetokenizePII(ctx, data, tokens)
}

// scanString scans a single string for all PII types
// Credit cards are detected BEFORE phones to avoid false positives
func (d *PIIDetector) scanString(s, fieldName string) []port.PIIDetectionResult {
	var results []port.PIIDetectionResult

	// Credit card detection FIRST (most specific patterns should go first)
	results = append(results, d.detectCreditCards(s, fieldName)...)

	// Email detection
	results = append(results, d.detectEmails(s, fieldName)...)

	// SSN detection
	results = append(results, d.detectSSNs(s, fieldName)...)

	// Phone detection (AFTER credit cards to avoid false positives)
	results = append(results, d.detectPhones(s, fieldName)...)

	// Passport detection
	results = append(results, d.detectPassports(s, fieldName)...)

	// IP address detection
	results = append(results, d.detectIPAddresses(s, fieldName)...)

	return results
}

// detectEmails finds all email addresses in the string
func (d *PIIDetector) detectEmails(s, fieldName string) []port.PIIDetectionResult {
	var results []port.PIIDetectionResult
	matches := d.patterns.EmailPattern.FindAllStringIndex(s, -1)

	for _, match := range matches {
		results = append(results, port.PIIDetectionResult{
			Type:       port.PIITypeEmail,
			Value:      s[match[0]:match[1]],
			StartIdx:   match[0],
			EndIdx:     match[1],
			Confidence: 0.95,
			Field:      fieldName,
		})
	}

	return results
}

// detectPhones finds all phone numbers in the string
func (d *PIIDetector) detectPhones(s, fieldName string) []port.PIIDetectionResult {
	var results []port.PIIDetectionResult
	matches := d.patterns.PhonePattern.FindAllStringIndex(s, -1)

	for _, match := range matches {
		results = append(results, port.PIIDetectionResult{
			Type:       port.PIITypePhone,
			Value:      s[match[0]:match[1]],
			StartIdx:   match[0],
			EndIdx:     match[1],
			Confidence: 0.90,
			Field:      fieldName,
		})
	}

	return results
}

// detectCreditCards finds all credit card numbers in the string
func (d *PIIDetector) detectCreditCards(s, fieldName string) []port.PIIDetectionResult {
	var results []port.PIIDetectionResult
	matches := d.patterns.CreditCardPattern.FindAllStringIndex(s, -1)

	for _, match := range matches {
		cardStr := s[match[0]:match[1]]

		// Validate using Luhn algorithm AND ensure minimum length
		// Credit cards are typically 13-19 digits
		digitStr := ""
		for _, ch := range cardStr {
			if ch >= '0' && ch <= '9' {
				digitStr += string(ch)
			}
		}

		// Must be at least 13 digits for credit card
		if len(digitStr) < 13 {
			continue
		}

		// Validate using Luhn algorithm
		if ValidateCreditCard(cardStr) {
			results = append(results, port.PIIDetectionResult{
				Type:       port.PIITypeCreditCard,
				Value:      cardStr,
				StartIdx:   match[0],
				EndIdx:     match[1],
				Confidence: 0.99, // Very high confidence for Luhn-validated cards
				Field:      fieldName,
			})
		}
	}

	return results
}

// detectSSNs finds all SSN numbers in the string
func (d *PIIDetector) detectSSNs(s, fieldName string) []port.PIIDetectionResult {
	var results []port.PIIDetectionResult
	matches := d.patterns.SSNPattern.FindAllStringIndex(s, -1)

	for _, match := range matches {
		ssnStr := s[match[0]:match[1]]

		// Validate SSN format and rules
		if ValidateSSN(ssnStr) {
			results = append(results, port.PIIDetectionResult{
				Type:       port.PIITypeSSN,
				Value:      ssnStr,
				StartIdx:   match[0],
				EndIdx:     match[1],
				Confidence: 0.92,
				Field:      fieldName,
			})
		}
	}

	return results
}

// detectPassports finds all passport numbers in the string
func (d *PIIDetector) detectPassports(s, fieldName string) []port.PIIDetectionResult {
	var results []port.PIIDetectionResult
	matches := d.patterns.PassportPattern.FindAllStringIndex(s, -1)

	for _, match := range matches {
		results = append(results, port.PIIDetectionResult{
			Type:       port.PIITypePassport,
			Value:      s[match[0]:match[1]],
			StartIdx:   match[0],
			EndIdx:     match[1],
			Confidence: 0.85, // Lower confidence as passports have various formats
			Field:      fieldName,
		})
	}

	return results
}

// detectIPAddresses finds all IP addresses (IPv4 and IPv6) in the string
func (d *PIIDetector) detectIPAddresses(s, fieldName string) []port.PIIDetectionResult {
	var results []port.PIIDetectionResult

	// IPv4 detection
	matches := d.patterns.IPv4Pattern.FindAllStringIndex(s, -1)
	for _, match := range matches {
		results = append(results, port.PIIDetectionResult{
			Type:       port.PIITypeIPAddress,
			Value:      s[match[0]:match[1]],
			StartIdx:   match[0],
			EndIdx:     match[1],
			Confidence: 0.98,
			Field:      fieldName,
		})
	}

	// IPv6 detection
	matches = d.patterns.IPv6Pattern.FindAllStringIndex(s, -1)
	for _, match := range matches {
		results = append(results, port.PIIDetectionResult{
			Type:       port.PIITypeIPAddress,
			Value:      s[match[0]:match[1]],
			StartIdx:   match[0],
			EndIdx:     match[1],
			Confidence: 0.95,
			Field:      fieldName,
		})
	}

	return results
}

// scanRecursive recursively scans a map for PII
func (d *PIIDetector) scanRecursive(m map[string]any, parentField string) []port.PIIDetectionResult {
	var results []port.PIIDetectionResult

	for key, value := range m {
		fieldName := key
		if parentField != "" {
			fieldName = parentField + "." + key
		}

		results = append(results, d.scanItem(value, fieldName)...)
	}

	return results
}

// scanItem scans a single item (can be string, map, array, etc)
func (d *PIIDetector) scanItem(item any, fieldName string) []port.PIIDetectionResult {
	var results []port.PIIDetectionResult

	switch v := item.(type) {
	case string:
		// Scan string for PII
		scanned := d.scanString(v, fieldName)
		results = append(results, scanned...)

	case map[string]any:
		// Recursively scan nested map
		results = append(results, d.scanRecursive(v, fieldName)...)

	case []any:
		// Scan array elements
		for i, elem := range v {
			elemFieldName := fmt.Sprintf("%s[%d]", fieldName, i)
			results = append(results, d.scanItem(elem, elemFieldName)...)
		}

	default:
		// Try reflection for other types
		results = append(results, d.scanValue(reflect.ValueOf(item), fieldName)...)
	}

	return results
}

// scanValue uses reflection to scan values
func (d *PIIDetector) scanValue(v reflect.Value, fieldName string) []port.PIIDetectionResult {
	var results []port.PIIDetectionResult

	switch v.Kind() {
	case reflect.String:
		results = d.scanString(v.String(), fieldName)
	case reflect.Slice, reflect.Array:
		for i := 0; i < v.Len(); i++ {
			elemFieldName := fmt.Sprintf("%s[%d]", fieldName, i)
			results = append(results, d.scanValue(v.Index(i), elemFieldName)...)
		}
	case reflect.Map:
		iter := v.MapRange()
		for iter.Next() {
			key := iter.Key().String()
			elemFieldName := key
			if fieldName != "" {
				elemFieldName = fieldName + "." + key
			}
			results = append(results, d.scanValue(iter.Value(), elemFieldName)...)
		}
	}

	return results
}

// deduplicateResults removes overlapping PII detections
// If two detections overlap, keeps the one with higher confidence or earlier detection
func (d *PIIDetector) deduplicateResults(results []port.PIIDetectionResult) []port.PIIDetectionResult {
	if len(results) <= 1 {
		return results
	}

	var deduped []port.PIIDetectionResult

	for i, r1 := range results {
		overlaps := false

		for j := 0; j < i; j++ {
			r2 := results[j]

			// Check if r1 overlaps with r2
			if r1.Field == r2.Field &&
				((r1.StartIdx >= r2.StartIdx && r1.StartIdx < r2.EndIdx) ||
					(r1.EndIdx > r2.StartIdx && r1.EndIdx <= r2.EndIdx) ||
					(r1.StartIdx <= r2.StartIdx && r1.EndIdx >= r2.EndIdx)) {

				// Overlaps found - skip r1 as r2 was already added
				overlaps = true
				break
			}
		}

		if !overlaps {
			deduped = append(deduped, r1)
		}
	}

	return deduped
}
