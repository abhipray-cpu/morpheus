// pkg/adapter/storage/database/storage_test.go
package database

import (
	"context"
	"database/sql"
	"encoding/json"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	// Import SQLite driver for integration tests
	_ "github.com/mattn/go-sqlite3"
)

// TestNewStorage_Success tests successful storage creation
func TestNewStorage_Success(t *testing.T) {
	// Use in-memory SQLite for testing
	cfg := Config{
		DriverName: "sqlite3",
		DSN:        ":memory:",
		TableName:  "test_storage",
	}

	storage, err := NewStorage(cfg)
	require.NoError(t, err)
	require.NotNil(t, storage)
	defer storage.Close()

	// Verify table was created
	var tableName string
	err = storage.db.QueryRow(`
		SELECT name FROM sqlite_master 
		WHERE type='table' AND name=?
	`, cfg.TableName).Scan(&tableName)
	assert.NoError(t, err)
	assert.Equal(t, cfg.TableName, tableName)
}

// TestNewStorage_Errors tests error cases in storage creation
func TestNewStorage_Errors(t *testing.T) {
	tests := []struct {
		name    string
		cfg     Config
		wantErr error
	}{
		{
			name: "Empty driver name",
			cfg: Config{
				DSN: ":memory:",
			},
			wantErr: ErrConnection,
		},
		{
			name: "Empty DSN",
			cfg: Config{
				DriverName: "sqlite3",
			},
			wantErr: ErrConnection,
		},
		{
			name: "Invalid driver",
			cfg: Config{
				DriverName: "invalid-driver",
				DSN:        ":memory:",
			},
			wantErr: ErrConnection,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			storage, err := NewStorage(tt.cfg)
			assert.Error(t, err)
			assert.ErrorIs(t, err, tt.wantErr)
			assert.Nil(t, storage)
		})
	}
}

// TestStorage_Save tests saving data
func TestStorage_Save(t *testing.T) {
	storage := setupTestStorage(t)
	defer storage.Close()

	ctx := context.Background()

	t.Run("Save simple data", func(t *testing.T) {
		data := map[string]string{"hello": "world"}
		err := storage.Save(ctx, "test-key", data)
		assert.NoError(t, err)

		// Verify it was saved
		var jsonData []byte
		err = storage.db.QueryRow(`SELECT data FROM test_storage WHERE key = ?`, "test-key").Scan(&jsonData)
		assert.NoError(t, err)

		var result map[string]string
		err = json.Unmarshal(jsonData, &result)
		assert.NoError(t, err)
		assert.Equal(t, data, result)
	})

	t.Run("Save with nested key", func(t *testing.T) {
		data := map[string]int{"count": 42}
		err := storage.Save(ctx, "dlq/job/123", data)
		assert.NoError(t, err)
	})

	t.Run("Empty key returns error", func(t *testing.T) {
		err := storage.Save(ctx, "", "data")
		assert.Equal(t, ErrInvalidKey, err)
	})

	t.Run("Cancelled context returns error", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		cancel()

		err := storage.Save(ctx, "key", "data")
		assert.Error(t, err)
		assert.ErrorIs(t, err, context.Canceled)
	})

	t.Run("Overwrite existing key (upsert)", func(t *testing.T) {
		key := "upsert-key"

		// Save first value
		err := storage.Save(ctx, key, map[string]int{"version": 1})
		require.NoError(t, err)

		// Save second value (should update)
		err = storage.Save(ctx, key, map[string]int{"version": 2})
		require.NoError(t, err)

		// Verify second value was saved
		data, err := storage.Load(ctx, key)
		require.NoError(t, err)

		var result map[string]int
		err = json.Unmarshal(data.([]byte), &result)
		require.NoError(t, err)
		assert.Equal(t, 2, result["version"])
	})

	t.Run("Save complex data structure", func(t *testing.T) {
		complexData := map[string]any{
			"id":   "test-123",
			"tags": []string{"tag1", "tag2"},
			"meta": map[string]string{
				"author": "test",
			},
		}

		err := storage.Save(ctx, "complex-key", complexData)
		assert.NoError(t, err)
	})
}

// TestStorage_Load tests loading data
func TestStorage_Load(t *testing.T) {
	storage := setupTestStorage(t)
	defer storage.Close()

	ctx := context.Background()

	t.Run("Load existing key", func(t *testing.T) {
		key := "load-test"
		expectedData := map[string]string{"message": "hello"}

		// Save first
		err := storage.Save(ctx, key, expectedData)
		require.NoError(t, err)

		// Load
		data, err := storage.Load(ctx, key)
		require.NoError(t, err)
		require.NotNil(t, data)

		var result map[string]string
		err = json.Unmarshal(data.([]byte), &result)
		require.NoError(t, err)
		assert.Equal(t, expectedData, result)
	})

	t.Run("Load non-existent key", func(t *testing.T) {
		data, err := storage.Load(ctx, "non-existent")
		assert.Equal(t, ErrNotFound, err)
		assert.Nil(t, data)
	})

	t.Run("Empty key returns error", func(t *testing.T) {
		data, err := storage.Load(ctx, "")
		assert.Equal(t, ErrInvalidKey, err)
		assert.Nil(t, data)
	})

	t.Run("Cancelled context returns error", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		cancel()

		data, err := storage.Load(ctx, "key")
		assert.Error(t, err)
		assert.ErrorIs(t, err, context.Canceled)
		assert.Nil(t, data)
	})
}

