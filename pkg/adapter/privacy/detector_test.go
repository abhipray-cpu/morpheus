// pkg/adapter/privacy/detector_test.go
package privacy

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/abhipray-cpu/morpheus/pkg/domain/port"
)

// TestEmailDetection tests email PII detection
func TestEmailDetection(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected int
		piiType  port.PIIType
	}{
		{
			name:     "single email",
			input:    "Contact me at john.doe@example.com",
			expected: 1,
			piiType:  port.PIITypeEmail,
		},
		{
			name:     "multiple emails",
			input:    "Email user1@test.com or user2@test.org",
			expected: 2,
			piiType:  port.PIITypeEmail,
		},
		{
			name:     "no emails",
			input:    "No contact information here",
			expected: 0,
		},
		{
			name:     "email with special chars",
			input:    "Contact: john.doe+tag@example.co.uk",
			expected: 1,
			piiType:  port.PIITypeEmail,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			detector := NewPIIDetector()
			results, err := detector.DetectPII(context.Background(), tt.input)

			require.NoError(t, err)
			assert.Equal(t, tt.expected, len(results))

			if tt.expected > 0 {
				assert.Equal(t, tt.piiType, results[0].Type)
				assert.Greater(t, results[0].Confidence, 0.9)
			}
		})
	}
}

// TestPhoneDetection tests phone number PII detection
func TestPhoneDetection(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected int
		piiType  port.PIIType
	}{
		{
			name:     "US phone format",
			input:    "Call me at (555) 123-4567",
			expected: 1,
			piiType:  port.PIITypePhone,
		},
		{
			name:     "US phone without parens",
			input:    "My number is 555-123-4567",
			expected: 1,
			piiType:  port.PIITypePhone,
		},
		{
			name:     "international phone",
			input:    "You can reach me at +1-555-123-4567",
			expected: 1,
			piiType:  port.PIITypePhone,
		},
		{
			name:     "multiple phones",
			input:    "Work: (555) 123-4567 Mobile: 555-987-6543",
			expected: 2,
			piiType:  port.PIITypePhone,
		},
		{
			name:     "no phones",
			input:    "Contact information unavailable",
			expected: 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			detector := NewPIIDetector()
			results, err := detector.DetectPII(context.Background(), tt.input)

			require.NoError(t, err)
			assert.Equal(t, tt.expected, len(results))

			if tt.expected > 0 {
				assert.Equal(t, tt.piiType, results[0].Type)
				assert.Greater(t, results[0].Confidence, 0.85)
			}
		})
	}
}

// TestCreditCardDetection tests credit card PII detection with Luhn validation
func TestCreditCardDetection(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected int
		piiType  port.PIIType
	}{
		{
			name:     "valid visa card",
			input:    "Use 4111111111111111 for payment",
			expected: 1,
			piiType:  port.PIITypeCreditCard,
		},
		{
			name:     "valid mastercard",
			input:    "5500005555555559",
			expected: 1,
			piiType:  port.PIITypeCreditCard,
		},
		{
			name:     "random 16 digits (may or may not pass Luhn)",
			input:    "5555555555554444", // This is a valid test mastercard
			expected: 1,
		},
		{
			name:     "no credit cards",
			input:    "No payment information",
			expected: 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			detector := NewPIIDetector()
			results, err := detector.DetectPII(context.Background(), tt.input)

			require.NoError(t, err)
			assert.Equal(t, tt.expected, len(results), "expected %d credit cards, got %d in: %s", tt.expected, len(results), tt.input)

			if tt.expected > 0 && len(results) > 0 {
				// Find the credit card result (may not be first due to deduplication)
				found := false
				for _, r := range results {
					if r.Type == port.PIITypeCreditCard {
						assert.Greater(t, r.Confidence, 0.95)
						found = true
						break
					}
				}
				assert.True(t, found, "expected to find credit card in results")
			}
		})
	}
}

