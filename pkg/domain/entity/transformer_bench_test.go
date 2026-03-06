package entity

import (
	"fmt"
	"testing"
)

func BenchmarkUpperCaseTransformer(b *testing.B) {
	t := NewUpperCaseTransformer()
	ctx := NewTransformContext()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = t.Transform(ctx, "hello world this is a benchmark test string")
	}
}

func BenchmarkLowerCaseTransformer(b *testing.B) {
	t := NewLowerCaseTransformer()
	ctx := NewTransformContext()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = t.Transform(ctx, "HELLO WORLD THIS IS A BENCHMARK TEST STRING")
	}
}

func BenchmarkTrimTransformer(b *testing.B) {
	t := NewTrimTransformer()
	ctx := NewTransformContext()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = t.Transform(ctx, "   hello world   ")
	}
}

func BenchmarkValidateEmailTransformer(b *testing.B) {
	t := NewValidateEmailTransformer()
	ctx := NewTransformContext()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = t.Transform(ctx, "user@example.com")
	}
}

func BenchmarkNormalizePhoneTransformer(b *testing.B) {
	t := NewNormalizePhoneTransformer()
	ctx := NewTransformContext()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = t.Transform(ctx, "+1 (555) 123-4567")
	}
}

func BenchmarkMaskEmailTransformer(b *testing.B) {
	t := NewMaskEmailTransformer()
	ctx := NewTransformContext()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = t.Transform(ctx, "john.doe@example.com")
	}
}

func BenchmarkFlattenTransformer(b *testing.B) {
	t := NewFlattenTransformer(".")
	ctx := NewTransformContext()
	input := map[string]any{
		"a": map[string]any{
			"b": map[string]any{
				"c": 1,
				"d": 2,
			},
			"e": 3,
		},
		"f": 4,
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = t.Transform(ctx, input)
	}
}

func BenchmarkAggregationSum(b *testing.B) {
	t := NewAggregationTransformer(AggSum)
	ctx := NewTransformContext()
	input := make([]any, 1000)
	for i := range input {
		input[i] = float64(i)
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = t.Transform(ctx, input)
	}
}

func BenchmarkChainTransformer(b *testing.B) {
	chain := NewChainTransformer(NewTrimTransformer(), NewUpperCaseTransformer())
	ctx := NewTransformContext()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = chain.Transform(ctx, "  hello world  ")
	}
}

func BenchmarkTransformerRegistryGet(b *testing.B) {
	registry := NewTransformerRegistry()
	for i := 0; i < 50; i++ {
		registry.Register(NewUpperCaseTransformer())
	}
	// Register one we'll look up
	registry.Register(NewTrimTransformer())
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = registry.Get("trim")
	}
}

func BenchmarkTransformerRegistryRegister(b *testing.B) {
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		registry := NewTransformerRegistry()
		for j := 0; j < 50; j++ {
			_ = registry.Register(NewUpperCaseTransformer())
		}
	}
}

func BenchmarkSetValueTransformer(b *testing.B) {
	t := NewSetValueTransformer()
	ctx := NewTransformContext()
	ctx.Set("value", "high")
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = t.Transform(ctx, "old")
	}
}

func BenchmarkFieldMappingTransformer(b *testing.B) {
	mapping := map[string]string{
		"first_name": "firstName",
		"last_name":  "lastName",
		"email_addr": "email",
	}
	t := NewFieldMappingTransformer(mapping, false)
	ctx := NewTransformContext()
	input := map[string]any{
		"first_name": "Alice",
		"last_name":  "Smith",
		"email_addr": "alice@example.com",
		"age":        30,
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = t.Transform(ctx, input)
	}
}

func BenchmarkHashStringTransformer(b *testing.B) {
	t := NewHashStringTransformer()
	ctx := NewTransformContext()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = t.Transform(ctx, fmt.Sprintf("test-string-%d", i))
	}
}
