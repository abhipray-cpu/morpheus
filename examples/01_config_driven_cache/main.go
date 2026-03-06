package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/abhipray-cpu/morpheus/pkg/adapter/cache/memory"
	"gopkg.in/yaml.v3"
)

// ============================================================================
// Configuration Types
// ============================================================================

// Config represents the application configuration
type Config struct {
	Cache struct {
		Type       string           `yaml:"type"`
		Memory     MemoryConfig     `yaml:"memory"`
		Redis      RedisConfig      `yaml:"redis"`
		Multilevel MultilevelConfig `yaml:"multilevel"`
	} `yaml:"cache"`
	Logging struct {
		Level  string `yaml:"level"`
		Format string `yaml:"format"`
	} `yaml:"logging"`
}

type MemoryConfig struct {
	MaxSize        int    `yaml:"maxSize"`
	TTL            string `yaml:"ttl"`
	EvictionPolicy string `yaml:"evictionPolicy"`
}

type RedisConfig struct {
	Address      string `yaml:"address"`
	Password     string `yaml:"password"`
	DB           int    `yaml:"db"`
	TTL          string `yaml:"ttl"`
	PoolSize     int    `yaml:"poolSize"`
	MinIdleConns int    `yaml:"minIdleConns"`
}

type MultilevelConfig struct {
	L1 struct {
		Type    string `yaml:"type"`
		MaxSize int    `yaml:"maxSize"`
		TTL     string `yaml:"ttl"`
	} `yaml:"l1"`
	L2 struct {
		Type     string `yaml:"type"`
		Address  string `yaml:"address"`
		Password string `yaml:"password"`
		DB       int    `yaml:"db"`
		TTL      string `yaml:"ttl"`
		PoolSize int    `yaml:"poolSize"`
	} `yaml:"l2"`
}

// ============================================================================
// Cache Interface
// ============================================================================

// Cache interface that all cache adapters implement
type Cache interface {
	Set(ctx context.Context, key string, value any, ttl time.Duration) error
	Get(ctx context.Context, key string) (any, error)
	Delete(ctx context.Context, key string) error
	Close() error
}

// ============================================================================
// Cache Factory
// ============================================================================

// CacheFactory creates cache instances from configuration
type CacheFactory struct {
	config Config
}

// NewCacheFactory creates a new factory
func NewCacheFactory(configPath string) (*CacheFactory, error) {
	data, err := os.ReadFile(configPath)
	if err != nil {
		return nil, fmt.Errorf("failed to read config: %w", err)
	}

	var config Config
	if err := yaml.Unmarshal(data, &config); err != nil {
		return nil, fmt.Errorf("failed to parse config: %w", err)
	}

	return &CacheFactory{config: config}, nil
}

// CreateCache creates a cache based on the configuration
func (f *CacheFactory) CreateCache() (Cache, error) {
	switch f.config.Cache.Type {
	case "memory":
		return f.createMemoryCache()
	case "redis":
		return f.createRedisCache()
	case "multilevel":
		return f.createMultilevelCache()
	default:
		return nil, fmt.Errorf("unknown cache type: %s", f.config.Cache.Type)
	}
}

func (f *CacheFactory) createMemoryCache() (Cache, error) {
	ttl, err := time.ParseDuration(f.config.Cache.Memory.TTL)
	if err != nil {
		return nil, fmt.Errorf("invalid TTL: %w", err)
	}

	cache := memory.NewMemoryCache(f.config.Cache.Memory.MaxSize, ttl)
	return &memoryAdapter{cache: cache}, nil
}

func (f *CacheFactory) createRedisCache() (Cache, error) {
	// For this example, we'll simulate Redis cache with memory
	// In production, you would use the actual Redis adapter
	ttl, err := time.ParseDuration(f.config.Cache.Redis.TTL)
	if err != nil {
		return nil, fmt.Errorf("invalid TTL: %w", err)
	}

	// Simulating Redis with memory cache for demo purposes
	cache := memory.NewMemoryCache(10000, ttl)
	return &redisAdapter{cache: cache, config: f.config.Cache.Redis}, nil
}

func (f *CacheFactory) createMultilevelCache() (Cache, error) {
	// L1: Memory cache
	l1TTL, err := time.ParseDuration(f.config.Cache.Multilevel.L1.TTL)
	if err != nil {
		return nil, fmt.Errorf("invalid L1 TTL: %w", err)
	}
	l1Cache := memory.NewMemoryCache(f.config.Cache.Multilevel.L1.MaxSize, l1TTL)

	// L2: Redis cache (simulated with memory for demo)
	l2TTL, err := time.ParseDuration(f.config.Cache.Multilevel.L2.TTL)
	if err != nil {
		return nil, fmt.Errorf("invalid L2 TTL: %w", err)
	}
	l2Cache := memory.NewMemoryCache(10000, l2TTL)

	return &multilevelAdapter{
		l1:    l1Cache,
		l2:    l2Cache,
		l1TTL: l1TTL,
		l2TTL: l2TTL,
	}, nil
}

