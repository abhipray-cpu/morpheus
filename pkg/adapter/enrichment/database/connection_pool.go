package database

import (
	"context"
	"database/sql"
	"fmt"
	"time"
)

// ConfigureConnectionPool sets up the connection pool for a database
// Configures max connections, idle connections, and timeouts
func ConfigureConnectionPool(db *sql.DB, config Config) {
	db.SetMaxOpenConns(config.MaxConnections)
	db.SetMaxIdleConns(config.MaxIdleConnections)
	db.SetConnMaxLifetime(time.Hour)
	db.SetConnMaxIdleTime(10 * time.Minute)
}

// HealthCheck performs a health check on the database connection
// Returns error if connection cannot be established or timed out
func HealthCheck(db *sql.DB, timeout time.Duration) error {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	err := db.PingContext(ctx)
	if err != nil {
		return fmt.Errorf("health check failed: %w", err)
	}

	return nil
}

// GetConnectionStats returns current connection pool statistics
func GetConnectionStats(db *sql.DB) sql.DBStats {
	return db.Stats()
}
