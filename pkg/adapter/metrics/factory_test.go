package metrics

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestFactory_NewFactory tests basic factory creation
func TestFactory_NewFactory(t *testing.T) {
	config := FactoryConfig{
		Type:              "memory",
		EnableAsync:       false,
		AsyncBufferSize:   1000,
		AsyncSamplingRate: 1.0,
	}

	factory := NewFactory(config)
	require.NotNil(t, factory)
	assert.Equal(t, "memory", factory.config.Type)
}

// TestFactory_Create_Memory tests memory adapter creation
func TestFactory_Create_Memory(t *testing.T) {
	config := FactoryConfig{Type: "memory"}
	factory := NewFactory(config)

	ctx := context.Background()
	adapter, err := factory.Create(ctx)

	require.NoError(t, err)
	require.NotNil(t, adapter)

	// Test that it works
	adapter.IncrementCounter("test", 1)
	adapter.SetGauge("gauge", 42.0)
}

// TestFactory_Create_Prometheus tests prometheus adapter creation
func TestFactory_Create_Prometheus(t *testing.T) {
	config := FactoryConfig{Type: "prometheus"}
	factory := NewFactory(config)

	ctx := context.Background()
	adapter, err := factory.Create(ctx)

	require.NoError(t, err)
	require.NotNil(t, adapter)

	// Test that it works
	adapter.IncrementCounter("prom_counter", 1)
}

// TestFactory_Create_Noop tests noop adapter creation
func TestFactory_Create_Noop(t *testing.T) {
	config := FactoryConfig{Type: "noop"}
	factory := NewFactory(config)

	ctx := context.Background()
	adapter, err := factory.Create(ctx)

	require.NoError(t, err)
	require.NotNil(t, adapter)

	// Noop operations should not error
	adapter.IncrementCounter("noop", 1)
}

// TestFactory_Create_WithAsync tests async wrapping
func TestFactory_Create_WithAsync(t *testing.T) {
	config := FactoryConfig{
		Type:              "memory",
		EnableAsync:       true,
		AsyncBufferSize:   500,
		AsyncSamplingRate: 1.0,
	}
	factory := NewFactory(config)

	ctx := context.Background()
	adapter, err := factory.Create(ctx)

	require.NoError(t, err)
	require.NotNil(t, adapter)

	// Should handle async operations
	adapter.IncrementCounter("async_test", 5)
}

// TestFactory_Create_InvalidType tests error on invalid adapter type
func TestFactory_Create_InvalidType(t *testing.T) {
	config := FactoryConfig{Type: "invalid_type"}
	factory := NewFactory(config)

	ctx := context.Background()
	_, err := factory.Create(ctx)

	assert.Error(t, err)
	assert.Contains(t, err.Error(), "unknown metrics type")
}

// TestFactory_DefaultConfig tests default configuration values
func TestFactory_DefaultConfig(t *testing.T) {
	config := FactoryConfig{}
	factory := NewFactory(config)

	assert.Equal(t, "memory", factory.config.Type)
	assert.Equal(t, 1000, factory.config.AsyncBufferSize)
	assert.Equal(t, 1.0, factory.config.AsyncSamplingRate)
}

// TestFactory_NewDefaultFactory tests default factory creation
func TestFactory_NewDefaultFactory(t *testing.T) {
	factory := NewDefaultFactory()
	require.NotNil(t, factory)

	ctx := context.Background()
	adapter, err := factory.Create(ctx)

	require.NoError(t, err)
	require.NotNil(t, adapter)
}

// TestFactory_Create_MultipleAdapters tests creating multiple adapters sequentially
func TestFactory_Create_MultipleAdapters(t *testing.T) {
	ctx := context.Background()

	factories := []FactoryConfig{
		{Type: "memory"},
		{Type: "prometheus"},
		{Type: "noop"},
	}

	for _, config := range factories {
		factory := NewFactory(config)
		adapter, err := factory.Create(ctx)
		require.NoError(t, err)
		require.NotNil(t, adapter)
	}
}

// TestFactory_Create_SamplingRate tests custom sampling rate
func TestFactory_Create_SamplingRate(t *testing.T) {
	config := FactoryConfig{
		Type:              "memory",
		EnableAsync:       true,
		AsyncBufferSize:   1000,
		AsyncSamplingRate: 0.5,
	}
	factory := NewFactory(config)

	ctx := context.Background()
	adapter, err := factory.Create(ctx)

	require.NoError(t, err)
	require.NotNil(t, adapter)
}
