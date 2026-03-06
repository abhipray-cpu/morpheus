// pkg/adapter/privacy/tokenizer.go
package privacy

import (
	"context"
	"crypto/aes"
	"crypto/cipher"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"reflect"
	"strings"

	"github.com/abhipray-cpu/morpheus/pkg/domain/port"
)

// PIITokenizer implements reversible tokenization for PII using AES-256 encryption
type PIITokenizer struct {
	detector *PIIDetector
	encKey   [32]byte // AES-256 key (32 bytes)
}

// NewPIITokenizer creates a new PII tokenizer with a derived encryption key
func NewPIITokenizer() *PIITokenizer {
	// Derive a 32-byte key from a fixed seed for deterministic tokenization
	// In production, this should be loaded from secure configuration
	hash := sha256.Sum256([]byte("morpheus-pii-tokenizer-key-2026"))
	var encKey [32]byte
	copy(encKey[:], hash[:]) // SHA256 produces exactly 32 bytes — no padding needed

	return &PIITokenizer{
		detector: NewPIIDetector(),
		encKey:   encKey,
	}
}

// TokenizePII implements the PrivacyPort.TokenizePII method
// Returns tokenized data. The tokens map should be extracted from the returned value if it's a map
func (t *PIITokenizer) TokenizePII(ctx context.Context, data any) (any, error) {
	if ctx.Err() != nil {
		return nil, ctx.Err()
	}

	tokens := make(map[string]string)
	result := t.tokenizeValue(ctx, data, tokens)

	// If result is a map, embed the tokens for recovery
	if resultMap, ok := result.(map[string]any); ok {
		// Store tokens in a special key for later use
		resultMap["__pii_tokens__"] = tokens
		return resultMap, nil
	}

	// For non-map results, return as-is (tokens will need to be managed separately)
	// In a production system, you might return a wrapper struct
	return result, nil
}

// DetokenizePII implements the PrivacyPort.DetokenizePII method
// Note: The PrivacyPort interface requires map[string]string, but our implementation returns (any, map[string]string, error)
// We need to add a wrapper method
func (t *PIITokenizer) DetokenizePII(ctx context.Context, data any, tokens map[string]string) (any, error) {
	if ctx.Err() != nil {
		return nil, ctx.Err()
	}

	return t.detokenizeValue(ctx, data, tokens), nil
}

// tokenizeValue recursively tokenizes PII in the given value
func (t *PIITokenizer) tokenizeValue(ctx context.Context, value any, tokens map[string]string) any {
	if ctx.Err() != nil {
		return value
	}

	v := reflect.ValueOf(value)
	switch v.Kind() {
	case reflect.String:
		return t.tokenizeString(ctx, v.String(), tokens)
	case reflect.Map:
		return t.tokenizeMap(ctx, value.(map[string]any), tokens)
	case reflect.Slice, reflect.Array:
		return t.tokenizeArray(ctx, value.([]any), tokens)
	default:
		return value
	}
}

// tokenizeString tokenizes PII in a string value
func (t *PIITokenizer) tokenizeString(ctx context.Context, s string, tokens map[string]string) string {
	if ctx.Err() != nil {
		return s
	}

	// Detect PII in the string
	detections, err := t.detector.DetectPII(ctx, s)
	if err != nil || len(detections) == 0 {
		return s
	}

	// Sort detections by start position (reverse order to avoid offset issues)
	sortedDetections := make([]port.PIIDetectionResult, len(detections))
	copy(sortedDetections, detections)

	for i := 0; i < len(sortedDetections)-1; i++ {
		for j := i + 1; j < len(sortedDetections); j++ {
			if sortedDetections[i].StartIdx > sortedDetections[j].StartIdx {
				sortedDetections[i], sortedDetections[j] = sortedDetections[j], sortedDetections[i]
			}
		}
	}

	// Apply tokenization in reverse order
	result := s
	for i := len(sortedDetections) - 1; i >= 0; i-- {
		detection := sortedDetections[i]
		token := t.generateToken(detection.Value, tokens)
		result = result[:detection.StartIdx] + token + result[detection.EndIdx:]
	}

	return result
}

// tokenizeMap tokenizes PII in a map
func (t *PIITokenizer) tokenizeMap(ctx context.Context, data map[string]any, tokens map[string]string) map[string]any {
	if ctx.Err() != nil {
		return data
	}

	result := make(map[string]any)
	for key, value := range data {
		result[key] = t.tokenizeValue(ctx, value, tokens)
	}
	return result
}

// tokenizeArray tokenizes PII in a slice
func (t *PIITokenizer) tokenizeArray(ctx context.Context, data []any, tokens map[string]string) []any {
	if ctx.Err() != nil {
		return data
	}

	result := make([]any, len(data))
	for i, value := range data {
		result[i] = t.tokenizeValue(ctx, value, tokens)
	}
	return result
}

