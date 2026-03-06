package entity

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestContextPool_Get_ReturnsContext(t *testing.T) {
	pool := NewContextPool()
	ctx := pool.Get()

	assert.NotNil(t, ctx)
	assert.Equal(t, 0, ctx.Size())
}

func TestContextPool_Get_MultipleReturns(t *testing.T) {
	pool := NewContextPool()

	ctx1 := pool.Get()
	ctx2 := pool.Get()

	assert.NotNil(t, ctx1)
	assert.NotNil(t, ctx2)
}

func TestContextPool_Put_ReusesContext(t *testing.T) {
	pool := NewContextPool()

	// Get first context
	ctx1 := pool.Get()
	ctx1.Set("test", "value")
	assert.Equal(t, 1, ctx1.Size())

	// Return to pool
	pool.Put(ctx1)

	// Get again - should be same instance but cleared
	ctx2 := pool.Get()

	// Should be cleared
	assert.Equal(t, 0, ctx2.Size())
}

func TestContextPool_Put_ClearsData(t *testing.T) {
	pool := NewContextPool()

	ctx := pool.Get()
	ctx.Set("key1", "value1")
	ctx.Set("key2", "value2")
	ctx.Set("key3", "value3")
	assert.Equal(t, 3, ctx.Size())

	// Put back in pool
	pool.Put(ctx)

	// Get from pool - should be empty
	recycled := pool.Get()
	assert.Equal(t, 0, recycled.Size())
}

func TestContextPool_MultipleGetPutCycles(t *testing.T) {
	pool := NewContextPool()

	for cycle := 0; cycle < 5; cycle++ {
		ctx := pool.Get()
		ctx.Set("cycle", cycle)
		assert.Equal(t, 1, ctx.Size())

		pool.Put(ctx)
	}

	// Final get should be empty
	final := pool.Get()
	assert.Equal(t, 0, final.Size())
}

func TestContextPool_ConcurrentGetPut_NoRaceCondition(t *testing.T) {
	pool := NewContextPool()
	done := make(chan bool, 50)

	// 50 concurrent operations
	for i := 0; i < 50; i++ {
		go func(index int) {
			ctx := pool.Get()
			ctx.Set("index", index)

			// Simulate some work
			_ = ctx.Size()

			pool.Put(ctx)
			done <- true
		}(i)
	}

	// Wait for all goroutines
	for i := 0; i < 50; i++ {
		<-done
	}
}

// Benchmarks for allocations comparison
func BenchmarkContextPool_WithPooling(b *testing.B) {
	pool := NewContextPool()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		ctx := pool.Get()
		ctx.Set("key", "value")
		ctx.Set("key2", "value2")
		pool.Put(ctx)
	}
}

func BenchmarkContextPool_WithoutPooling(b *testing.B) {
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		ctx := NewTransformContext()
		ctx.Set("key", "value")
		ctx.Set("key2", "value2")
		// No pooling - let GC handle it
	}
}
