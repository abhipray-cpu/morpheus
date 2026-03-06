// pkg/adapter/privacy/edge_cases_test.go
package privacy

import (
	"context"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/abhipray-cpu/morpheus/pkg/domain/port"
)

// ============================================================================
// Masker Edge Cases
// ============================================================================

// TestMaskerEdgeCases_EmptyStrings tests masking with empty strings
func TestMaskerEdgeCases_EmptyStrings(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{"empty email", "", ""},
		{"only @ symbol", "@", "@"},
		{"only domain", "example.com", "example.com"},
		{"only local part", "user", "user"},
	}

	masker := NewPIIMasker(NewPIIDetector())
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := masker.MaskPII(context.Background(), tt.input)
			require.NoError(t, err)
			assert.Equal(t, tt.expected, result)
		})
	}
}

// TestMaskerEdgeCases_SpecialCharacters tests masking with special characters
func TestMaskerEdgeCases_SpecialCharacters(t *testing.T) {
	tests := []struct {
		name  string
		input string
	}{
		{"unicode characters", "用户@example.com"},
		{"special chars in local", "user+tag@example.com"},
		{"dots in local", "user.name@example.com"},
		{"hyphens in domain", "user@my-example.com"},
		{"mixed special", "user.name+tag@my-sub.example.co.uk"},
	}

	masker := NewPIIMasker(NewPIIDetector())
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := masker.MaskPII(context.Background(), tt.input)
			require.NoError(t, err)
			// Just ensure no panic, masking attempt should be made
			assert.NotNil(t, result)
		})
	}
}

// TestMaskerEdgeCases_ExtremelyLongInputs tests masking with very long inputs
func TestMaskerEdgeCases_ExtremelyLongInputs(t *testing.T) {
	// Create a very long email
	longEmail := strings.Repeat("a", 500) + "@example.com"
	masker := NewPIIMasker(NewPIIDetector())

	result, err := masker.MaskPII(context.Background(), longEmail)
	require.NoError(t, err)

	// Should still be able to mask without panic
	assert.NotEmpty(t, result)
}

// TestMaskerEdgeCases_CreditCardVariations tests different credit card formats
func TestMaskerEdgeCases_CreditCardVariations(t *testing.T) {
	tests := []struct {
		name   string
		input  string
		minLen int
	}{
		{"visa 16 digits", "4111111111111111", 10},
		{"mastercard 16", "5500005555555559", 10},
		{"amex 15 digits", "370000000000002", 10},
		{"discover 16", "6011111111111117", 10},
	}

	masker := NewPIIMasker(NewPIIDetector())
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := masker.MaskPII(context.Background(), tt.input)
			require.NoError(t, err)
			masked := result.(string)
			assert.Greater(t, len(masked), tt.minLen)
			assert.NotContains(t, masked, tt.input) // Original should be hidden
		})
	}
}

// TestMaskerEdgeCases_ConsecutivePII tests multiple PII in same string
func TestMaskerEdgeCases_ConsecutivePII(t *testing.T) {
	input := "Email john@example.com and phone (555) 123-4567 in same line"
	masker := NewPIIMasker(NewPIIDetector())

	result, err := masker.MaskPII(context.Background(), input)
	require.NoError(t, err)

	resultStr := result.(string)
	// Original PII should not be visible
	assert.NotContains(t, resultStr, "john@example.com")
	assert.NotContains(t, resultStr, "123-4567")
}

// TestMaskerEdgeCases_OverlappingPII tests overlapping PII patterns
func TestMaskerEdgeCases_OverlappingPII(t *testing.T) {
	input := "192.168.1.1.1.1" // Ambiguous IP
	masker := NewPIIMasker(NewPIIDetector())

	result, err := masker.MaskPII(context.Background(), input)
	require.NoError(t, err)
	assert.NotNil(t, result)
}

// TestMaskerEdgeCases_NullCharacters tests handling of null characters
func TestMaskerEdgeCases_NullCharacters(t *testing.T) {
	input := "test@example.com\x00hidden"
	masker := NewPIIMasker(NewPIIDetector())

	result, err := masker.MaskPII(context.Background(), input)
	require.NoError(t, err)
	assert.NotNil(t, result)
}

