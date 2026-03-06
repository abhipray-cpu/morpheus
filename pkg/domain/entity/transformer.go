package entity

import (
	"sync"

	"github.com/abhipray-cpu/morpheus/pkg/domain/valueobject"
)

// Transformer defines the interface for data transformations.
// All transformers must implement this interface to be used by the framework.
//
// Transformers are pure functions that accept input, apply a transformation,
// and return the result. They must be stateless and thread-safe.
type Transformer interface {
	// Name returns the unique identifier for this transformer.
	// Examples: "UpperCase", "Trim", "ValidateEmail"
	// Should be lowercase with no spaces.
	Name() string

	// Version returns the semantic version of this transformer (e.g., "1.0.0").
	// Used for tracking changes and compatibility.
	Version() string

	// Description returns a human-readable description of what this transformer does.
	// Should explain the transformation and any side effects.
	Description() string

	// Category returns the category this transformer belongs to.
	// Examples: "string", "numeric", "datetime", "validation", "normalization", "privacy"
	Category() string

	// Transform applies the transformation to the input using the provided context.
	// The context can be used to store intermediate values or configuration.
	// Returns the transformed output or an error if transformation fails.
	//
	// Implementation notes:
	// - Must be stateless (no instance state modifications)
	// - Must be thread-safe (safe for concurrent calls)
	// - Should handle type mismatches gracefully
	// - Can read from context but should not modify it unless necessary
	Transform(ctx *TransformContext, input any) (any, error)

	// Validate checks if the input is valid for this transformer.
	// This is called before Transform to ensure early error detection.
	// Returns nil if valid, or a ValidationError if invalid.
	//
	// Implementation notes:
	// - Should check type compatibility
	// - Should check value constraints (length, range, format, etc.)
	// - Should return descriptive ValidationError messages
	// - Should not perform actual transformation
	Validate(input any) error
}

// TransformerRegistry holds registered transformers by name.
// It is safe for concurrent use.
type TransformerRegistry struct {
	mu           sync.RWMutex
	transformers map[string]Transformer
}

// NewTransformerRegistry creates a new empty registry
func NewTransformerRegistry() *TransformerRegistry {
	return &TransformerRegistry{
		transformers: make(map[string]Transformer),
	}
}

// Register adds a transformer to the registry
func (r *TransformerRegistry) Register(transformer Transformer) error {
	if transformer == nil {
		return valueobject.NewValidationError("transformer cannot be nil")
	}
	if transformer.Name() == "" {
		return valueobject.NewValidationError("transformer name cannot be empty")
	}
	r.mu.Lock()
	r.transformers[transformer.Name()] = transformer
	r.mu.Unlock()
	return nil
}

// Get retrieves a transformer by name
func (r *TransformerRegistry) Get(name string) (Transformer, error) {
	r.mu.RLock()
	transformer, exists := r.transformers[name]
	r.mu.RUnlock()
	if !exists {
		return nil, valueobject.NewValidationError("transformer not found: " + name)
	}
	return transformer, nil
}

// GetByCategory returns all transformers in a given category
func (r *TransformerRegistry) GetByCategory(category string) []Transformer {
	r.mu.RLock()
	defer r.mu.RUnlock()
	var result []Transformer
	for _, t := range r.transformers {
		if t.Category() == category {
			result = append(result, t)
		}
	}
	return result
}

// List returns all registered transformer names
func (r *TransformerRegistry) List() []string {
	r.mu.RLock()
	defer r.mu.RUnlock()
	var names []string
	for name := range r.transformers {
		names = append(names, name)
	}
	return names
}

// Count returns the number of registered transformers
func (r *TransformerRegistry) Count() int {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return len(r.transformers)
}

// Unregister removes a transformer from the registry
func (r *TransformerRegistry) Unregister(name string) {
	r.mu.Lock()
	delete(r.transformers, name)
	r.mu.Unlock()
}
