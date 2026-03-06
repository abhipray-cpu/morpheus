package redis

import (
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
)

// Config holds Redis enricher configuration.
//
// Client accepts redis.UniversalClient, which supports standalone Redis,
// Redis Cluster, and Redis Sentinel:
//
//	// Standalone
//	client := redis.NewClient(&redis.Options{Addr: "localhost:6379"})
//
//	// Cluster
//	client := redis.NewClusterClient(&redis.ClusterOptions{
//	    Addrs: []string{":7000", ":7001", ":7002"},
//	})
//
//	// Universal (auto-detect)
//	client := redis.NewUniversalClient(&redis.UniversalOptions{
//	    Addrs: []string{":7000", ":7001", ":7002"},
//	})
type Config struct {
	Client           redis.UniversalClient
	KeyPrefix        string
	BatchSize        int
	OperationTimeout time.Duration
}

// NewConfig creates a new Config with sensible defaults
func NewConfig(client redis.UniversalClient) Config {
	return Config{
		Client:           client,
		KeyPrefix:        "enrich:",
		BatchSize:        100,
		OperationTimeout: 5 * time.Second,
	}
}

// Validate checks if configuration is valid
// Returns error if any required field is missing or invalid
func (c Config) Validate() error {
	if c.Client == nil {
		return fmt.Errorf("client is required")
	}
	if c.KeyPrefix == "" {
		return fmt.Errorf("KeyPrefix is required")
	}
	if c.BatchSize <= 0 {
		return fmt.Errorf("BatchSize must be > 0")
	}
	if c.OperationTimeout == 0 {
		return fmt.Errorf("OperationTimeout is required")
	}
	return nil
}