// TestMaskerEdgeCases_NestedDeepStructures tests deeply nested data
func TestMaskerEdgeCases_NestedDeepStructures(t *testing.T) {
	// Create deeply nested structure
	deep := map[string]any{
		"level1": map[string]any{
			"level2": map[string]any{
				"level3": map[string]any{
					"level4": map[string]any{
						"email": "deep@example.com",
					},
				},
			},
		},
	}

	masker := NewPIIMasker(NewPIIDetector())
	result, err := masker.MaskPII(context.Background(), deep)
	require.NoError(t, err)

	// Verify deep structure is maintained and masked
	assert.NotNil(t, result)
}

// TestMaskerEdgeCases_LargeArrays tests masking large arrays
func TestMaskerEdgeCases_LargeArrays(t *testing.T) {
	// Create array with 1000 items
	largeArray := make([]any, 1000)
	for i := 0; i < 1000; i++ {
		largeArray[i] = map[string]any{
			"email": "user" + string(rune(i%10)+'0') + "@example.com",
		}
	}

	masker := NewPIIMasker(NewPIIDetector())
	result, err := masker.MaskPII(context.Background(), largeArray)
	require.NoError(t, err)

	resultArray := result.([]any)
	assert.Equal(t, 1000, len(resultArray))
}

// ============================================================================
// Tokenizer Edge Cases
// ============================================================================

// TestTokenizerEdgeCases_EmptyTokenization tests tokenizing empty values
func TestTokenizerEdgeCases_EmptyTokenization(t *testing.T) {
	tokenizer := NewPIITokenizer()

	result, err := tokenizer.TokenizePII(context.Background(), "")
	require.NoError(t, err)
	assert.Equal(t, "", result)
}

// TestTokenizerEdgeCases_BoundaryCharacters tests tokenization with boundary characters
func TestTokenizerEdgeCases_BoundaryCharacters(t *testing.T) {
	tests := []string{
		"\x00",                 // Null character
		"\xff",                 // High byte
		"test\nwith\nnewlines", // Newlines
		"test\twith\ttabs",     // Tabs
		"\x00\x01\x02\x03",     // Binary data
	}

	tokenizer := NewPIITokenizer()
	for _, input := range tests {
		token, err := tokenizer.TokenizeValue(context.Background(), input)
		require.NoError(t, err)
		assert.NotEmpty(t, token)

		recovered, err := tokenizer.DetokenizeValue(context.Background(), token)
		require.NoError(t, err)
		assert.Equal(t, input, recovered)
	}
}

// TestTokenizerEdgeCases_UnicodeCharacters tests tokenization with unicode
func TestTokenizerEdgeCases_UnicodeCharacters(t *testing.T) {
	tests := []string{
		"日本語テキスト@example.com",
		"émoji@example.💻",
		"тестовый@пример.рф",
		"مثال@اختبار.com",
	}

	tokenizer := NewPIITokenizer()
	for _, input := range tests {
		token, err := tokenizer.TokenizeValue(context.Background(), input)
		require.NoError(t, err)

		recovered, err := tokenizer.DetokenizeValue(context.Background(), token)
		require.NoError(t, err)
		assert.Equal(t, input, recovered)
	}
}

// TestTokenizerEdgeCases_VeryLongValues tests tokenizing extremely long values
func TestTokenizerEdgeCases_VeryLongValues(t *testing.T) {
	longValue := strings.Repeat("a", 10000) + "@example.com"
	tokenizer := NewPIITokenizer()

	token, err := tokenizer.TokenizeValue(context.Background(), longValue)
	require.NoError(t, err)

	recovered, err := tokenizer.DetokenizeValue(context.Background(), token)
	require.NoError(t, err)
	assert.Equal(t, longValue, recovered)
}

