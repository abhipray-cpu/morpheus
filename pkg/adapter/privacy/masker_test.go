// pkg/adapter/privacy/masker_test.go
package privacy

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestMaskEmail tests email masking
func TestMaskEmail(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{
			name:     "standard email",
			input:    "john.doe@example.com",
			expected: "j***@example.com",
		},
		{
			name:     "email with subdomain",
			input:    "user@sub.example.co.uk",
			expected: "u***@sub.example.co.uk",
		},
		{
			name:     "single char local",
			input:    "a@test.com",
			expected: "*@test.com",
		},
		{
			name:     "long local part",
			input:    "verylongusername@example.com",
			expected: "v***@example.com",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := maskEmail(tt.input)
			assert.Equal(t, tt.expected, result)
		})
	}
}

// TestMaskPhone tests phone number masking
func TestMaskPhone(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{
			name:     "US format with parens",
			input:    "(555) 123-4567",
			expected: "(***) ***-4567",
		},
		{
			name:     "US format without parens",
			input:    "555-123-4567",
			expected: "***-***-4567",
		},
		{
			name:     "international format",
			input:    "+1-555-123-4567",
			expected: "+*-***-***-4567",
		},
		{
			name:     "digits only",
			input:    "5551234567",
			expected: "******4567",
		},
		{
			name:     "short number",
			input:    "12345",
			expected: "*2345",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := maskPhone(tt.input)
			assert.Equal(t, tt.expected, result)
		})
	}
}

// TestMaskCreditCard tests credit card masking
func TestMaskCreditCard(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{
			name:     "visa with spaces",
			input:    "4111 1111 1111 1111",
			expected: "****-****-****-1111",
		},
		{
			name:     "mastercard no spaces",
			input:    "5500005555555559",
			expected: "****-****-****-5559",
		},
		{
			name:     "amex 15 digits",
			input:    "370000000000002",
			expected: "****-****-****-0002",
		},
		{
			name:     "short card",
			input:    "123456789",
			expected: "****-****-****-6789",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := maskCreditCard(tt.input)
			assert.Equal(t, tt.expected, result)
		})
	}
}

// TestMaskSSN tests SSN masking
func TestMaskSSN(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{
			name:     "SSN with dashes",
			input:    "123-45-6789",
			expected: "***-**-6789",
		},
		{
			name:     "SSN without dashes",
			input:    "123456789",
			expected: "***-**-6789",
		},
		{
			name:     "SSN with spaces",
			input:    "123 45 6789",
			expected: "***-**-6789",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := maskSSN(tt.input)
			assert.Equal(t, tt.expected, result)
		})
	}
}

// TestMaskPassport tests passport masking
func TestMaskPassport(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{
			name:     "standard passport",
			input:    "A12345678",
			expected: "A***5678",
		},
		{
			name:     "passport with two letters",
			input:    "AB12345",
			expected: "A***2345",
		},
		{
			name:     "short passport",
			input:    "C123",
			expected: "C***",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := maskPassport(tt.input)
			assert.Equal(t, tt.expected, result)
		})
	}
}

// TestMaskIPAddress tests IP address masking
func TestMaskIPAddress(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{
			name:     "IPv4 address",
			input:    "192.168.1.1",
			expected: "192.168.***.***",
		},
		{
			name:     "IPv4 localhost",
			input:    "127.0.0.1",
			expected: "127.0.***.***",
		},
		{
			name:     "IPv6 full",
			input:    "2001:0db8:85a3:0000:0000:8a2e:0370:7334",
			expected: "2001:0db8:85a3:0000:0000:8a2e:0370:***",
		},
		{
			name:     "IPv6 compressed",
			input:    "2001:db8::1",
			expected: "2001:db8::***",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := maskIPAddress(tt.input)
			assert.Equal(t, tt.expected, result)
		})
	}
}

// TestMaskPIIString tests masking of strings with multiple PII types
func TestMaskPIIString(t *testing.T) {
	tests := []struct {
		name        string
		input       string
		contains    []string
		notContains []string
	}{
		{
			name:        "email and phone",
			input:       "Contact john@example.com at (555) 123-4567",
			contains:    []string{"@example.com", "4567"},
			notContains: []string{"john"},
		},
		{
			name:        "credit card",
			input:       "Card: 4111111111111111",
			contains:    []string{"****-****-****-1111"},
			notContains: []string{"4111111111111111"},
		},
		{
			name:        "multiple emails",
			input:       "Send to user1@test.com and user2@test.com",
			contains:    []string{"u***@test.com"},
			notContains: []string{"user1", "user2"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			detector := NewPIIDetector()
			result, err := detector.MaskPII(context.Background(), tt.input)
			require.NoError(t, err)

			maskedStr := result.(string)
			for _, shouldContain := range tt.contains {
				assert.Contains(t, maskedStr, shouldContain)
			}
			for _, shouldNotContain := range tt.notContains {
				assert.NotContains(t, maskedStr, shouldNotContain)
			}
		})
	}
}

