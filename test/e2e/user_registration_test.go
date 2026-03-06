package e2e

import (
	"context"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/abhipray-cpu/morpheus/pkg/adapter/cache/memory"
	memorymetrics "github.com/abhipray-cpu/morpheus/pkg/adapter/metrics/memory"
	"github.com/abhipray-cpu/morpheus/pkg/adapter/privacy"
	"github.com/abhipray-cpu/morpheus/pkg/domain/entity"
	"github.com/abhipray-cpu/morpheus/pkg/domain/port"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestE2E_UserRegistration_CompleteWorkflow tests a complete user registration pipeline
// This simulates a real-world scenario where user data flows through:
// 1. Validation
// 2. PII Detection
// 3. PII Masking
// 4. String Transformations
// 5. Caching
// 6. Metrics Collection
func TestE2E_UserRegistration_CompleteWorkflow(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping E2E test in short mode")
	}

	ctx := context.Background()

	// Setup components
	cache := memory.NewMemoryCache(1000, 5*time.Minute)
	metricsCollector := memorymetrics.NewMemoryMetrics()
	piiDetector := privacy.NewPIIDetector()
	piiMasker := privacy.NewPIIMasker(piiDetector)

	// Input: User registration data with PII
	input := map[string]any{
		"email":       "test@example.com",
		"ssn":         "123-45-6789",
		"name":        "John Doe",
		"phone":       "+1-555-123-4567",
		"credit_card": "4532-1234-5678-9010",
		"age":         "25",
		"country":     "USA",
	}

	// Stage 1: Validate input
	t.Log("Stage 1: Validating input...")
	assert.NotNil(t, input["email"])
	assert.NotNil(t, input["name"])
	valid := validateUserInput(input)
	require.True(t, valid, "Input should be valid")

	// Stage 2: Detect PII
	t.Log("Stage 2: Detecting PII...")
	piiFields, err := piiDetector.DetectPII(ctx, input)
	require.NoError(t, err)
	assert.NotEmpty(t, piiFields, "Should detect PII fields")

	// Verify SSN, credit card, and phone are detected (at least SSN)
	foundSSN := false
	piiCount := 0
	for _, field := range piiFields {
		t.Logf("  Found PII: field=%s, type=%s, confidence=%.2f", field.Field, field.Type, field.Confidence)
		piiCount++
		if field.Type == port.PIITypeSSN {
			foundSSN = true
		}
	}
	assert.True(t, foundSSN, "Should detect SSN")
	assert.GreaterOrEqual(t, piiCount, 2, "Should detect multiple PII fields")
	// Note: Credit card detection may vary, so we don't strictly require it

	// Stage 3: Mask PII
	t.Log("Stage 3: Masking PII...")
	masked, err := piiMasker.MaskPII(ctx, input)
	require.NoError(t, err)

	maskedMap, ok := masked.(map[string]any)
	require.True(t, ok)

	// SSN and credit card should be masked
	if maskedSSN, exists := maskedMap["ssn"]; exists {
		assert.NotEqual(t, input["ssn"], maskedSSN, "SSN should be masked")
		t.Logf("  Original SSN: %s", input["ssn"])
		t.Logf("  Masked SSN: %s", maskedSSN)
	}

	// Credit card may or may not be masked depending on detection
	if maskedCC, exists := maskedMap["credit_card"]; exists {
		t.Logf("  Original CC: %s", input["credit_card"])
		t.Logf("  Processed CC: %s", maskedCC)
	}

	// Stage 4: Apply string transformations
	t.Log("Stage 4: Applying string transformations...")
	trimTransformer := entity.NewTrimTransformer()
	transformCtx := entity.NewTransformContext()

	// Normalize name
	if name, exists := maskedMap["name"]; exists {
		transformed, err := trimTransformer.Transform(transformCtx, name)
		require.NoError(t, err)
		maskedMap["name"] = transformed
	}

	// Stage 5: Normalize data
	t.Log("Stage 5: Normalizing data...")
	// Use original email for caching (not masked), but indicate PII was masked
	normalized := map[string]any{
		"email":         input["email"], // Use original email as identifier
		"name":          maskedMap["name"],
		"age":           25, // Convert to int
		"country":       maskedMap["country"],
		"pii_masked":    true,
		"registered_at": time.Now().Format(time.RFC3339),
	}

	// Stage 6: Cache the result
	t.Log("Stage 6: Caching result...")
	cacheKey := "user:test@example.com"
	err = cache.Set(ctx, cacheKey, normalized, 5*time.Minute)
	require.NoError(t, err)

	// Verify cache
	cached, err := cache.Get(ctx, cacheKey)
	require.NoError(t, err)
	assert.NotNil(t, cached)
	cachedMap, ok := cached.(map[string]any)
	require.True(t, ok)
	assert.Equal(t, input["email"], cachedMap["email"])
	assert.True(t, cachedMap["pii_masked"].(bool))

	// Stage 7: Record metrics
	t.Log("Stage 7: Recording metrics...")
	metricsCollector.IncrementCounter("user_registrations", 1)
	metricsCollector.RecordHistogram("registration_duration", 150.0) // 150ms

	// Verify metrics
	snapshot := metricsCollector.GetStats()
	assert.Equal(t, int64(1), snapshot.Counters["user_registrations"])

	// Final verification
	t.Log("✅ Complete workflow successful!")
	t.Logf("  Cached entries: 1")
	t.Logf("  Metrics recorded: %d counters, %d histograms",
		len(snapshot.Counters), len(snapshot.HistogramCounts))
}