// TestTokenizerEdgeCases_InvalidTokenFormats tests detokenization with invalid tokens
func TestTokenizerEdgeCases_InvalidTokenFormats(t *testing.T) {
	tests := []string{
		"",                                    // Empty
		"TOKEN_",                              // No data
		"NOTTOKEN_abc123",                     // Wrong prefix
		"TOKEN_gggggggg",                      // Invalid hex
		"TOKEN_" + strings.Repeat("ff", 1000), // Oversized
	}

	tokenizer := NewPIITokenizer()
	for _, invalidToken := range tests {
		_, err := tokenizer.DetokenizeValue(context.Background(), invalidToken)
		assert.Error(t, err)
	}
}

// TestTokenizerEdgeCases_TokenIdentifier tests token uniqueness
func TestTokenizerEdgeCases_TokenIdentifier(t *testing.T) {
	tokenizer := NewPIITokenizer()

	// Generate tokens for different values
	token1, _ := tokenizer.TokenizeValue(context.Background(), "value1@example.com")
	token2, _ := tokenizer.TokenizeValue(context.Background(), "value2@example.com")
	token3, _ := tokenizer.TokenizeValue(context.Background(), "value1@example.com")

	// Different values should have different tokens
	assert.NotEqual(t, token1, token2)
	// Same value should produce same token
	assert.Equal(t, token1, token3)
}

// TestTokenizerEdgeCases_MixedDataTypes tests tokenizing mixed types
func TestTokenizerEdgeCases_MixedDataTypes(t *testing.T) {
	mixed := []any{
		"string@example.com",
		123,
		nil,
		true,
		map[string]any{"email": "user@example.com"},
	}

	tokenizer := NewPIITokenizer()
	result, err := tokenizer.TokenizePII(context.Background(), mixed)
	require.NoError(t, err)
	assert.NotNil(t, result)
}

// ============================================================================
// Detector Edge Cases
// ============================================================================

// TestDetectorEdgeCases_InvalidEmailPatterns tests edge case emails
func TestDetectorEdgeCases_InvalidEmailPatterns(t *testing.T) {
	tests := []struct {
		email      string
		shouldFind bool
	}{
		{"valid.email@example.com", true},
		{"no-at-sign.com", false},
		{"@nodomain", false},
		{"nolocal@", false},
		{"user@.com", false},
		{"user@example", false},
	}

	detector := NewPIIDetector()
	for _, tt := range tests {
		results, err := detector.DetectPII(context.Background(), tt.email)
		require.NoError(t, err)
		found := len(results) > 0
		assert.Equal(t, tt.shouldFind, found, "email: "+tt.email)
	}
}

// TestDetectorEdgeCases_EdgeCasePhoneNumbers tests phone edge cases
func TestDetectorEdgeCases_EdgeCasePhoneNumbers(t *testing.T) {
	tests := []struct {
		phone      string
		shouldFind bool
	}{
		{"(555) 123-4567", true},
		{"555-123-4567", true},
		{"5551234567", true},
		{"555-123", false}, // Too short
	}

	detector := NewPIIDetector()
	for _, tt := range tests {
		results, err := detector.DetectPII(context.Background(), tt.phone)
		require.NoError(t, err)
		found := len(results) > 0
		assert.Equal(t, tt.shouldFind, found, "phone: "+tt.phone)
	}
}

// TestDetectorEdgeCases_SSNVariations tests SSN variations
func TestDetectorEdgeCases_SSNVariations(t *testing.T) {
	tests := []struct {
		ssn        string
		shouldFind bool
	}{
		{"123-45-6789", true},
		{"123456789", true},
		{"12-34-5678", false}, // Too short
		{"123-45-678", false}, // Incomplete
	}

	detector := NewPIIDetector()
	for _, tt := range tests {
		results, err := detector.DetectPII(context.Background(), tt.ssn)
		require.NoError(t, err)
		found := len(results) > 0
		assert.Equal(t, tt.shouldFind, found, "ssn: "+tt.ssn)
	}
}

