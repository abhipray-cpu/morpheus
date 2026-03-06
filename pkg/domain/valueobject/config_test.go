package valueobject

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestTransformConfig_NewTransformConfig_InitializesWithDefaults(t *testing.T) {
	config := NewTransformConfig()

	assert.NotNil(t, config)
	assert.True(t, config.CacheEnabled)
	assert.Equal(t, 5*time.Minute, config.CacheTTL)
	assert.Equal(t, 100, config.MaxTransformCount)
	assert.Equal(t, int64(100*1024*1024), config.MaxPayloadSize)
	assert.Equal(t, 10*time.Second, config.Timeout)
}

func TestTransformConfig_Validate_ReturnsErrorForInvalidCacheTTL(t *testing.T) {
	config := NewTransformConfig()
	config.CacheTTL = 0

	err := config.Validate()
	assert.NotNil(t, err)
	assert.IsType(t, &ValidationError{}, err)
}

func TestTransformConfig_Validate_ReturnsErrorForInvalidMaxTransformCount(t *testing.T) {
	config := NewTransformConfig()
	config.MaxTransformCount = 0

	err := config.Validate()
	assert.NotNil(t, err)
	assert.IsType(t, &ValidationError{}, err)
}

func TestTransformConfig_Validate_ReturnsErrorForInvalidMaxPayloadSize(t *testing.T) {
	config := NewTransformConfig()
	config.MaxPayloadSize = 0

	err := config.Validate()
	assert.NotNil(t, err)
	assert.IsType(t, &ValidationError{}, err)
}

func TestTransformConfig_Validate_ReturnsErrorForInvalidTimeout(t *testing.T) {
	config := NewTransformConfig()
	config.Timeout = 0

	err := config.Validate()
	assert.NotNil(t, err)
	assert.IsType(t, &ValidationError{}, err)
}

func TestTransformConfig_Validate_SucceedsWithValidConfig(t *testing.T) {
	config := NewTransformConfig()

	err := config.Validate()
	assert.Nil(t, err)
}

func TestTransformConfig_WithCacheTTL_ReturnsNewConfigWithUpdatedValue(t *testing.T) {
	config := NewTransformConfig()
	newTTL := 10 * time.Minute

	updated := config.WithCacheTTL(newTTL)

	assert.Equal(t, 5*time.Minute, config.CacheTTL) // Original unchanged
	assert.Equal(t, newTTL, updated.CacheTTL)       // New updated
}

func TestTransformConfig_WithMaxTransformCount_ReturnsNewConfigWithUpdatedValue(t *testing.T) {
	config := NewTransformConfig()
	newCount := 50

	updated := config.WithMaxTransformCount(newCount)

	assert.Equal(t, 100, config.MaxTransformCount)       // Original unchanged
	assert.Equal(t, newCount, updated.MaxTransformCount) // New updated
}

func TestTransformConfig_WithCacheDisabled_DisablesCacheInNewConfig(t *testing.T) {
	config := NewTransformConfig()
	assert.True(t, config.CacheEnabled)

	updated := config.WithCacheDisabled()

	assert.True(t, config.CacheEnabled)   // Original unchanged
	assert.False(t, updated.CacheEnabled) // New disabled
}

func TestTransformConfig_Clone_CreatesIndependentCopy(t *testing.T) {
	config := NewTransformConfig()
	cloned := config.Clone()

	// Modify cloned
	cloned.MaxTransformCount = 50

	// Original should be unchanged
	assert.Equal(t, 100, config.MaxTransformCount)
	assert.Equal(t, 50, cloned.MaxTransformCount)
}
