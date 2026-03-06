package e2e

import (
	"context"
	"testing"
	"time"

	"github.com/abhipray-cpu/morpheus/pkg/domain/entity"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestE2E_DataTransformation_ChainedTransformers tests chaining multiple transformers
func TestE2E_DataTransformation_ChainedTransformers(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping E2E test in short mode")
	}

	ctx := context.Background()

	// Create transformers
	trimTransformer := entity.NewTrimTransformer()
	lowercaseTransformer := entity.NewLowerCaseTransformer()
	transformCtx := entity.NewTransformContext()

	// Input data
	input := "  HELLO WORLD  "

	// Transform step by step
	step1, err := trimTransformer.Transform(transformCtx, input)
	require.NoError(t, err)

	step2, err := lowercaseTransformer.Transform(transformCtx, step1)
	require.NoError(t, err)

	// Verify result
	expected := "hello world"
	assert.Equal(t, expected, step2)

	t.Logf("✅ Chained transformation: '%s' -> '%s' -> '%s'", input, step1, step2)

	_ = ctx // Use context
}

// TestE2E_DataTransformation_Batch tests batch transformation
func TestE2E_DataTransformation_Batch(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping E2E test in short mode")
	}

	// Create transformers
	trimTransformer := entity.NewTrimTransformer()
	lowercaseTransformer := entity.NewLowerCaseTransformer()
	transformCtx := entity.NewTransformContext()

	// Batch input
	inputs := []string{
		"  FIRST  ",
		"  SECOND  ",
		"  THIRD  ",
		"  FOURTH  ",
		"  FIFTH  ",
	}

	// Transform all
	results := make([]string, len(inputs))

	start := time.Now()
	for i, input := range inputs {
		// Trim then lowercase
		trimmed, err := trimTransformer.Transform(transformCtx, input)
		require.NoError(t, err)

		lowercased, err := lowercaseTransformer.Transform(transformCtx, trimmed)
		require.NoError(t, err)

		results[i] = lowercased.(string)
	}
	duration := time.Since(start)

	// Verify all results
	expected := []string{"first", "second", "third", "fourth", "fifth"}
	assert.Equal(t, expected, results)

	t.Logf("✅ Batch transformation complete in %v", duration)
	t.Logf("  Processed %d items", len(inputs))
	t.Logf("  Throughput: %.0f items/sec", float64(len(inputs))/duration.Seconds())
}

// TestE2E_DataTransformation_ComplexData tests transformation of complex nested data
func TestE2E_DataTransformation_ComplexData(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping E2E test in short mode")
	}

	// Complex nested data
	data := map[string]any{
		"user": map[string]any{
			"name":  "  John Doe  ",
			"email": "  JOHN@EXAMPLE.COM  ",
			"age":   25,
		},
		"metadata": map[string]any{
			"source":    "  API  ",
			"timestamp": "  2026-01-31T10:00:00Z  ",
		},
	}

	// Create transformers
	trimTransformer := entity.NewTrimTransformer()
	lowercaseTransformer := entity.NewLowerCaseTransformer()
	transformCtx := entity.NewTransformContext()

	// Transform nested data
	if user, ok := data["user"].(map[string]any); ok {
		if name, exists := user["name"]; exists {
			trimmed, err := trimTransformer.Transform(transformCtx, name)
			require.NoError(t, err)
			user["name"] = trimmed
		}
		if email, exists := user["email"]; exists {
			trimmed, err := trimTransformer.Transform(transformCtx, email)
			require.NoError(t, err)
			lowercased, err := lowercaseTransformer.Transform(transformCtx, trimmed)
			require.NoError(t, err)
			user["email"] = lowercased
		}
	}

	if metadata, ok := data["metadata"].(map[string]any); ok {
		if source, exists := metadata["source"]; exists {
			trimmed, err := trimTransformer.Transform(transformCtx, source)
			require.NoError(t, err)
			metadata["source"] = trimmed
		}
	}

	// Verify transformations
	user := data["user"].(map[string]any)
	assert.Equal(t, "John Doe", user["name"])
	assert.Equal(t, "john@example.com", user["email"])

	metadata := data["metadata"].(map[string]any)
	assert.Equal(t, "API", metadata["source"])

	t.Log("✅ Complex nested data transformation complete")
}

// TestE2E_DataTransformation_ErrorHandling tests error handling in transformations
func TestE2E_DataTransformation_ErrorHandling(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping E2E test in short mode")
	}

	transformCtx := entity.NewTransformContext()

	t.Run("Invalid input type", func(t *testing.T) {
		transformer := entity.NewLowerCaseTransformer()
		_, err := transformer.Transform(transformCtx, 12345) // Wrong type
		assert.Error(t, err, "Should fail with invalid input type")
	})

	t.Run("Nil input", func(t *testing.T) {
		transformer := entity.NewLowerCaseTransformer()
		_, err := transformer.Transform(transformCtx, nil)
		assert.Error(t, err, "Should fail with nil input")
	})

	t.Run("Valid empty string", func(t *testing.T) {
		transformer := entity.NewLowerCaseTransformer()
		result, err := transformer.Transform(transformCtx, "")
		require.NoError(t, err)
		assert.Equal(t, "", result, "Empty string should transform without error")
	})

	t.Log("✅ All error scenarios handled correctly")
}

// TestE2E_DataTransformation_Performance tests transformation performance
func TestE2E_DataTransformation_Performance(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping E2E test in short mode")
	}

	// Create transformers
	trimTransformer := entity.NewTrimTransformer()
	lowercaseTransformer := entity.NewLowerCaseTransformer()
	transformCtx := entity.NewTransformContext()

	// Performance test: 10,000 transformations
	numTransforms := 10000

	start := time.Now()
	for i := 0; i < numTransforms; i++ {
		trimmed, err := trimTransformer.Transform(transformCtx, "  TEST DATA  ")
		require.NoError(t, err)

		_, err = lowercaseTransformer.Transform(transformCtx, trimmed)
		require.NoError(t, err)
	}
	duration := time.Since(start)

	throughput := float64(numTransforms) / duration.Seconds()

	// Verify performance: should handle > 10K transforms/sec
	assert.Greater(t, throughput, 10000.0, "Should handle more than 10K transforms/sec")

	t.Logf("✅ Performance test complete")
	t.Logf("  Transformations: %d", numTransforms)
	t.Logf("  Duration: %v", duration)
	t.Logf("  Throughput: %.0f transforms/sec", throughput)
	t.Logf("  Avg latency: %v", duration/time.Duration(numTransforms))
}