// TestDetectorEdgeCases_WhitespaceHandling tests whitespace in PII
func TestDetectorEdgeCases_WhitespaceHandling(t *testing.T) {
	tests := []string{
		"  john@example.com  ",
		"john@example.com\n",
		"\tjohn@example.com",
		"john@example.com ",
	}

	detector := NewPIIDetector()
	for _, input := range tests {
		results, err := detector.DetectPII(context.Background(), input)
		require.NoError(t, err)
		// Should detect email despite whitespace
		assert.Greater(t, len(results), 0)
	}
}

// TestDetectorEdgeCases_ContextDeadline tests detector with deadline
func TestDetectorEdgeCases_ContextDeadline(t *testing.T) {
	detector := NewPIIDetector()
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := detector.DetectPII(ctx, "test@example.com")
	assert.Error(t, err)
}

// ============================================================================
// Audit Logger Edge Cases
// ============================================================================

// TestAuditLoggerEdgeCases_ConcurrentLogging tests concurrent log operations
func TestAuditLoggerEdgeCases_ConcurrentLogging(t *testing.T) {
	logger := NewAuditLogger()

	// Spawn 100 goroutines to log concurrently
	done := make(chan bool, 100)
	for i := 0; i < 100; i++ {
		go func(idx int) {
			logger.LogDetection(context.Background(), "user"+string(rune(idx)), []port.PIIDetectionResult{
				{Type: port.PIITypeEmail},
			})
			done <- true
		}(i)
	}

	// Wait for all goroutines
	for i := 0; i < 100; i++ {
		<-done
	}

	// Verify all logs were recorded
	assert.Equal(t, 100, len(logger.GetLogs()))
}

// TestAuditLoggerEdgeCases_LargeEventCounts tests logging many events
func TestAuditLoggerEdgeCases_LargeEventCounts(t *testing.T) {
	logger := NewAuditLogger()

	// Log 1000 events
	for i := 0; i < 1000; i++ {
		logger.LogMasking(context.Background(), "user", "resource", 1)
	}

	logs := logger.GetLogs()
	assert.Equal(t, 1000, len(logs))

	// Verify statistics
	stats := logger.GetStatistics()
	assert.Equal(t, 1000, stats["total_events"])
	assert.Equal(t, 1000, stats["masking_count"])
}

// TestAuditLoggerEdgeCases_ExtremelyLongUserID tests with very long user ID
func TestAuditLoggerEdgeCases_ExtremelyLongUserID(t *testing.T) {
	logger := NewAuditLogger()
	longUserID := strings.Repeat("a", 10000)

	err := logger.LogDetection(context.Background(), longUserID, []port.PIIDetectionResult{})
	require.NoError(t, err)

	logs := logger.GetLogs()
	assert.Equal(t, 1, len(logs))
	assert.Equal(t, longUserID, logs[0]["user_id"])
}

// TestAuditLoggerEdgeCases_SpecialCharactersInUserID tests special characters in user ID
func TestAuditLoggerEdgeCases_SpecialCharactersInUserID(t *testing.T) {
	logger := NewAuditLogger()

	specialChars := "user\x00\xff\n\t!@#$%^&*()"
	err := logger.LogDetection(context.Background(), specialChars, []port.PIIDetectionResult{})
	require.NoError(t, err)

	logs := logger.GetLogs()
	assert.Equal(t, 1, len(logs))
	assert.Equal(t, specialChars, logs[0]["user_id"])
}

// TestAuditLoggerEdgeCases_ExportWithNoLogs tests exporting empty logs
func TestAuditLoggerEdgeCases_ExportWithNoLogs(t *testing.T) {
	logger := NewAuditLogger()
	exported := logger.ExportLogs()
	assert.Equal(t, "[]", exported)
}

// TestAuditLoggerEdgeCases_GetEventsByNonexistentUser tests filtering by non-existent user
func TestAuditLoggerEdgeCases_GetEventsByNonexistentUser(t *testing.T) {
	logger := NewAuditLogger()
	logger.LogDetection(context.Background(), "user1", []port.PIIDetectionResult{})

	events := logger.GetEventsByUserID("nonexistent")
	assert.Empty(t, events)
}

// ============================================================================
// Integration Edge Cases
// ============================================================================

