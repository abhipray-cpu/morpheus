// pkg/adapter/storage/file/storage.go
package file

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sync"

	"github.com/abhipray-cpu/morpheus/pkg/domain/port"
)

// Storage implements port.StoragePort using file system storage.
// It provides atomic write operations using temp file + rename pattern.
//
// Architecture: Secondary Adapter (implements domain port)
// - Depends on: domain/port.StoragePort interface (dependency inversion)
// - Used by: DLQ, Tokenizer, AuditLogger
// - Pure infrastructure concern (no business logic)
type Storage struct {
	baseDir string       // Root directory for storage
	mu      sync.RWMutex // Protects file operations
}

var (
	// ErrNotFound indicates the requested key doesn't exist
	ErrNotFound = errors.New("key not found")

	// ErrInvalidKey indicates the key is empty or contains invalid characters
	ErrInvalidKey = errors.New("invalid key")
)

// NewStorage creates a new file-based storage adapter.
// The baseDir will be created if it doesn't exist.
//
// Example:
//
//	storage, err := file.NewStorage("/var/lib/morpheus/storage")
//	if err != nil {
//	    log.Fatal(err)
//	}
//
// Architecture Note:
// This is a SECONDARY ADAPTER that implements the StoragePort interface.
// It has NO knowledge of the domain layer - it simply provides file storage.
func NewStorage(baseDir string) (*Storage, error) {
	if baseDir == "" {
		return nil, errors.New("baseDir cannot be empty")
	}

	// Create base directory if it doesn't exist
	if err := os.MkdirAll(baseDir, 0755); err != nil {
		return nil, fmt.Errorf("failed to create base directory: %w", err)
	}

	return &Storage{
		baseDir: baseDir,
	}, nil
}

// Save persists data to a file with atomic write operation.
// Uses temp file + rename pattern to ensure atomicity.
//
// Data is serialized to JSON format. The key becomes the filename.
//
// Example:
//
//	err := storage.Save(ctx, "job-123", job)
func (s *Storage) Save(ctx context.Context, key string, data any) error {
	if key == "" {
		return ErrInvalidKey
	}

	// Check context cancellation
	if err := ctx.Err(); err != nil {
		return err
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	// Serialize data to JSON
	jsonData, err := json.Marshal(data)
	if err != nil {
		return fmt.Errorf("failed to marshal data: %w", err)
	}

	// Create subdirectories if key contains path separators
	filePath := filepath.Join(s.baseDir, key)
	dir := filepath.Dir(filePath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return fmt.Errorf("failed to create directory: %w", err)
	}

	// Atomic write: temp file + rename
	// This ensures we never have partial writes
	tempFile := filePath + ".tmp"

	// Write to temp file
	if err := os.WriteFile(tempFile, jsonData, 0644); err != nil {
		return fmt.Errorf("failed to write temp file: %w", err)
	}

	// Rename temp file to final destination (atomic on most filesystems)
	if err := os.Rename(tempFile, filePath); err != nil {
		// Clean up temp file on error
		_ = os.Remove(tempFile)
		return fmt.Errorf("failed to rename temp file: %w", err)
	}

	return nil
}

// Load retrieves data from file and unmarshals it.
// Returns ErrNotFound if the key doesn't exist.
//
// Example:
//
//	var job entity.Job
//	data, err := storage.Load(ctx, "job-123")
//	if err == file.ErrNotFound {
//	    // Handle missing key
//	}
//	json.Unmarshal(data.([]byte), &job)
func (s *Storage) Load(ctx context.Context, key string) (any, error) {
	if key == "" {
		return nil, ErrInvalidKey
	}

	// Check context cancellation
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	s.mu.RLock()
	defer s.mu.RUnlock()

	filePath := filepath.Join(s.baseDir, key)

	// Read file
	data, err := os.ReadFile(filePath)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("failed to read file: %w", err)
	}

	return data, nil
}

// Delete removes the file associated with the key.
// Returns ErrNotFound if the key doesn't exist.
//
// Example:
//
//	err := storage.Delete(ctx, "job-123")
func (s *Storage) Delete(ctx context.Context, key string) error {
	if key == "" {
		return ErrInvalidKey
	}

	// Check context cancellation
	if err := ctx.Err(); err != nil {
		return err
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	filePath := filepath.Join(s.baseDir, key)

	// Remove file
	if err := os.Remove(filePath); err != nil {
		if os.IsNotExist(err) {
			return ErrNotFound
		}
		return fmt.Errorf("failed to delete file: %w", err)
	}

	return nil
}

// List returns all keys with the given prefix.
// Useful for querying stored items (e.g., all failed jobs).
//
// Example:
//
//	keys, err := storage.List(ctx, "dlq/")
//	// Returns: ["dlq/job-1", "dlq/job-2", ...]
func (s *Storage) List(ctx context.Context, prefix string) ([]string, error) {
	// Check context cancellation
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	s.mu.RLock()
	defer s.mu.RUnlock()

	var keys []string
	searchPath := filepath.Join(s.baseDir, prefix)

	// Walk the directory tree
	err := filepath.Walk(searchPath, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			// If prefix doesn't exist, return empty list
			if os.IsNotExist(err) {
				return nil
			}
			return err
		}

		// Skip directories and temp files
		if info.IsDir() || filepath.Ext(path) == ".tmp" {
			return nil
		}

		// Convert absolute path to relative key
		relPath, err := filepath.Rel(s.baseDir, path)
		if err != nil {
			return err
		}

		keys = append(keys, relPath)
		return nil
	})

	if err != nil {
		return nil, fmt.Errorf("failed to list files: %w", err)
	}

	return keys, nil
}

// Close performs any cleanup operations.
// Currently a no-op for file storage, but included for interface compatibility.
func (s *Storage) Close() error {
	return nil
}

// Verify interface implementation at compile time
var _ port.StoragePort = (*Storage)(nil)