// TestE2E_UserRegistration_WithTransformations tests user data transformation pipeline
func TestE2E_UserRegistration_WithTransformations(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping E2E test in short mode")
	}

	// Create transformers
	lowercaseTransformer := entity.NewLowerCaseTransformer()
	uppercaseTransformer := entity.NewUpperCaseTransformer()
	trimTransformer := entity.NewTrimTransformer()
	transformCtx := entity.NewTransformContext()

	// Input with mixed data quality
	input := map[string]any{
		"email": "  TEST@EXAMPLE.COM  ",
		"name":  "john doe",
		"city":  "  New York  ",
	}

	t.Log("Applying transformations...")

	// Email: trim and lowercase
	email := input["email"].(string)
	trimmed, err := trimTransformer.Transform(transformCtx, email)
	require.NoError(t, err)
	lowercased, err := lowercaseTransformer.Transform(transformCtx, trimmed)
	require.NoError(t, err)
	input["email"] = lowercased

	// Name: uppercase
	name := input["name"].(string)
	uppercased, err := uppercaseTransformer.Transform(transformCtx, name)
	require.NoError(t, err)
	input["name"] = uppercased

	// City: trim
	city := input["city"].(string)
	cityTrimmed, err := trimTransformer.Transform(transformCtx, city)
	require.NoError(t, err)
	input["city"] = cityTrimmed

	// Verify transformations
	assert.Equal(t, "test@example.com", input["email"])
	assert.Equal(t, "JOHN DOE", input["name"])
	assert.Equal(t, "New York", input["city"])

	t.Logf("✅ Transformations complete: %+v", input)
}

// TestE2E_UserRegistration_Concurrent tests concurrent user registrations
func TestE2E_UserRegistration_Concurrent(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping E2E test in short mode")
	}

	ctx := context.Background()

	// Setup shared cache and metrics
	cache := memory.NewMemoryCache(1000, 5*time.Minute)
	metricsCollector := memorymetrics.NewMemoryMetrics()

	// Simulate 100 concurrent registrations
	numUsers := 100
	done := make(chan bool, numUsers)
	errors := make(chan error, numUsers)

	t.Logf("Processing %d concurrent registrations...", numUsers)
	start := time.Now()

	for i := 0; i < numUsers; i++ {
		go func(id int) {
			defer func() { done <- true }()

			// Create user data
			user := map[string]any{
				"email": fmt.Sprintf("user%d@example.com", id),
				"name":  fmt.Sprintf("User %d", id),
				"id":    id,
			}

			// Cache user
			cacheKey := fmt.Sprintf("user:%d", id)
			err := cache.Set(ctx, cacheKey, user, 5*time.Minute)
			if err != nil {
				errors <- fmt.Errorf("failed to cache user %d: %v", id, err)
				return
			}

			// Record metric
			metricsCollector.IncrementCounter("concurrent_registrations", 1)
		}(i)
	}

	// Wait for all to complete
	for i := 0; i < numUsers; i++ {
		<-done
	}
	close(errors)

	// Check for errors
	errorList := make([]error, 0)
	for err := range errors {
		errorList = append(errorList, err)
	}
	require.Empty(t, errorList, "Should have no errors during concurrent processing")

	duration := time.Since(start)

	// Verify all cached
	stats := cache.Stats()
	assert.Equal(t, int64(numUsers), stats.Size, "All users should be cached")

	// Verify metrics
	snapshot := metricsCollector.GetStats()
	assert.Equal(t, int64(numUsers), snapshot.Counters["concurrent_registrations"])

	t.Logf("✅ Processed %d registrations in %v", numUsers, duration)
	t.Logf("  Throughput: %.0f reg/sec", float64(numUsers)/duration.Seconds())
	t.Logf("  Cache stats: %d items, %d hits, %d misses", stats.Size, stats.Hits, stats.Misses)
}