// ============================================================================
// Cache Adapters
// ============================================================================

// Memory Cache Adapter
type memoryAdapter struct {
	cache *memory.MemoryCache
}

func (m *memoryAdapter) Set(ctx context.Context, key string, value any, ttl time.Duration) error {
	return m.cache.Set(ctx, key, value, ttl)
}

func (m *memoryAdapter) Get(ctx context.Context, key string) (any, error) {
	return m.cache.Get(ctx, key)
}

func (m *memoryAdapter) Delete(ctx context.Context, key string) error {
	return m.cache.Delete(ctx, key)
}

func (m *memoryAdapter) Close() error {
	return nil
}

// Redis Cache Adapter (simulated with memory for demo)
type redisAdapter struct {
	cache  *memory.MemoryCache
	config RedisConfig
}

func (r *redisAdapter) Set(ctx context.Context, key string, value any, ttl time.Duration) error {
	fmt.Printf("[Redis Adapter] Connecting to %s\n", r.config.Address)
	return r.cache.Set(ctx, key, value, ttl)
}

func (r *redisAdapter) Get(ctx context.Context, key string) (any, error) {
	return r.cache.Get(ctx, key)
}

func (r *redisAdapter) Delete(ctx context.Context, key string) error {
	return r.cache.Delete(ctx, key)
}

func (r *redisAdapter) Close() error {
	fmt.Println("[Redis Adapter] Closing connection")
	return nil
}

// Multi-Level Cache Adapter
type multilevelAdapter struct {
	l1    *memory.MemoryCache
	l2    *memory.MemoryCache
	l1TTL time.Duration
	l2TTL time.Duration
}

func (m *multilevelAdapter) Set(ctx context.Context, key string, value any, ttl time.Duration) error {
	// Write to both L1 and L2
	if err := m.l1.Set(ctx, key, value, m.l1TTL); err != nil {
		return fmt.Errorf("L1 set failed: %w", err)
	}
	if err := m.l2.Set(ctx, key, value, m.l2TTL); err != nil {
		return fmt.Errorf("L2 set failed: %w", err)
	}
	fmt.Printf("[Multi-Level] Set to both L1 (memory) and L2 (Redis)\n")
	return nil
}

func (m *multilevelAdapter) Get(ctx context.Context, key string) (any, error) {
	// Try L1 first
	value, err := m.l1.Get(ctx, key)
	if err == nil {
		fmt.Printf("[Multi-Level] ✅ L1 Cache HIT (memory)\n")
		return value, nil
	}

	// L1 miss, try L2
	fmt.Printf("[Multi-Level] ❌ L1 Cache MISS, trying L2 (Redis)...\n")
	value, err = m.l2.Get(ctx, key)
	if err == nil {
		fmt.Printf("[Multi-Level] ✅ L2 Cache HIT (Redis)\n")
		// Promote to L1
		_ = m.l1.Set(ctx, key, value, m.l1TTL)
		fmt.Printf("[Multi-Level] Promoted to L1\n")
		return value, nil
	}

	fmt.Printf("[Multi-Level] ❌ L2 Cache MISS\n")
	return nil, fmt.Errorf("cache miss: %s", key)
}

func (m *multilevelAdapter) Delete(ctx context.Context, key string) error {
	// Delete from both levels
	_ = m.l1.Delete(ctx, key)
	_ = m.l2.Delete(ctx, key)
	fmt.Printf("[Multi-Level] Deleted from both L1 and L2\n")
	return nil
}

func (m *multilevelAdapter) Close() error {
	return nil
}

// ============================================================================
// User Domain Model
// ============================================================================

// User represents example data to cache
type User struct {
	ID       int
	Name     string
	Email    string
	Role     string
	LastSeen time.Time
}

// ============================================================================
// Main Application
// ============================================================================

