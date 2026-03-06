// Package storage provides OPTIONAL infrastructure adapters for persistent
// key-value storage (file-based or SQLite database).
//
// This package is NOT required for core data transformation functionality.
// It is provided as a convenience for applications that need simple storage
// alongside their transformation pipelines. Most teams already have their
// own storage layer — use this only if it fits your needs.
package storage
