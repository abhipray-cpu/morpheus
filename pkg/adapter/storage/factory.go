// pkg/adapter/storage/factory.go
package storage

import (
	"errors"
	"fmt"

	"github.com/abhipray-cpu/morpheus/pkg/adapter/storage/file"
	"github.com/abhipray-cpu/morpheus/pkg/domain/port"
)

// StorageType represents the type of storage backend
type StorageType string

const (
	// StorageTypeFile uses file system storage
	StorageTypeFile StorageType = "file"

	// StorageTypeDatabase uses database storage (SQLite)
	StorageTypeDatabase StorageType = "database"

	// StorageTypeMemory uses in-memory storage (for testing)
	StorageTypeMemory StorageType = "memory"
)

// Config holds configuration for storage adapters
type Config struct {
	// Type specifies which storage backend to use
	Type StorageType

	// FileConfig is used when Type == StorageTypeFile
	FileConfig *FileConfig

	// DatabaseConfig is used when Type == StorageTypeDatabase
	DatabaseConfig *DatabaseConfig
}

// FileConfig holds file storage configuration
type FileConfig struct {
	// BaseDir is the root directory for file storage
	BaseDir string
}

// DatabaseConfig holds database storage configuration
type DatabaseConfig struct {
	// Driver specifies the database driver (postgres, mysql, sqlite)
	Driver string

	// DSN is the data source name (connection string)
	DSN string

	// MaxConnections is the maximum number of database connections
	MaxConnections int

	// MaxIdleConnections is the maximum number of idle connections
	MaxIdleConnections int
}

// NewStorage creates a new storage adapter based on configuration.
// This is the factory method that implements the hexagonal architecture pattern.
//
// Architecture Note:
// This factory is part of the adapter layer and creates SECONDARY ADAPTERS
// that implement the StoragePort interface. The domain layer depends ONLY on
// the port interface, never on concrete implementations.
//
// Example:
//
//	config := &storage.Config{
//	    Type: storage.StorageTypeFile,
//	    FileConfig: &storage.FileConfig{
//	        BaseDir: "/var/lib/morpheus/storage",
//	    },
//	}
//
//	storage, err := storage.NewStorage(config)
//	if err != nil {
//	    log.Fatal(err)
//	}
//
//	// Use storage via port.StoragePort interface
//	err = storage.Save(ctx, "key", data)
func NewStorage(config *Config) (port.StoragePort, error) {
	if config == nil {
		return nil, errors.New("config cannot be nil")
	}

	switch config.Type {
	case StorageTypeFile:
		return newFileStorage(config.FileConfig)

	case StorageTypeDatabase:
		return nil, errors.New("database storage not yet implemented (Phase 3)")

	case StorageTypeMemory:
		return nil, errors.New("memory storage not yet implemented (use for testing)")

	default:
		return nil, fmt.Errorf("unknown storage type: %s", config.Type)
	}
}

// newFileStorage creates a file-based storage adapter
func newFileStorage(config *FileConfig) (port.StoragePort, error) {
	if config == nil {
		return nil, errors.New("file config cannot be nil")
	}

	if config.BaseDir == "" {
		return nil, errors.New("file storage requires baseDir")
	}

	return file.NewStorage(config.BaseDir)
}
