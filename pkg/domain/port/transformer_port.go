// pkg/domain/port/transformer_port.go
package port

import "context"

// TransformerPort defines the interface for executing transformations on data
type TransformerPort interface {
	// Transform applies a transformation to a field value
	// Returns the transformed value or error if transformation fails
	Transform(ctx context.Context, name string, value any, params map[string]any) (any, error)

	// CanTransform checks if a transformer with the given name exists
	CanTransform(name string) bool

	// List returns all available transformer names
	List() []string
}