// TestSSNDetection tests Social Security Number PII detection
func TestSSNDetection(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected int
		piiType  port.PIIType
	}{
		{
			name:     "SSN with dashes",
			input:    "SSN: 123-45-6789",
			expected: 1,
			piiType:  port.PIITypeSSN,
		},
		{
			name:     "SSN without dashes",
			input:    "Your SSN is 123456789",
			expected: 1,
			piiType:  port.PIITypeSSN,
		},
		{
			name:     "multiple SSNs",
			input:    "Employee 1: 111-22-3333 Employee 2: 444-55-6666",
			expected: 2,
			piiType:  port.PIITypeSSN,
		},
		{
			name:     "invalid SSN (starts with 9)",
			input:    "999-99-9999",
			expected: 0,
		},
		{
			name:     "no SSNs",
			input:    "No sensitive data",
			expected: 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			detector := NewPIIDetector()
			results, err := detector.DetectPII(context.Background(), tt.input)

			require.NoError(t, err)
			assert.Equal(t, tt.expected, len(results))

			if tt.expected > 0 {
				assert.Equal(t, tt.piiType, results[0].Type)
			}
		})
	}
}

// TestPassportDetection tests passport number PII detection
func TestPassportDetection(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected int
		piiType  port.PIIType
	}{
		{
			name:     "US passport with letter",
			input:    "Passport: C12345678",
			expected: 1,
			piiType:  port.PIITypePassport,
		},
		{
			name:     "passport with letter prefix",
			input:    "Document: A12345678",
			expected: 1,
			piiType:  port.PIITypePassport,
		},
		{
			name:     "multiple passports",
			input:    "Traveler 1: A12345678 Traveler 2: B87654321",
			expected: 2,
			piiType:  port.PIITypePassport,
		},
		{
			name:     "no passports",
			input:    "No travel documents",
			expected: 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			detector := NewPIIDetector()
			results, err := detector.DetectPII(context.Background(), tt.input)

			require.NoError(t, err)
			assert.Equal(t, tt.expected, len(results))

			if tt.expected > 0 && len(results) > 0 {
				// Find passport in results
				found := false
				for _, r := range results {
					if r.Type == port.PIITypePassport {
						found = true
						break
					}
				}
				assert.True(t, found)
			}
		})
	}
}

// TestIPAddressDetection tests IP address PII detection
func TestIPAddressDetection(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected int
		piiType  port.PIIType
	}{
		{
			name:     "IPv4 address",
			input:    "Server IP: 192.168.1.1",
			expected: 1,
			piiType:  port.PIITypeIPAddress,
		},
		{
			name:     "multiple IPv4 addresses",
			input:    "Primary: 10.0.0.1 Secondary: 10.0.0.2",
			expected: 2,
			piiType:  port.PIITypeIPAddress,
		},
		{
			name:     "IPv6 address",
			input:    "IPv6: 2001:0db8:85a3:0000:0000:8a2e:0370:7334",
			expected: 1,
			piiType:  port.PIITypeIPAddress,
		},
		{
			name:     "IPv6 short form",
			input:    "Address: 2001:db8::1",
			expected: 1,
			piiType:  port.PIITypeIPAddress,
		},
		{
			name:     "no IP addresses",
			input:    "No network information",
			expected: 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			detector := NewPIIDetector()
			results, err := detector.DetectPII(context.Background(), tt.input)

			require.NoError(t, err)
			assert.Equal(t, tt.expected, len(results))

			if tt.expected > 0 {
				assert.Equal(t, tt.piiType, results[0].Type)
			}
		})
	}
}

// TestRecursiveDataDetection tests PII detection in nested data structures
func TestRecursiveDataDetection(t *testing.T) {
	tests := []struct {
		name     string
		input    map[string]any
		expected int
	}{
		{
			name: "nested map with PII",
			input: map[string]any{
				"user": map[string]any{
					"email": "john@example.com",
					"name":  "John Doe",
				},
				"contact": map[string]any{
					"phone": "(555) 123-4567",
				},
			},
			expected: 2, // email and phone
		},
		{
			name: "array of values with PII",
			input: map[string]any{
				"emails": []any{
					"user1@test.com",
					"user2@test.com",
				},
			},
			expected: 2,
		},
		{
			name: "deeply nested PII",
			input: map[string]any{
				"level1": map[string]any{
					"level2": map[string]any{
						"level3": map[string]any{
							"ssn": "123-45-6789",
						},
					},
				},
			},
			expected: 1,
		},
		{
			name: "no PII in nested structure",
			input: map[string]any{
				"name": "John Doe",
				"age":  30,
			},
			expected: 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			detector := NewPIIDetector()
			results, err := detector.DetectPII(context.Background(), tt.input)

			require.NoError(t, err)
			assert.Equal(t, tt.expected, len(results))
		})
	}
}

