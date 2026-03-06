// pkg/domain/streaming/stream.go
package streaming

import (
	"context"
	"io"
)

// Token represents a single parsed token from a stream
type Token interface {
	// Type returns the token type (object, array, string, number, etc)
	Type() string

	// Value returns the token value
	Value() any

	// Path returns the JSON path to this token (e.g., "user.name")
	Path() string

	// Size returns the approximate memory size in bytes
	Size() int64
}

// Parser transforms a stream into tokens
type Parser interface {
	// Parse reads from reader and yields tokens through callback
	// Returns error if parsing fails
	Parse(ctx context.Context, reader io.Reader, handler TokenHandler) error

	// Format returns the format name (json, xml, csv)
	Format() string
}

// TokenHandler is called for each token during parsing
type TokenHandler func(token Token) error

// MemoryStats tracks memory usage during streaming
type MemoryStats struct {
	BytesRead       int64
	TokensProcessed int64
	PeakMemory      int64
	MaxTokenSize    int64
}

// StreamProcessor handles high-level stream operations
type StreamProcessor interface {
	// ProcessStream reads stream and applies transformers to each token
	ProcessStream(ctx context.Context, reader io.Reader, transformers []any) (any, error)

	// GetStats returns memory statistics
	GetStats() MemoryStats
}
