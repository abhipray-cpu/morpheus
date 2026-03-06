package entity

import "sync"

// ContextPool manages a pool of reusable TransformContext instances
// Uses sync.Pool for efficient memory reuse across concurrent operations
// Reduces GC pressure by reusing cleared contexts instead of creating new ones
type ContextPool struct {
	pool sync.Pool
}

// NewContextPool creates a new context pool
func NewContextPool() *ContextPool {
	return &ContextPool{
		pool: sync.Pool{
			New: func() any {
				return NewTransformContext()
			},
		},
	}
}

// Get retrieves a context from the pool
// If the pool is empty, creates a new one via the New function
func (p *ContextPool) Get() *TransformContext {
	return p.pool.Get().(*TransformContext)
}

// Put returns a context to the pool after clearing it
// The context will be reused by subsequent Get() calls
func (p *ContextPool) Put(ctx *TransformContext) {
	ctx.Clear()
	p.pool.Put(ctx)
}