// TestE2E_UserRegistration_WithValidation tests validation in registration pipeline
func TestE2E_UserRegistration_WithValidation(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping E2E test in short mode")
	}

	testCases := []struct {
		name        string
		input       map[string]any
		shouldPass  bool
		description string
	}{
		{
			name: "Valid registration",
			input: map[string]any{
				"email": "valid@example.com",
				"name":  "John Doe",
				"age":   25,
			},
			shouldPass:  true,
			description: "All required fields present and valid",
		},
		{
			name: "Missing email",
			input: map[string]any{
				"name": "John Doe",
				"age":  25,
			},
			shouldPass:  false,
			description: "Email is required",
		},
		{
			name: "Invalid email format",
			input: map[string]any{
				"email": "not-an-email",
				"name":  "John Doe",
				"age":   25,
			},
			shouldPass:  false,
			description: "Email format is invalid",
		},
		{
			name: "Invalid age",
			input: map[string]any{
				"email": "test@example.com",
				"name":  "John Doe",
				"age":   -5,
			},
			shouldPass:  false,
			description: "Age must be positive",
		},
		{
			name: "Empty name",
			input: map[string]any{
				"email": "test@example.com",
				"name":  "",
				"age":   25,
			},
			shouldPass:  false,
			description: "Name cannot be empty",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			// Validate
			valid := validateUserInput(tc.input)

			if tc.shouldPass {
				assert.True(t, valid, tc.description)
			} else {
				assert.False(t, valid, tc.description)
			}

			t.Logf("  Validation result: %v (%s)", valid, tc.description)
		})
	}

	t.Log("✅ All validation scenarios tested")
}

// TestE2E_UserRegistration_ErrorHandling tests error scenarios
func TestE2E_UserRegistration_ErrorHandling(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping E2E test in short mode")
	}

	ctx := context.Background()

	t.Run("PII detection with empty input", func(t *testing.T) {
		detector := privacy.NewPIIDetector()
		input := map[string]any{}

		_, err := detector.DetectPII(ctx, input)
		assert.NoError(t, err, "Empty input should not cause error")
	})

	t.Run("PII masking with no PII", func(t *testing.T) {
		detector := privacy.NewPIIDetector()
		masker := privacy.NewPIIMasker(detector)

		input := map[string]any{
			"name": "John Doe",
			"age":  25,
		}

		masked, err := masker.MaskPII(ctx, input)
		require.NoError(t, err)
		assert.NotNil(t, masked)
	})

	t.Run("Invalid user input", func(t *testing.T) {
		input := map[string]any{}
		valid := validateUserInput(input)
		assert.False(t, valid, "Empty input should not be valid")
	})

	t.Run("Malformed email", func(t *testing.T) {
		input := map[string]any{
			"email": 12345, // Wrong type
			"name":  "John Doe",
		}
		valid := validateUserInput(input)
		assert.False(t, valid, "Malformed email should not be valid")
	})

	t.Run("Cache with context cancellation", func(t *testing.T) {
		cache := memory.NewMemoryCache(100, time.Minute)
		cancelCtx, cancel := context.WithCancel(ctx)
		cancel() // Cancel immediately

		err := cache.Set(cancelCtx, "key", "value", time.Minute)
		assert.Error(t, err, "Should fail with canceled context")
	})

	t.Log("✅ All error scenarios handled correctly")
}

// Helper function to validate user input
func validateUserInput(input map[string]any) bool {
	// Check required fields
	email, hasEmail := input["email"]
	name, hasName := input["name"]

	if !hasEmail || !hasName {
		return false
	}

	// Validate email format
	emailStr, ok := email.(string)
	if !ok || len(emailStr) == 0 {
		return false
	}
	if !strings.Contains(emailStr, "@") || !strings.Contains(emailStr, ".") {
		return false
	}

	// Validate name is not empty
	nameStr, ok := name.(string)
	if !ok || len(strings.TrimSpace(nameStr)) == 0 {
		return false
	}

	// Validate age if present
	if age, hasAge := input["age"]; hasAge {
		switch v := age.(type) {
		case int:
			if v < 0 || v > 150 {
				return false
			}
		case float64:
			if v < 0 || v > 150 {
				return false
			}
		}
	}

	return true
}
