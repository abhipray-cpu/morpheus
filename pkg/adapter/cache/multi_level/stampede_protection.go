package multilevel

import (
	"sync"
)

// StampedeProtection implements single-flight pattern to prevent cache stampede.
// Multiple concurrent requests for the same key will result in only one fetch operation,
// with all other requesters waiting for and sharing the result.
type StampedeProtection struct {
	mu    sync.Mutex
	calls map[string]*call
}

// call represents an in-flight or completed fetch operation.
type call struct {
	wg  sync.WaitGroup
	val any
	err error
}

// NewStampedeProtection creates a new stampede protection instance.
func NewStampedeProtection() *StampedeProtection {
	return &StampedeProtection{
		calls: make(map[string]*call),
	}
}

// Do executes the function fn for the given key, ensuring that only one execution
// is in-flight for any given key at a time. Concurrent calls with the same key
// will wait for the first call to complete and share its result.
//
// This implements the single-flight pattern to prevent cache stampede.
func (sp *StampedeProtection) Do(key string, fn func() (any, error)) (any, error) {
	sp.mu.Lock()

	// Check if there's already an in-flight call for this key
	if c, ok := sp.calls[key]; ok {
		sp.mu.Unlock()
		// Wait for the in-flight call to complete
		c.wg.Wait()
		return c.val, c.err
	}

	// No in-flight call, create a new one
	c := new(call)
	c.wg.Add(1)
	sp.calls[key] = c
	sp.mu.Unlock()

	// Execute the function (outside the lock)
	c.val, c.err = fn()
	c.wg.Done()

	// Clean up the call from the map
	sp.mu.Lock()
	delete(sp.calls, key)
	sp.mu.Unlock()

	return c.val, c.err
}