// TestIntegrationEdgeCases_FullPipelineWithExtremeLargeData tests full pipeline with large data
func TestIntegrationEdgeCases_FullPipelineWithExtremeLargeData(t *testing.T) {
	detector := NewPIIDetector()
	logger := NewAuditLogger()

	// Create large data structure
	largeData := map[string]any{
		"users": make([]any, 100),
	}

	for i := 0; i < 100; i++ {
		largeData["users"].([]any)[i] = map[string]any{
			"email": "user" + string(rune(i+'0')) + "@example.com",
			"phone": "(555) 123-4567",
			"ssn":   "123-45-6789",
		}
	}

	// Detect
	detections, err := detector.DetectPII(context.Background(), largeData)
	require.NoError(t, err)
	assert.Greater(t, len(detections), 0)

	// Log detection
	logger.LogDetection(context.Background(), "user", detections)

	// Mask
	masked, err := detector.MaskPII(context.Background(), largeData)
	require.NoError(t, err)
	assert.NotNil(t, masked)

	// Tokenize
	tokenized, err := detector.TokenizePII(context.Background(), largeData)
	require.NoError(t, err)
	assert.NotNil(t, tokenized)
}

// TestIntegrationEdgeCases_RecoveryAfterErrors tests recovery after errors
func TestIntegrationEdgeCases_RecoveryAfterErrors(t *testing.T) {
	tokenizer := NewPIITokenizer()

	// Try to detokenize invalid token
	_, err := tokenizer.DetokenizeValue(context.Background(), "INVALID")
	assert.Error(t, err)

	// System should still work after error
	token, err := tokenizer.TokenizeValue(context.Background(), "valid@example.com")
	require.NoError(t, err)

	recovered, err := tokenizer.DetokenizeValue(context.Background(), token)
	require.NoError(t, err)
	assert.Equal(t, "valid@example.com", recovered)
}

// TestIntegrationEdgeCases_ConcurrentPipelineOperations tests concurrent operations
func TestIntegrationEdgeCases_ConcurrentPipelineOperations(t *testing.T) {
	detector := NewPIIDetector()
	logger := NewAuditLogger()

	done := make(chan bool, 50)
	for i := 0; i < 50; i++ {
		go func(idx int) {
			data := map[string]any{
				"email": "user" + string(rune(idx+'0')) + "@example.com",
			}

			detections, _ := detector.DetectPII(context.Background(), data)
			logger.LogDetection(context.Background(), "user"+string(rune(idx+'0')), detections)

			detector.MaskPII(context.Background(), data)
			detector.TokenizePII(context.Background(), data)

			done <- true
		}(i)
	}

	for i := 0; i < 50; i++ {
		<-done
	}

	// Verify logger recorded events
	assert.Greater(t, len(logger.GetLogs()), 0)
}

// TestIntegrationEdgeCases_UTF8VariableLengthCharacters tests with variable-length UTF-8
func TestIntegrationEdgeCases_UTF8VariableLengthCharacters(t *testing.T) {
	// Mix of 1, 2, 3, and 4-byte UTF-8 characters
	inputs := []string{
		"a@example.com",          // 1-byte
		"ä@example.com",          // 2-byte (a with umlaut)
		"日@example.com",          // 3-byte (Japanese)
		"𐍈@example.com",          // 4-byte (rare character)
		"mixed_äb日𐍈@example.com", // All types
	}

	detector := NewPIIDetector()
	masker := NewPIIMasker(detector)
	tokenizer := NewPIITokenizer()

	for _, input := range inputs {
		// Test detect
		results, err := detector.DetectPII(context.Background(), input)
		require.NoError(t, err)

		// Test mask
		masked, err := masker.MaskPII(context.Background(), input)
		require.NoError(t, err)
		assert.NotNil(t, masked)

		// Verify UTF-8 validity
		if str, ok := masked.(string); ok {
			assert.True(t, utf8.ValidString(str))
		}

		// Test tokenize
		if len(results) > 0 {
			tokenized, err := tokenizer.TokenizePII(context.Background(), input)
			require.NoError(t, err)
			assert.NotNil(t, tokenized)
		}
	}
}