// TestStorage_Delete tests deleting data
func TestStorage_Delete(t *testing.T) {
	storage := setupTestStorage(t)
	defer storage.Close()

	ctx := context.Background()

	t.Run("Delete existing key", func(t *testing.T) {
		key := "delete-test"

		// Save first
		err := storage.Save(ctx, key, "data")
		require.NoError(t, err)

		// Delete
		err = storage.Delete(ctx, key)
		assert.NoError(t, err)

		// Verify it's gone
		_, err = storage.Load(ctx, key)
		assert.Equal(t, ErrNotFound, err)
	})

	t.Run("Delete non-existent key", func(t *testing.T) {
		err := storage.Delete(ctx, "non-existent")
		assert.Equal(t, ErrNotFound, err)
	})

	t.Run("Empty key returns error", func(t *testing.T) {
		err := storage.Delete(ctx, "")
		assert.Equal(t, ErrInvalidKey, err)
	})

	t.Run("Cancelled context returns error", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		cancel()

		err := storage.Delete(ctx, "key")
		assert.Error(t, err)
		assert.ErrorIs(t, err, context.Canceled)
	})
}

// TestStorage_List tests listing keys
func TestStorage_List(t *testing.T) {
	storage := setupTestStorage(t)
	defer storage.Close()

	ctx := context.Background()

	t.Run("List all keys", func(t *testing.T) {
		// Save some test data
		keys := []string{"key1", "key2", "key3"}
		for _, key := range keys {
			err := storage.Save(ctx, key, "data")
			require.NoError(t, err)
		}

		// List all
		result, err := storage.List(ctx, "")
		require.NoError(t, err)
		assert.Len(t, result, len(keys))
		assert.ElementsMatch(t, keys, result)
	})

	t.Run("List with prefix", func(t *testing.T) {
		// Create fresh storage for this test
		storage2 := setupTestStorage(t)
		defer storage2.Close()

		// Save data with different prefixes
		err := storage2.Save(ctx, "dlq/job1", "data1")
		require.NoError(t, err)
		err = storage2.Save(ctx, "dlq/job2", "data2")
		require.NoError(t, err)
		err = storage2.Save(ctx, "cache/key1", "data3")
		require.NoError(t, err)

		// List only dlq keys
		result, err := storage2.List(ctx, "dlq/")
		require.NoError(t, err)
		assert.Len(t, result, 2)
		assert.Contains(t, result, "dlq/job1")
		assert.Contains(t, result, "dlq/job2")
	})

	t.Run("List non-existent prefix returns empty", func(t *testing.T) {
		result, err := storage.List(ctx, "non-existent/")
		assert.NoError(t, err)
		assert.Empty(t, result)
	})

	t.Run("Cancelled context returns error", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		cancel()

		result, err := storage.List(ctx, "")
		assert.Error(t, err)
		assert.ErrorIs(t, err, context.Canceled)
		assert.Nil(t, result)
	})

	t.Run("List returns sorted keys", func(t *testing.T) {
		// Create fresh storage
		storage3 := setupTestStorage(t)
		defer storage3.Close()

		// Save in random order
		keys := []string{"zebra", "alpha", "beta"}
		for _, key := range keys {
			err := storage3.Save(ctx, key, "data")
			require.NoError(t, err)
		}

		// List should return sorted
		result, err := storage3.List(ctx, "")
		require.NoError(t, err)
		assert.Equal(t, []string{"alpha", "beta", "zebra"}, result)
	})
}