func main() {
	// Parse command-line flags
	configPath := flag.String("config", "config.memory.yaml", "Path to configuration file")
	flag.Parse()

	fmt.Println("===========================================")
	fmt.Println("Config-Driven Cache Example")
	fmt.Println("===========================================")
	fmt.Printf("Using config: %s\n\n", *configPath)

	// Create cache factory from config
	factory, err := NewCacheFactory(*configPath)
	if err != nil {
		log.Fatalf("Failed to create factory: %v", err)
	}

	// Create cache instance (type determined by config!)
	cache, err := factory.CreateCache()
	if err != nil {
		log.Fatalf("Failed to create cache: %v", err)
	}
	defer func() {
		if err := cache.Close(); err != nil {
			log.Printf("Warning: error closing cache: %v", err)
		}
	}()

	ctx := context.Background()

	// Run demo operations - same code works with ANY cache adapter!
	runCacheDemo(ctx, cache)

	fmt.Println("\n===========================================")
	fmt.Println("✅ Demo complete!")
	fmt.Println("===========================================")
	fmt.Println("\nTry running with different configs:")
	fmt.Println("  go run . -config config.memory.yaml")
	fmt.Println("  go run . -config config.redis.yaml")
	fmt.Println("  go run . -config config.multilevel.yaml")
}

func runCacheDemo(ctx context.Context, cache Cache) {
	// 1. Create and cache a user
	fmt.Println("1. SET: Creating user...")
	user := User{
		ID:       1,
		Name:     "Alice Johnson",
		Email:    "alice@example.com",
		Role:     "Admin",
		LastSeen: time.Now(),
	}

	key := fmt.Sprintf("user:%d", user.ID)
	if err := cache.Set(ctx, key, user, 5*time.Minute); err != nil {
		log.Fatalf("Failed to set cache: %v", err)
	}
	fmt.Printf("   ✅ Cached user: %s\n\n", user.Name)

	// 2. Retrieve user from cache
	fmt.Println("2. GET: Retrieving user...")
	cachedValue, err := cache.Get(ctx, key)
	if err != nil {
		log.Fatalf("Failed to get cache: %v", err)
	}

	cachedUser, ok := cachedValue.(User)
	if !ok {
		log.Fatal("Type assertion failed")
	}
	fmt.Printf("   ✅ Retrieved: %s (%s)\n", cachedUser.Name, cachedUser.Email)
	fmt.Printf("   Role: %s\n\n", cachedUser.Role)

	// 3. Update user and re-cache
	fmt.Println("3. UPDATE: Updating user role...")
	cachedUser.Role = "Super Admin"
	cachedUser.LastSeen = time.Now()

	if err := cache.Set(ctx, key, cachedUser, 5*time.Minute); err != nil {
		log.Fatalf("Failed to update cache: %v", err)
	}
	fmt.Printf("   ✅ Updated role to: %s\n\n", cachedUser.Role)

	// 4. Verify update
	fmt.Println("4. VERIFY: Checking updated data...")
	updatedValue, err := cache.Get(ctx, key)
	if err != nil {
		log.Fatalf("Failed to get updated cache: %v", err)
	}

	updatedUser := updatedValue.(User)
	fmt.Printf("   ✅ Verified: %s is now %s\n\n", updatedUser.Name, updatedUser.Role)

	// 5. Delete user from cache
	fmt.Println("5. DELETE: Removing user from cache...")
	if err := cache.Delete(ctx, key); err != nil {
		log.Fatalf("Failed to delete from cache: %v", err)
	}
	fmt.Println("   ✅ User deleted from cache")

	// 6. Verify deletion
	fmt.Println("\n6. VERIFY DELETION: Trying to get deleted user...")
	_, err = cache.Get(ctx, key)
	if err != nil {
		fmt.Println("   ✅ Confirmed: User not found in cache (expected)")
	} else {
		fmt.Println("   ❌ Error: User still in cache (unexpected)")
	}

	// 7. Demonstrate cache with multiple users
	fmt.Println("\n7. BATCH: Caching multiple users...")
	users := []User{
		{ID: 2, Name: "Bob Smith", Email: "bob@example.com", Role: "User"},
		{ID: 3, Name: "Carol White", Email: "carol@example.com", Role: "Manager"},
		{ID: 4, Name: "David Brown", Email: "david@example.com", Role: "User"},
	}

	for _, u := range users {
		key := fmt.Sprintf("user:%d", u.ID)
		if err := cache.Set(ctx, key, u, 5*time.Minute); err != nil {
			log.Printf("Failed to cache user %d: %v", u.ID, err)
			continue
		}
		fmt.Printf("   ✅ Cached: %s (%s)\n", u.Name, u.Role)
	}

	fmt.Println("\n8. RETRIEVE BATCH: Getting multiple users...")
	for _, u := range users {
		key := fmt.Sprintf("user:%d", u.ID)
		value, err := cache.Get(ctx, key)
		if err != nil {
			fmt.Printf("   ❌ Failed to get user %d: %v\n", u.ID, err)
			continue
		}
		retrievedUser := value.(User)
		fmt.Printf("   ✅ Retrieved: %s (%s)\n", retrievedUser.Name, retrievedUser.Email)
	}
}
