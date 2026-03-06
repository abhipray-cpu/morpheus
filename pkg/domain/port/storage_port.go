// pkg/domain/port/storage_port.go
package port

import "context"

// StoragePort defines persistent storage interface
type StoragePort interface {
	// Save persists data with key
	Save(ctx context.Context, key string, data any) error

	// Load retrieves persisted data
	Load(ctx context.Context, key string) (any, error)

	// Delete removes persisted data
	Delete(ctx context.Context, key string) error

	// List retrieves keys with prefix
	List(ctx context.Context, prefix string) ([]string, error)
}
