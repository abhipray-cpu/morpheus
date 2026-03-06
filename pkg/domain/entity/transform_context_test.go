package entity

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestTransformContext_NewContext_InitializesEmpty(t *testing.T) {
	ctx := NewTransformContext()
	assert.NotNil(t, ctx)
	assert.Equal(t, 0, ctx.Size())
}

func TestTransformContext_Set_AddsValue(t *testing.T) {
	ctx := NewTransformContext()
	ctx.Set("key", "value")

	value, exists := ctx.Get("key")
	assert.True(t, exists)
	assert.Equal(t, "value", value)
}

func TestTransformContext_Set_UpdatesExistingValue(t *testing.T) {
	ctx := NewTransformContext()
	ctx.Set("key", "value1")
	ctx.Set("key", "value2")

	value, exists := ctx.Get("key")
	assert.True(t, exists)
	assert.Equal(t, "value2", value)
}

func TestTransformContext_Get_ReturnsFalseForMissingKey(t *testing.T) {
	ctx := NewTransformContext()
	_, exists := ctx.Get("nonexistent")
	assert.False(t, exists)
}

func TestTransformContext_WithValue_CreatesNewContext(t *testing.T) {
	// Create original context
	original := NewTransformContext()
	original.Set("key1", "value1")

	// Create new context with additional value (immutable-style)
	modified := original.WithValue("key2", "value2")

	// Original should be unchanged
	_, exists := original.Get("key2")
	assert.False(t, exists)

	// Modified should have both values
	value1, _ := modified.Get("key1")
	value2, _ := modified.Get("key2")
	assert.Equal(t, "value1", value1)
	assert.Equal(t, "value2", value2)
}

func TestTransformContext_WithValue_OverwritesExistingKey(t *testing.T) {
	original := NewTransformContext()
	original.Set("key1", "value1")

	// Overwrite with WithValue
	modified := original.WithValue("key1", "newvalue1")

	// Original unchanged
	val1, _ := original.Get("key1")
	assert.Equal(t, "value1", val1)

	// Modified has new value
	val2, _ := modified.Get("key1")
	assert.Equal(t, "newvalue1", val2)
}

func TestTransformContext_Clear_ResetsAllValues(t *testing.T) {
	ctx := NewTransformContext()
	ctx.Set("key1", "value1")
	ctx.Set("key2", "value2")

	ctx.Clear()

	assert.Equal(t, 0, ctx.Size())
	_, exists1 := ctx.Get("key1")
	_, exists2 := ctx.Get("key2")
	assert.False(t, exists1)
	assert.False(t, exists2)
}

func TestTransformContext_Size_ReturnsCorrectCount(t *testing.T) {
	ctx := NewTransformContext()
	assert.Equal(t, 0, ctx.Size())

	ctx.Set("key1", "value1")
	assert.Equal(t, 1, ctx.Size())

	ctx.Set("key2", "value2")
	assert.Equal(t, 2, ctx.Size())

	ctx.Clear()
	assert.Equal(t, 0, ctx.Size())
}

func TestTransformContext_MultipleValues_StoresAllCorrectly(t *testing.T) {
	ctx := NewTransformContext()

	// Set multiple values
	ctx.Set("name", "John")
	ctx.Set("age", 30)
	ctx.Set("active", true)

	// Verify all values
	name, _ := ctx.Get("name")
	age, _ := ctx.Get("age")
	active, _ := ctx.Get("active")

	assert.Equal(t, "John", name)
	assert.Equal(t, 30, age)
	assert.Equal(t, true, active)
	assert.Equal(t, 3, ctx.Size())
}

func TestTransformContext_WithValue_ChainMultipleTimes(t *testing.T) {
	ctx1 := NewTransformContext()
	ctx1.Set("key1", "value1")

	ctx2 := ctx1.WithValue("key2", "value2")
	ctx3 := ctx2.WithValue("key3", "value3")

	// Verify all contexts
	assert.Equal(t, 1, ctx1.Size())
	assert.Equal(t, 2, ctx2.Size())
	assert.Equal(t, 3, ctx3.Size())

	// Verify values
	v1, _ := ctx3.Get("key1")
	v2, _ := ctx3.Get("key2")
	v3, _ := ctx3.Get("key3")
	assert.Equal(t, "value1", v1)
	assert.Equal(t, "value2", v2)
	assert.Equal(t, "value3", v3)
}

// Race condition tests - important for concurrent access
func TestTransformContext_ConcurrentReads_NoRaceCondition(t *testing.T) {
	ctx := NewTransformContext()
	ctx.Set("key", "value")

	done := make(chan bool, 10)
	for i := 0; i < 10; i++ {
		go func() {
			_, _ = ctx.Get("key")
			done <- true
		}()
	}

	for i := 0; i < 10; i++ {
		<-done
	}
}

func TestTransformContext_ConcurrentWriteRead_NoRaceCondition(t *testing.T) {
	ctx := NewTransformContext()

	done := make(chan bool, 20)

	// 10 writers
	for i := 0; i < 10; i++ {
		go func(index int) {
			ctx.Set("key", index)
			done <- true
		}(i)
	}

	// 10 readers
	for i := 0; i < 10; i++ {
		go func() {
			_, _ = ctx.Get("key")
			done <- true
		}()
	}

	for i := 0; i < 20; i++ {
		<-done
	}
}
