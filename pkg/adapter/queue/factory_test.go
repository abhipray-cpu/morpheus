package queue

import (
	"testing"

	"github.com/abhipray-cpu/morpheus/pkg/adapter/queue/shared"
	"github.com/abhipray-cpu/morpheus/pkg/domain/port"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestFactory_Create_Memory tests factory creates memory queue
func TestFactory_Create_Memory(t *testing.T) {
	config := shared.DefaultConfig()
	factory := NewFactory(config)

	queue, err := factory.Create("memory")

	require.NoError(t, err)
	require.NotNil(t, queue)

	// Verify it implements QueuePort
	var _ port.QueuePort = queue
}

// TestFactory_Create_Redis tests factory creates redis queue
func TestFactory_Create_Redis(t *testing.T) {
	config := shared.DefaultConfig()
	config.RedisAddr = "localhost:6379"
	factory := NewFactory(config)

	queue, err := factory.Create("redis")

	require.NoError(t, err)
	require.NotNil(t, queue)

	// Verify it implements QueuePort
	var _ port.QueuePort = queue
}

// TestFactory_Create_InvalidType tests factory rejects unknown queue type
func TestFactory_Create_InvalidType(t *testing.T) {
	config := shared.DefaultConfig()
	factory := NewFactory(config)

	queue, err := factory.Create("unknown")

	assert.Error(t, err)
	assert.Nil(t, queue)
	assert.Contains(t, err.Error(), "unknown queue type")
}

// TestFactory_Create_MemoryWithCustomConfig tests memory queue with custom config
func TestFactory_Create_MemoryWithCustomConfig(t *testing.T) {
	config := shared.DefaultConfig()
	config.QueueCapacity = 5000
	config.MinWorkers = 5
	config.MaxWorkers = 200
	factory := NewFactory(config)

	queue, err := factory.Create("memory")

	require.NoError(t, err)
	require.NotNil(t, queue)

	// Verify it implements QueuePort
	var _ port.QueuePort = queue
}

// TestFactory_Create_RedisWithCustomConfig tests redis queue with custom config
func TestFactory_Create_RedisWithCustomConfig(t *testing.T) {
	config := shared.DefaultConfig()
	config.RedisAddr = "redis.example.com:6379"
	config.QueueName = "custom-queue"
	factory := NewFactory(config)

	queue, err := factory.Create("redis")

	require.NoError(t, err)
	require.NotNil(t, queue)

	// Verify it implements QueuePort
	var _ port.QueuePort = queue
}

// TestNewDefaultFactory tests default factory creation
func TestNewDefaultFactory(t *testing.T) {
	factory := NewDefaultFactory()

	require.NotNil(t, factory)

	queue, err := factory.Create("memory")

	require.NoError(t, err)
	require.NotNil(t, queue)
}

// TestFactory_Create_MultipleInstances tests factory creates independent instances
func TestFactory_Create_MultipleInstances(t *testing.T) {
	config := shared.DefaultConfig()
	factory := NewFactory(config)

	queue1, err1 := factory.Create("memory")
	queue2, err2 := factory.Create("memory")

	require.NoError(t, err1)
	require.NoError(t, err2)

	// Should be different instances
	assert.NotSame(t, queue1, queue2)
}
