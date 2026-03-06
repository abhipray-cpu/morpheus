package entity

import "sync"

// TransformContext holds transformation state with Copy-on-Write optimization
// It is thread-safe and provides a way to create new contexts with additional values
// without modifying the original context.
type TransformContext struct {
	data map[string]any
	mu   sync.RWMutex
}

// NewTransformContext creates a new empty context
func NewTransformContext() *TransformContext {
	return &TransformContext{
		data: make(map[string]any),
	}
}

// Set adds or updates a value in the context
func (c *TransformContext) Set(key string, value any) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.data[key] = value
}

// Get retrieves a value from the context
// Returns the value and a boolean indicating if the key exists
func (c *TransformContext) Get(key string) (any, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	value, exists := c.data[key]
	return value, exists
}

// WithValue creates a new context with an additional value (Copy-on-Write pattern)
// The original context is not modified
func (c *TransformContext) WithValue(key string, value any) *TransformContext {
	c.mu.RLock()
	defer c.mu.RUnlock()

	// Create new context
	newCtx := &TransformContext{
		data: make(map[string]any, len(c.data)+1),
	}

	// Copy existing data
	for k, v := range c.data {
		newCtx.data[k] = v
	}

	// Add or overwrite new value
	newCtx.data[key] = value

	return newCtx
}

// Clear resets the context by removing all values
func (c *TransformContext) Clear() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.data = make(map[string]any)
}

// Size returns the number of entries in the context
func (c *TransformContext) Size() int {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return len(c.data)
}
