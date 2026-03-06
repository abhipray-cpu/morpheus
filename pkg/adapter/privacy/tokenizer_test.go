// pkg/adapter/privacy/tokenizer_test.go
package privacy

import (
	"context"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestTokenizeEmail tests email tokenization
func TestTokenizeEmail(t *testing.T) {
	tokenizer := NewPIITokenizer()

	email := "john.doe@example.com"
	token, err := tokenizer.TokenizeValue(context.Background(), email)
	require.NoError(t, err)

	// Token should be different from original
	assert.NotEqual(t, email, token)
	assert.NotEmpty(t, token)
	assert.True(t, strings.HasPrefix(token, "TOKEN_"))

	// Token should be deterministic (same input = same token)
	token2, err := tokenizer.TokenizeValue(context.Background(), email)
	require.NoError(t, err)
	assert.Equal(t, token, token2)

	// Different input should produce different token
	anotherEmail := "jane@example.com"
	token3, err := tokenizer.TokenizeValue(context.Background(), anotherEmail)
	require.NoError(t, err)
	assert.NotEqual(t, token, token3)
}

// TestDetokenizeEmail tests email detokenization
func TestDetokenizeEmail(t *testing.T) {
	tokenizer := NewPIITokenizer()

	email := "john.doe@example.com"
	token, err := tokenizer.TokenizeValue(context.Background(), email)
	require.NoError(t, err)

	// Detokenize should return original
	recovered, err := tokenizer.DetokenizeValue(context.Background(), token)
	require.NoError(t, err)
	assert.Equal(t, email, recovered)
}

// TestTokenizePhone tests phone tokenization
func TestTokenizePhone(t *testing.T) {
	tokenizer := NewPIITokenizer()

	phone := "(555) 123-4567"
	token, err := tokenizer.TokenizeValue(context.Background(), phone)
	require.NoError(t, err)

	assert.NotEqual(t, phone, token)

	recovered, err := tokenizer.DetokenizeValue(context.Background(), token)
	require.NoError(t, err)
	assert.Equal(t, phone, recovered)
}

// TestTokenizeCreditCard tests credit card tokenization
func TestTokenizeCreditCard(t *testing.T) {
	tokenizer := NewPIITokenizer()

	card := "4111111111111111"
	token, err := tokenizer.TokenizeValue(context.Background(), card)
	require.NoError(t, err)

	assert.NotEqual(t, card, token)

	recovered, err := tokenizer.DetokenizeValue(context.Background(), token)
	require.NoError(t, err)
	assert.Equal(t, card, recovered)
}

// TestTokenizeSSN tests SSN tokenization
func TestTokenizeSSN(t *testing.T) {
	tokenizer := NewPIITokenizer()

	ssn := "123-45-6789"
	token, err := tokenizer.TokenizeValue(context.Background(), ssn)
	require.NoError(t, err)

	assert.NotEqual(t, ssn, token)

	recovered, err := tokenizer.DetokenizeValue(context.Background(), token)
	require.NoError(t, err)
	assert.Equal(t, ssn, recovered)
}

// TestTokenizePIIString tests tokenization of PII strings
func TestTokenizePIIString(t *testing.T) {
	tokenizer := NewPIITokenizer()

	input := "Contact john@example.com at (555) 123-4567"
	result, err := tokenizer.TokenizePII(context.Background(), input)
	require.NoError(t, err)

	resultStr := result.(string)
	// Result should not contain original PII
	assert.NotContains(t, resultStr, "john@example.com")
	assert.NotContains(t, resultStr, "123-4567")

	// Should contain tokens
	assert.Contains(t, resultStr, "TOKEN_")
}

// TestTokenizePIIMap tests tokenization of structured data
func TestTokenizePIIMap(t *testing.T) {
	tokenizer := NewPIITokenizer()

	input := map[string]any{
		"email": "john@example.com",
		"phone": "(555) 123-4567",
		"name":  "John Doe",
	}

	result, err := tokenizer.TokenizePII(context.Background(), input)
	require.NoError(t, err)

	maskedMap := result.(map[string]any)

	// Extract tokens
	tokensInterface := maskedMap["__pii_tokens__"]
	delete(maskedMap, "__pii_tokens__") // Remove it from comparison
	tokens := tokensInterface.(map[string]string)

	assert.NotContains(t, maskedMap["email"], "john@example.com")
	assert.NotContains(t, maskedMap["phone"], "123-4567")
	assert.Equal(t, "John Doe", maskedMap["name"]) // Non-PII should be unchanged

	// Detokenize
	recovered, err := tokenizer.DetokenizePII(context.Background(), maskedMap, tokens)
	require.NoError(t, err)

	recoveredMap := recovered.(map[string]any)
	assert.Equal(t, "john@example.com", recoveredMap["email"])
	assert.Equal(t, "(555) 123-4567", recoveredMap["phone"])
	assert.Equal(t, "John Doe", recoveredMap["name"])
}

// TestTokenizePIIArray tests tokenization of arrays
func TestTokenizePIIArray(t *testing.T) {
	tokenizer := NewPIITokenizer()

	input := []any{
		"Email: user@example.com",
		map[string]any{
			"card": "4111111111111111",
		},
	}

	result, err := tokenizer.TokenizePII(context.Background(), input)
	require.NoError(t, err)

	resultArray := result.([]any)
	assert.NotContains(t, resultArray[0], "user@example.com")

	mapItem := resultArray[1].(map[string]any)
	assert.NotContains(t, mapItem["card"], "4111111111111111")
}

// TestTokenizePIIContextCancellation tests context cancellation
func TestTokenizePIIContextCancellation(t *testing.T) {
	tokenizer := NewPIITokenizer()
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := tokenizer.TokenizePII(ctx, "test@example.com")
	assert.Error(t, err)
	assert.Equal(t, context.Canceled, err)
}

// TestTokenizePIIPerformance tests tokenization performance
func TestTokenizePIIPerformance(t *testing.T) {
	tokenizer := NewPIITokenizer()

	data := map[string]any{
		"users": []any{
			map[string]any{
				"email": "user1@example.com",
				"phone": "(555) 111-1111",
				"card":  "4111111111111111",
			},
		},
	}

	ctx := context.Background()
	for i := 0; i < 10; i++ {
		result, err := tokenizer.TokenizePII(ctx, data)
		require.NoError(t, err)
		assert.NotNil(t, result)
	}
}

// TestTokenizePIIEmptyInput tests handling of empty input
func TestTokenizePIIEmptyInput(t *testing.T) {
	tokenizer := NewPIITokenizer()

	result, err := tokenizer.TokenizePII(context.Background(), "")
	require.NoError(t, err)
	assert.Equal(t, "", result)

	result, err = tokenizer.TokenizePII(context.Background(), map[string]any{})
	require.NoError(t, err)
}

// TestTokenizePIIUnsupportedType tests handling of unsupported types
func TestTokenizePIIUnsupportedType(t *testing.T) {
	tokenizer := NewPIITokenizer()

	result, err := tokenizer.TokenizePII(context.Background(), 12345)
	require.NoError(t, err)
	assert.Equal(t, 12345, result)
}

// TestTokenConsistency tests that tokens are consistent
func TestTokenConsistency(t *testing.T) {
	tokenizer := NewPIITokenizer()

	email := "test@example.com"

	// Tokenize multiple times
	token1, err := tokenizer.TokenizeValue(context.Background(), email)
	require.NoError(t, err)

	token2, err := tokenizer.TokenizeValue(context.Background(), email)
	require.NoError(t, err)

	// Should produce same token
	assert.Equal(t, token1, token2)
}

// TestInvalidTokenDetokenization tests detokenization with invalid token
func TestInvalidTokenDetokenization(t *testing.T) {
	tokenizer := NewPIITokenizer()

	invalidToken := "invalid-token-format"
	_, err := tokenizer.DetokenizeValue(context.Background(), invalidToken)
	assert.Error(t, err)
}