// TestStorage_Concurrency tests concurrent access
func TestStorage_Concurrency(t *testing.T) {
	// Use file-based SQLite for concurrency tests to avoid in-memory connection issues
	tmpFile := t.TempDir() + "/test.db"
	cfg := Config{
		DriverName: "sqlite3",
		DSN:        tmpFile + "?cache=shared&mode=rwc",
		TableName:  "test_storage",
	}

	storage, err := NewStorage(cfg)
	require.NoError(t, err)
	defer storage.Close()

	ctx := context.Background()

	t.Run("Concurrent writes to different keys", func(t *testing.T) {
		done := make(chan bool, 10)

		for i := 0; i < 10; i++ {
			go func(id int) {
				key := string(rune('a' + id))
				err := storage.Save(ctx, key, map[string]int{"id": id})
				assert.NoError(t, err)
				done <- true
			}(i)
		}

		// Wait for all goroutines
		for i := 0; i < 10; i++ {
			<-done
		}

		// Verify all keys were saved
		keys, err := storage.List(ctx, "")
		require.NoError(t, err)
		assert.GreaterOrEqual(t, len(keys), 10)
	})

	t.Run("Concurrent read/write same key", func(t *testing.T) {
		key := "concurrent-key"

		// Initial save
		err := storage.Save(ctx, key, map[string]int{"count": 0})
		require.NoError(t, err)

		done := make(chan bool, 20)

		// 10 writers
		for i := 0; i < 10; i++ {
			go func(id int) {
				err := storage.Save(ctx, key, map[string]int{"count": id})
				assert.NoError(t, err)
				done <- true
			}(i)
		}

		// 10 readers
		for i := 0; i < 10; i++ {
			go func() {
				_, err := storage.Load(ctx, key)
				assert.NoError(t, err)
				done <- true
			}()
		}

		// Wait for all
		for i := 0; i < 20; i++ {
			<-done
		}
	})
}

// TestStorage_ConnectionPool tests connection pooling
func TestStorage_ConnectionPool(t *testing.T) {
	cfg := Config{
		DriverName:   "sqlite3",
		DSN:          ":memory:",
		TableName:    "test_storage",
		MaxOpenConns: 5,
		MaxIdleConns: 2,
	}

	storage, err := NewStorage(cfg)
	require.NoError(t, err)
	defer storage.Close()

	// Verify pool settings
	stats := storage.db.Stats()
	assert.Equal(t, 5, stats.MaxOpenConnections)
}

// TestStorage_Close tests cleanup
func TestStorage_Close(t *testing.T) {
	storage := setupTestStorage(t)

	err := storage.Close()
	assert.NoError(t, err)

	// Attempting operations after close should fail
	err = storage.Save(context.Background(), "key", "data")
	assert.Error(t, err)
}

// TestStorage_Mock tests using sqlmock for unit testing
func TestStorage_Mock(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer db.Close()

	storage := &Storage{
		db:        db,
		tableName: "test_storage",
	}

	ctx := context.Background()

	t.Run("Mock Load success", func(t *testing.T) {
		key := "mock-key"
		expectedData := []byte(`{"test":"data"}`)

		mock.ExpectQuery(`SELECT data FROM test_storage WHERE key = \?`).
			WithArgs(key).
			WillReturnRows(sqlmock.NewRows([]string{"data"}).AddRow(expectedData))

		data, err := storage.Load(ctx, key)
		assert.NoError(t, err)
		assert.Equal(t, expectedData, data)

		assert.NoError(t, mock.ExpectationsWereMet())
	})

	t.Run("Mock Load not found", func(t *testing.T) {
		key := "non-existent"

		mock.ExpectQuery(`SELECT data FROM test_storage WHERE key = \?`).
			WithArgs(key).
			WillReturnError(sql.ErrNoRows)

		data, err := storage.Load(ctx, key)
		assert.Equal(t, ErrNotFound, err)
		assert.Nil(t, data)

		assert.NoError(t, mock.ExpectationsWereMet())
	})
}

// BenchmarkStorage_Save benchmarks save operations
func BenchmarkStorage_Save(b *testing.B) {
	storage := setupTestStorageForBenchmark(b)
	defer storage.Close()

	ctx := context.Background()
	data := map[string]string{"bench": "data"}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		key := string(rune('a' + (i % 26)))
		_ = storage.Save(ctx, key, data)
	}
}

// BenchmarkStorage_Load benchmarks load operations
func BenchmarkStorage_Load(b *testing.B) {
	storage := setupTestStorageForBenchmark(b)
	defer storage.Close()

	ctx := context.Background()

	// Pre-populate data
	for i := 0; i < 26; i++ {
		key := string(rune('a' + i))
		_ = storage.Save(ctx, key, map[string]string{"data": key})
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		key := string(rune('a' + (i % 26)))
		_, _ = storage.Load(ctx, key)
	}
}

// Helper function to setup test storage
func setupTestStorage(t *testing.T) *Storage {
	cfg := Config{
		DriverName: "sqlite3",
		DSN:        ":memory:",
		TableName:  "test_storage",
	}

	storage, err := NewStorage(cfg)
	require.NoError(t, err)
	return storage
}

// Helper function for benchmarks
func setupTestStorageForBenchmark(b *testing.B) *Storage {
	cfg := Config{
		DriverName: "sqlite3",
		DSN:        ":memory:",
		TableName:  "test_storage",
	}

	storage, err := NewStorage(cfg)
	if err != nil {
		b.Fatal(err)
	}
	return storage
}