// generateToken generates a consistent token for a PII value using AES encryption
func (t *PIITokenizer) generateToken(value string, tokens map[string]string) string {
	// Check if we already have a token for this value
	if token, exists := tokens[value]; exists {
		return token
	}

	// Generate token using AES encryption
	token := t.encrypt(value)
	tokens[value] = token
	return token
}

// encrypt encrypts a string using AES-256-GCM with deterministic nonce
func (t *PIITokenizer) encrypt(plaintext string) string {
	// Create cipher
	block, err := aes.NewCipher(t.encKey[:])
	if err != nil {
		return "TOKEN_ERROR"
	}

	// Create GCM mode
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "TOKEN_ERROR"
	}

	// Create deterministic nonce from plaintext hash
	// This ensures same input = same token, which is important for tokenization consistency
	hash := sha256.Sum256([]byte(plaintext))
	nonce := hash[:gcm.NonceSize()] // Take first 12 bytes for GCM

	// Encrypt
	ciphertext := gcm.Seal(nonce, nonce, []byte(plaintext), nil)

	// Return hex-encoded token with format: TOKEN_<hex>
	return "TOKEN_" + hex.EncodeToString(ciphertext)
}

// decrypt decrypts a token using AES-256-GCM
func (t *PIITokenizer) decrypt(token string) (string, error) {
	// Remove TOKEN_ prefix
	if !strings.HasPrefix(token, "TOKEN_") {
		return "", fmt.Errorf("invalid token format")
	}

	hexData := token[6:] // Remove "TOKEN_"

	// Decode hex
	ciphertext, err := hex.DecodeString(hexData)
	if err != nil {
		return "", fmt.Errorf("failed to decode token: %w", err)
	}

	// Create cipher
	block, err := aes.NewCipher(t.encKey[:])
	if err != nil {
		return "", fmt.Errorf("failed to create cipher: %w", err)
	}

	// Create GCM mode
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", fmt.Errorf("failed to create GCM: %w", err)
	}

	// Extract nonce and ciphertext
	nonceSize := gcm.NonceSize()
	if len(ciphertext) < nonceSize {
		return "", fmt.Errorf("ciphertext too short")
	}

	nonce, ciphertext := ciphertext[:nonceSize], ciphertext[nonceSize:]

	// Decrypt
	plaintext, err := gcm.Open(nil, nonce, ciphertext, nil)
	if err != nil {
		return "", fmt.Errorf("decryption failed: %w", err)
	}

	return string(plaintext), nil
}

// TokenizeValue tokenizes a single PII value and returns its token
func (t *PIITokenizer) TokenizeValue(ctx context.Context, value string) (string, error) {
	if ctx.Err() != nil {
		return "", ctx.Err()
	}

	tokens := make(map[string]string)
	return t.generateToken(value, tokens), nil
}

// DetokenizeValue detokenizes a single token back to its original value
func (t *PIITokenizer) DetokenizeValue(ctx context.Context, token string) (string, error) {
	if ctx.Err() != nil {
		return "", ctx.Err()
	}

	return t.decrypt(token)
}

// detokenizeValue recursively detokenizes values
func (t *PIITokenizer) detokenizeValue(ctx context.Context, value any, tokens map[string]string) any {
	if ctx.Err() != nil {
		return value
	}

	v := reflect.ValueOf(value)
	switch v.Kind() {
	case reflect.String:
		return t.detokenizeString(ctx, v.String(), tokens)
	case reflect.Map:
		return t.detokenizeMap(ctx, value.(map[string]any), tokens)
	case reflect.Slice, reflect.Array:
		return t.detokenizeArray(ctx, value.([]any), tokens)
	default:
		return value
	}
}

// detokenizeString detokenizes a string value
func (t *PIITokenizer) detokenizeString(ctx context.Context, s string, tokens map[string]string) string {
	if ctx.Err() != nil {
		return s
	}

	result := s

	// Replace all tokens with their original values
	for original, token := range tokens {
		result = strings.ReplaceAll(result, token, original)
	}

	return result
}

// detokenizeMap detokenizes a map
func (t *PIITokenizer) detokenizeMap(ctx context.Context, data map[string]any, tokens map[string]string) map[string]any {
	if ctx.Err() != nil {
		return data
	}

	result := make(map[string]any)
	for key, value := range data {
		result[key] = t.detokenizeValue(ctx, value, tokens)
	}
	return result
}

// detokenizeArray detokenizes an array
func (t *PIITokenizer) detokenizeArray(ctx context.Context, data []any, tokens map[string]string) []any {
	if ctx.Err() != nil {
		return data
	}

	result := make([]any, len(data))
	for i, value := range data {
		result[i] = t.detokenizeValue(ctx, value, tokens)
	}
	return result
}
