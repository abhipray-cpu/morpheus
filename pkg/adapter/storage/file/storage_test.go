// pkg/adapter/storage/file/storage_test.go
package file

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"
)

// TestNewStorage tests storage creation
func TestNewStorage(t *testing.T) {
	tests := []struct {
		name    string
		baseDir string
		wantErr bool
	}{
		{
			name:    "valid directory",
			baseDir: t.TempDir(),
			wantErr: false,
		},
		{
			name:    "empty directory",
			baseDir: "",
			wantErr: true,
		},
		{
			name:    "nested directory creation",
			baseDir: filepath.Join(t.TempDir(), "nested", "dir"),
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			storage, err := NewStorage(tt.baseDir)
			if (err != nil) != tt.wantErr {
				t.Errorf("NewStorage() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !tt.wantErr && storage == nil {
				t.Error("NewStorage() returned nil storage")
			}
		})
	}
}

// TestSaveAndLoad tests basic save/load operations
func TestSaveAndLoad(t *testing.T) {
	storage, err := NewStorage(t.TempDir())
	if err != nil {
		t.Fatalf("NewStorage() error = %v", err)
	}

	ctx := context.Background()

	// Test data
	testData := map[string]any{
		"id":      "test-123",
		"message": "hello world",
		"count":   42,
	}

	// Save data
	err = storage.Save(ctx, "test-key", testData)
	if err != nil {
		t.Fatalf("Save() error = %v", err)
	}

	// Load data
	loaded, err := storage.Load(ctx, "test-key")
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}

	// Unmarshal and verify
	var result map[string]any
	if err := json.Unmarshal(loaded.([]byte), &result); err != nil {
		t.Fatalf("json.Unmarshal() error = %v", err)
	}

	if result["id"] != testData["id"] {
		t.Errorf("loaded id = %v, want %v", result["id"], testData["id"])
	}
	if result["message"] != testData["message"] {
		t.Errorf("loaded message = %v, want %v", result["message"], testData["message"])
	}
}

// TestLoadNotFound tests loading non-existent key
func TestLoadNotFound(t *testing.T) {
	storage, err := NewStorage(t.TempDir())
	if err != nil {
		t.Fatalf("NewStorage() error = %v", err)
	}

	ctx := context.Background()

	_, err = storage.Load(ctx, "non-existent-key")
	if err != ErrNotFound {
		t.Errorf("Load() error = %v, want ErrNotFound", err)
	}
}

// TestDelete tests delete operations
func TestDelete(t *testing.T) {
	storage, err := NewStorage(t.TempDir())
	if err != nil {
		t.Fatalf("NewStorage() error = %v", err)
	}

	ctx := context.Background()
	testData := map[string]string{"key": "value"}

	// Save data
	if err := storage.Save(ctx, "delete-test", testData); err != nil {
		t.Fatalf("Save() error = %v", err)
	}

	// Delete data
	if err := storage.Delete(ctx, "delete-test"); err != nil {
		t.Fatalf("Delete() error = %v", err)
	}

	// Verify deletion
	_, err = storage.Load(ctx, "delete-test")
	if err != ErrNotFound {
		t.Errorf("Load() after delete error = %v, want ErrNotFound", err)
	}
}

// TestDeleteNotFound tests deleting non-existent key
func TestDeleteNotFound(t *testing.T) {
	storage, err := NewStorage(t.TempDir())
	if err != nil {
		t.Fatalf("NewStorage() error = %v", err)
	}

	ctx := context.Background()

	err = storage.Delete(ctx, "non-existent-key")
	if err != ErrNotFound {
		t.Errorf("Delete() error = %v, want ErrNotFound", err)
	}
}

// TestList tests listing keys with prefix
func TestList(t *testing.T) {
	storage, err := NewStorage(t.TempDir())
	if err != nil {
		t.Fatalf("NewStorage() error = %v", err)
	}

	ctx := context.Background()

	// Create test data with different prefixes
	testCases := []string{
		"dlq/job-1",
		"dlq/job-2",
		"dlq/job-3",
		"cache/item-1",
		"cache/item-2",
	}

	for _, key := range testCases {
		if err := storage.Save(ctx, key, map[string]string{"key": key}); err != nil {
			t.Fatalf("Save() error = %v", err)
		}
	}

	// List DLQ items
	dlqKeys, err := storage.List(ctx, "dlq")
	if err != nil {
		t.Fatalf("List() error = %v", err)
	}

	if len(dlqKeys) != 3 {
		t.Errorf("List('dlq') returned %d keys, want 3", len(dlqKeys))
	}

	// List cache items
	cacheKeys, err := storage.List(ctx, "cache")
	if err != nil {
		t.Fatalf("List() error = %v", err)
	}

	if len(cacheKeys) != 2 {
		t.Errorf("List('cache') returned %d keys, want 2", len(cacheKeys))
	}

	// List all items
	allKeys, err := storage.List(ctx, "")
	if err != nil {
		t.Fatalf("List() error = %v", err)
	}

	if len(allKeys) != 5 {
		t.Errorf("List('') returned %d keys, want 5", len(allKeys))
	}
}

// TestListNonExistentPrefix tests listing with non-existent prefix
func TestListNonExistentPrefix(t *testing.T) {
	storage, err := NewStorage(t.TempDir())
	if err != nil {
		t.Fatalf("NewStorage() error = %v", err)
	}

	ctx := context.Background()

	keys, err := storage.List(ctx, "non-existent")
	if err != nil {
		t.Fatalf("List() error = %v", err)
	}

	if len(keys) != 0 {
		t.Errorf("List() returned %d keys, want 0", len(keys))
	}
}