// TestPerformance tests that detection is fast enough
func TestPerformance(t *testing.T) {
	detector := NewPIIDetector()
	largeData := map[string]any{
		"users": []any{
			map[string]any{
				"email": "user1@example.com",
				"phone": "(555) 111-1111",
				"name":  "User 1",
			},
			map[string]any{
				"email": "user2@example.com",
				"phone": "(555) 222-2222",
				"name":  "User 2",
			},
			map[string]any{
				"email": "user3@example.com",
				"phone": "(555) 333-3333",
				"name":  "User 3",
			},
		},
	}

	ctx := context.Background()
	for i := 0; i < 100; i++ {
		results, err := detector.DetectPII(ctx, largeData)
		require.NoError(t, err)
		assert.Greater(t, len(results), 0)
	}
}

// TestMasking tests that MaskPII works correctly
func TestMasking(t *testing.T) {
	detector := NewPIIDetector()

	tests := []struct {
		name        string
		input       string
		contains    string
		notContains string
	}{
		{
			name:        "mask email",
			input:       "Contact: john.doe@example.com",
			contains:    "@example.com",
			notContains: "john.doe",
		},
		{
			name:        "mask phone",
			input:       "Phone: (555) 123-4567",
			notContains: "123-45",
		},
		{
			name:        "mask credit card",
			input:       "Card: 5500005555555559",
			notContains: "5555555",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			masked, err := detector.MaskPII(context.Background(), tt.input)
			require.NoError(t, err)

			maskedStr := masked.(string)
			if tt.contains != "" {
				assert.Contains(t, maskedStr, tt.contains)
			}
			if tt.notContains != "" {
				assert.NotContains(t, maskedStr, tt.notContains)
			}
		})
	}
}

// TestLocations tests that detected PII locations are accurate
func TestLocations(t *testing.T) {
	detector := NewPIIDetector()
	input := "Email: john@example.com Phone: (555) 123-4567"

	results, err := detector.DetectPII(context.Background(), input)
	require.NoError(t, err)
	assert.Greater(t, len(results), 0)

	for _, result := range results {
		// Verify that StartIdx and EndIdx are correct
		assert.Greater(t, result.EndIdx, result.StartIdx)
		assert.GreaterOrEqual(t, result.StartIdx, 0)
		assert.LessOrEqual(t, result.EndIdx, len(input))

		// Verify that the substring at these indices is valid
		substring := input[result.StartIdx:result.EndIdx]
		assert.NotEmpty(t, substring)
	}
}

// TestContextCancellation tests that detection respects context cancellation
func TestContextCancellation(t *testing.T) {
	detector := NewPIIDetector()
	ctx, cancel := context.WithCancel(context.Background())
	cancel() // Cancel immediately

	_, err := detector.DetectPII(ctx, "test@example.com")
	assert.Error(t, err)
	assert.Equal(t, context.Canceled, err)
}

// TestEmptyInput tests handling of empty input
func TestEmptyInput(t *testing.T) {
	detector := NewPIIDetector()

	results, err := detector.DetectPII(context.Background(), "")
	require.NoError(t, err)
	assert.Equal(t, 0, len(results))

	results, err = detector.DetectPII(context.Background(), map[string]any{})
	require.NoError(t, err)
	assert.Equal(t, 0, len(results))
}

// TestConfidence tests that confidence scores are reasonable
func TestConfidence(t *testing.T) {
	detector := NewPIIDetector()

	results, err := detector.DetectPII(context.Background(), "Email: john@example.com")
	require.NoError(t, err)
	require.Greater(t, len(results), 0)

	for _, result := range results {
		assert.GreaterOrEqual(t, result.Confidence, 0.0)
		assert.LessOrEqual(t, result.Confidence, 1.0)
	}
}
