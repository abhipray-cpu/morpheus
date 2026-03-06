// pkg/adapter/storage/database/storage.go
package database

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"sync"

	"github.com/abhipray-cpu/morpheus/pkg/domain/port"
)

// Architecture: Secondary Adapter (implements domain port)
// - Implements port.StoragePort for database persistence
// - No business logic, pure infrastructure concerns
// - Thread-safe with connection pooling via database/sql
// - Uses parameterized queries for SQL injection prevention

var (
	// ErrNotFound indicates key was not found
	ErrNotFound = errors.New("key not found")
	// ErrInvalidKey indicates empty or malformed key
	ErrInvalidKey = errors.New("invalid key")
	// ErrConnection indicates database connection failure
	ErrConnection = errors.New("database connection error")
)

// Storage provides database-backed persistence
type Storage struct {
	db        *sql.DB
	tableName string
	mu        sync.RWMutex
}

// Config holds database configuration
type Config struct {
	// DriverName is the database driver (e.g., "postgres", "mysql", "sqlite3")
	DriverName string
	// DSN is the data source name / connection string
	DSN string
	// TableName is the name of the storage table (default: "morpheus_storage")
	TableName string
	// MaxOpenConns is max open connections (default: 25)
	MaxOpenConns int
	// MaxIdleConns is max idle connections (default: 5)
	MaxIdleConns int
}

// NewStorage creates a new database storage adapter
func NewStorage(cfg Config) (*Storage, error) {
	if cfg.DriverName == "" {
		return nil, fmt.Errorf("%w: driver name is required", ErrConnection)
	}
	if cfg.DSN == "" {
		return nil, fmt.Errorf("%w: DSN is required", ErrConnection)
	}

	// Set defaults
	if cfg.TableName == "" {
		cfg.TableName = "morpheus_storage"
	}
	if cfg.MaxOpenConns == 0 {
		cfg.MaxOpenConns = 25
	}
	if cfg.MaxIdleConns == 0 {
		cfg.MaxIdleConns = 5
	}

	// Open database connection
	db, err := sql.Open(cfg.DriverName, cfg.DSN)
	if err != nil {
		return nil, fmt.Errorf("%w: failed to open database: %v", ErrConnection, err)
	}

	// Configure connection pool
	db.SetMaxOpenConns(cfg.MaxOpenConns)
	db.SetMaxIdleConns(cfg.MaxIdleConns)

	// Verify connection
	if err := db.PingContext(context.Background()); err != nil {
		if err := db.Close(); err != nil {
			_ = err
		}
		return nil, fmt.Errorf("%w: failed to ping database: %v", ErrConnection, err)
	}

	storage := &Storage{
		db:        db,
		tableName: cfg.TableName,
	}

	// Create table if not exists
	if err := storage.createTable(); err != nil {
		if err := db.Close(); err != nil {
			_ = err
		}
		return nil, fmt.Errorf("failed to create table: %w", err)
	}

	return storage, nil
}

// createTable creates the storage table if it doesn't exist
func (s *Storage) createTable() error {
	// Note: This uses generic SQL that works with most databases
	// For production, consider using proper migrations
	query := fmt.Sprintf(`
		CREATE TABLE IF NOT EXISTS %s (
			key TEXT PRIMARY KEY,
			data BLOB NOT NULL,
			created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
			updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
		)
	`, s.tableName)

	_, err := s.db.Exec(query)
	if err != nil {
		return fmt.Errorf("failed to create table: %w", err)
	}

	// Create index on key prefix for efficient List operations
	indexQuery := fmt.Sprintf(`
		CREATE INDEX IF NOT EXISTS idx_%s_key_prefix 
		ON %s (key)
	`, s.tableName, s.tableName)

	_, err = s.db.Exec(indexQuery)
	if err != nil {
		return fmt.Errorf("failed to create index: %w", err)
	}

	return nil
}

// Save persists data with the given key
func (s *Storage) Save(ctx context.Context, key string, data any) error {
	if key == "" {
		return ErrInvalidKey
	}

	// Check context cancellation
	if err := ctx.Err(); err != nil {
		return err
	}

	// Marshal data to JSON
	jsonData, err := json.Marshal(data)
	if err != nil {
		return fmt.Errorf("failed to marshal data: %w", err)
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	// Use REPLACE or INSERT ... ON CONFLICT for upsert behavior
	// This is SQLite syntax; adjust for other databases if needed
	query := fmt.Sprintf(`
		INSERT INTO %s (key, data, updated_at) 
		VALUES (?, ?, CURRENT_TIMESTAMP)
		ON CONFLICT(key) DO UPDATE SET 
			data = excluded.data,
			updated_at = CURRENT_TIMESTAMP
	`, s.tableName)

	_, err = s.db.ExecContext(ctx, query, key, jsonData)
	if err != nil {
		return fmt.Errorf("failed to save data: %w", err)
	}

	return nil
}

// Load retrieves data for the given key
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

	query := fmt.Sprintf(`SELECT data FROM %s WHERE key = ?`, s.tableName)

	var jsonData []byte
	err := s.db.QueryRowContext(ctx, query, key).Scan(&jsonData)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("failed to load data: %w", err)
	}

	return jsonData, nil
}

// Delete removes data for the given key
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

	query := fmt.Sprintf(`DELETE FROM %s WHERE key = ?`, s.tableName)

	result, err := s.db.ExecContext(ctx, query, key)
	if err != nil {
		return fmt.Errorf("failed to delete data: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rowsAffected == 0 {
		return ErrNotFound
	}

	return nil
}

// List retrieves all keys with the given prefix
func (s *Storage) List(ctx context.Context, prefix string) ([]string, error) {
	// Check context cancellation
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	s.mu.RLock()
	defer s.mu.RUnlock()

	var query string
	var rows *sql.Rows
	var err error

	if prefix == "" {
		// List all keys
		query = fmt.Sprintf(`SELECT key FROM %s ORDER BY key`, s.tableName)
		rows, err = s.db.QueryContext(ctx, query)
	} else {
		// List keys with prefix using LIKE
		query = fmt.Sprintf(`SELECT key FROM %s WHERE key LIKE ? ORDER BY key`, s.tableName)
		rows, err = s.db.QueryContext(ctx, query, prefix+"%")
	}

	if err != nil {
		return nil, fmt.Errorf("failed to list keys: %w", err)
	}
	defer func() {
		if err := rows.Close(); err != nil {
			_ = err
		}
	}()

	var keys []string
	for rows.Next() {
		var key string
		if err := rows.Scan(&key); err != nil {
			return nil, fmt.Errorf("failed to scan key: %w", err)
		}
		keys = append(keys, key)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating rows: %w", err)
	}

	return keys, nil
}

// Close closes the database connection
func (s *Storage) Close() error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.db != nil {
		return s.db.Close()
	}
	return nil
}

// Compile-time check that Storage implements port.StoragePort
var _ port.StoragePort = (*Storage)(nil)