// TestInvalidKey tests operations with invalid keys
func TestInvalidKey(t *testing.T) {
	storage, err := NewStorage(t.TempDir())
	if err != nil {
		t.Fatalf("NewStorage() error = %v", err)
	}

	ctx := context.Background()

	// Test Save with empty key
	err = storage.Save(ctx, "", map[string]string{"key": "value"})
	if err != ErrInvalidKey {
		t.Errorf("Save() error = %v, want ErrInvalidKey", err)
	}

	// Test Load with empty key
	_, err = storage.Load(ctx, "")
	if err != ErrInvalidKey {
		t.Errorf("Load() error = %v, want ErrInvalidKey", err)
	}

	// Test Delete with empty key
	err = storage.Delete(ctx, "")
	if err != ErrInvalidKey {
		t.Errorf("Delete() error = %v, want ErrInvalidKey", err)
	}
}

// TestContextCancellation tests context cancellation handling
func TestContextCancellation(t *testing.T) {
	storage, err := NewStorage(t.TempDir())
	if err != nil {
		t.Fatalf("NewStorage() error = %v", err)
	}

	// Create cancelled context
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	testData := map[string]string{"key": "value"}

	// Test Save with cancelled context
	err = storage.Save(ctx, "test-key", testData)
	if err != context.Canceled {
		t.Errorf("Save() error = %v, want context.Canceled", err)
	}

	// Test Load with cancelled context
	_, err = storage.Load(ctx, "test-key")
	if err != context.Canceled {
		t.Errorf("Load() error = %v, want context.Canceled", err)
	}

	// Test Delete with cancelled context
	err = storage.Delete(ctx, "test-key")
	if err != context.Canceled {
		t.Errorf("Delete() error = %v, want context.Canceled", err)
	}

	// Test List with cancelled context
	_, err = storage.List(ctx, "")
	if err != context.Canceled {
		t.Errorf("List() error = %v, want context.Canceled", err)
	}
}

// TestAtomicWrite tests atomic write operation (no partial writes)
func TestAtomicWrite(t *testing.T) {
	baseDir := t.TempDir()
	storage, err := NewStorage(baseDir)
	if err != nil {
		t.Fatalf("NewStorage() error = %v", err)
	}

	ctx := context.Background()
	testData := map[string]string{"key": "value"}

	// Save data
	if err := storage.Save(ctx, "atomic-test", testData); err != nil {
		t.Fatalf("Save() error = %v", err)
	}

	// Verify no .tmp files exist (atomic rename completed)
	tmpFile := filepath.Join(baseDir, "atomic-test.tmp")
	if _, err := os.Stat(tmpFile); !os.IsNotExist(err) {
		t.Error("Temp file still exists after Save()")
	}

	// Verify actual file exists
	actualFile := filepath.Join(baseDir, "atomic-test")
	if _, err := os.Stat(actualFile); err != nil {
		t.Errorf("Actual file doesn't exist: %v", err)
	}
}

// TestConcurrentAccess tests concurrent read/write operations
func TestConcurrentAccess(t *testing.T) {
	storage, err := NewStorage(t.TempDir())
	if err != nil {
		t.Fatalf("NewStorage() error = %v", err)
	}

	ctx := context.Background()
	numGoroutines := 10

	// Save initial data
	for i := 0; i < numGoroutines; i++ {
		key := filepath.Join("concurrent", string(rune('a'+i)))
		data := map[string]int{"value": i}
		if err := storage.Save(ctx, key, data); err != nil {
			t.Fatalf("Save() error = %v", err)
		}
	}

	// Concurrent reads
	done := make(chan bool)
	for i := 0; i < numGoroutines; i++ {
		go func(id int) {
			key := filepath.Join("concurrent", string(rune('a'+id)))
			_, err := storage.Load(ctx, key)
			if err != nil {
				t.Errorf("Load() error = %v", err)
			}
			done <- true
		}(i)
	}

	// Wait for all goroutines
	timeout := time.After(5 * time.Second)
	for i := 0; i < numGoroutines; i++ {
		select {
		case <-done:
		case <-timeout:
			t.Fatal("Concurrent test timed out")
		}
	}
}

// TestNestedKeys tests keys with directory separators
func TestNestedKeys(t *testing.T) {
	storage, err := NewStorage(t.TempDir())
	if err != nil {
		t.Fatalf("NewStorage() error = %v", err)
	}

	ctx := context.Background()
	nestedKey := "level1/level2/level3/item"
	testData := map[string]string{"nested": "data"}

	// Save nested key
	if err := storage.Save(ctx, nestedKey, testData); err != nil {
		t.Fatalf("Save() error = %v", err)
	}

	// Load nested key
	loaded, err := storage.Load(ctx, nestedKey)
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}

	// Verify data
	var result map[string]string
	if err := json.Unmarshal(loaded.([]byte), &result); err != nil {
		t.Fatalf("json.Unmarshal() error = %v", err)
	}

	if result["nested"] != testData["nested"] {
		t.Errorf("loaded data = %v, want %v", result["nested"], testData["nested"])
	}

	// List by parent prefix
	keys, err := storage.List(ctx, "level1")
	if err != nil {
		t.Fatalf("List() error = %v", err)
	}

	if len(keys) != 1 {
		t.Errorf("List() returned %d keys, want 1", len(keys))
	}
}