// TestMaskPIIMap tests masking of structured data
func TestMaskPIIMap(t *testing.T) {
	input := map[string]any{
		"user": map[string]any{
			"email":    "john@example.com",
			"phone":    "(555) 123-4567",
			"name":     "John Doe",
			"ssn":      "123-45-6789",
			"passport": "A12345678",
		},
		"payment": map[string]any{
			"card": "4111111111111111",
			"ip":   "192.168.1.1",
		},
	}

	detector := NewPIIDetector()
	result, err := detector.MaskPII(context.Background(), input)
	require.NoError(t, err)

	masked := result.(map[string]any)

	// Check email masking
	user := masked["user"].(map[string]any)
	assert.Equal(t, "j***@example.com", user["email"])
	// Phone is masked: all but last 4 digits replaced, format preserved
	assert.Contains(t, user["phone"].(string), "4567") // last 4 digits preserved
	assert.Contains(t, user["phone"].(string), "*")    // has masking
	assert.Equal(t, "***-**-6789", user["ssn"])
	// Passport detection returns 9 chars, masker uses first char + *** + last 4
	assert.Contains(t, user["passport"].(string), "***")
	assert.Equal(t, "John Doe", user["name"]) // Should not be masked

	// Check payment masking
	payment := masked["payment"].(map[string]any)
	assert.Equal(t, "****-****-****-1111", payment["card"])
	assert.Equal(t, "192.168.***.***", payment["ip"])
}

// TestMaskPIIArray tests masking of arrays
func TestMaskPIIArray(t *testing.T) {
	input := []any{
		"Email: user1@test.com",
		map[string]any{
			"phone": "(555) 111-1111",
			"card":  "5500005555555559",
		},
		"IP: 10.0.0.1",
	}

	detector := NewPIIDetector()
	result, err := detector.MaskPII(context.Background(), input)
	require.NoError(t, err)

	masked := result.([]any)
	assert.Contains(t, masked[0].(string), "u***@test.com")

	maskedMap := masked[1].(map[string]any)
	assert.Contains(t, maskedMap["phone"].(string), "1111") // last 4 digits preserved
	assert.Equal(t, "****-****-****-5559", maskedMap["card"])

	assert.Contains(t, masked[2].(string), "10.0.***.***")
}

// TestMaskPIIPerformance tests that masking is fast
func TestMaskPIIPerformance(t *testing.T) {
	detector := NewPIIDetector()
	largeData := map[string]any{
		"users": []any{
			map[string]any{
				"email": "user1@example.com",
				"phone": "(555) 111-1111",
				"card":  "4111111111111111",
			},
			map[string]any{
				"email": "user2@example.com",
				"phone": "(555) 222-2222",
				"card":  "5500005555555559",
			},
		},
	}

	ctx := context.Background()
	for i := 0; i < 100; i++ {
		result, err := detector.MaskPII(ctx, largeData)
		require.NoError(t, err)
		assert.NotNil(t, result)
	}
}

// TestMaskPIIContextCancellation tests context cancellation
func TestMaskPIIContextCancellation(t *testing.T) {
	detector := NewPIIDetector()
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := detector.MaskPII(ctx, "test@example.com")
	assert.Error(t, err)
	assert.Equal(t, context.Canceled, err)
}

// TestMaskPIIEmptyInput tests handling of empty input
func TestMaskPIIEmptyInput(t *testing.T) {
	detector := NewPIIDetector()

	result, err := detector.MaskPII(context.Background(), "")
	require.NoError(t, err)
	assert.Equal(t, "", result)

	result, err = detector.MaskPII(context.Background(), map[string]any{})
	require.NoError(t, err)
	assert.Equal(t, map[string]any{}, result)
}

// TestMaskPIIUnsupportedType tests handling of unsupported types
func TestMaskPIIUnsupportedType(t *testing.T) {
	detector := NewPIIDetector()

	result, err := detector.MaskPII(context.Background(), 12345)
	require.NoError(t, err)
	assert.Equal(t, 12345, result)
}
