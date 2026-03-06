package multilevel

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCacheWarming_WarmupEmpty(t *testing.T) {
	ml := setupMultiLevelCacheForTests()
	ctx := context.Background()

	warmer := NewCacheWarmer(ml)
	err := warmer.Warmup(ctx, make(map[string]any))
	require.NoError(t, err)
}

func TestCacheWarming_WarmupSingle(t *testing.T) {
	ml := setupMultiLevelCacheForTests()
	ctx := context.Background()

	warmer := NewCacheWarmer(ml)

	data := map[string]any{
		"key1": "value1",
	}

	err := warmer.Warmup(ctx, data)
	require.NoError(t, err)

	// Verify value in cache
	result, err := ml.Get(ctx, "key1")
	require.NoError(t, err)
	assert.Equal(t, "value1", result)
}

func TestCacheWarming_WarmupMultiple(t *testing.T) {
	ml := setupMultiLevelCacheForTests()
	ctx := context.Background()

	warmer := NewCacheWarmer(ml)

	data := make(map[string]any)
	for i := 0; i < 100; i++ {
		data[fmt.Sprintf("key-%d", i)] = fmt.Sprintf("value-%d", i)
	}

	err := warmer.Warmup(ctx, data)
	require.NoError(t, err)

	// Verify all values in cache
	for i := 0; i < 100; i++ {
		key := fmt.Sprintf("key-%d", i)
		expected := fmt.Sprintf("value-%d", i)

		result, err := ml.Get(ctx, key)
		require.NoError(t, err)
		assert.Equal(t, expected, result)
	}
}

func TestCacheWarming_WarmupBatch(t *testing.T) {
	ml := setupMultiLevelCacheForTests()
	ctx := context.Background()

	warmer := NewCacheWarmer(ml)

	// Create 3 batches of data
	batch1 := map[string]any{
		"batch1-key1": "batch1-value1",
		"batch1-key2": "batch1-value2",
	}

	batch2 := map[string]any{
		"batch2-key1": "batch2-value1",
		"batch2-key2": "batch2-value2",
	}

	batch3 := map[string]any{
		"batch3-key1": "batch3-value1",
		"batch3-key2": "batch3-value2",
	}

	// Warm up all batches
	for _, batch := range []map[string]any{batch1, batch2, batch3} {
		err := warmer.Warmup(ctx, batch)
		require.NoError(t, err)
	}

	// Verify all values
	allData := map[string]any{}
	for key, val := range batch1 {
		allData[key] = val
	}
	for key, val := range batch2 {
		allData[key] = val
	}
	for key, val := range batch3 {
		allData[key] = val
	}

	for key, expected := range allData {
		result, err := ml.Get(ctx, key)
		require.NoError(t, err)
		assert.Equal(t, expected, result)
	}
}

func TestCacheWarming_WarmupWithTTL(t *testing.T) {
	ml := setupMultiLevelCacheForTests()
	ctx := context.Background()

	warmer := NewCacheWarmer(ml)

	data := map[string]any{
		"ttl-key": "ttl-value",
	}

	// Warmup with custom TTL
	err := warmer.WarmupWithTTL(ctx, data, 100*time.Millisecond)
	require.NoError(t, err)

	// Verify value exists
	result, err := ml.Get(ctx, "ttl-key")
	require.NoError(t, err)
	assert.Equal(t, "ttl-value", result)

	// Wait for TTL expiration
	time.Sleep(150 * time.Millisecond)

	// Value should be expired (returns nil, no error)
	result, _ = ml.Get(ctx, "ttl-key")
	assert.Nil(t, result)
}

func TestCacheWarming_WarmupOverwrite(t *testing.T) {
	ml := setupMultiLevelCacheForTests()
	ctx := context.Background()

	warmer := NewCacheWarmer(ml)

	// First warmup
	data1 := map[string]any{
		"key1": "value1-old",
	}

	err := warmer.Warmup(ctx, data1)
	require.NoError(t, err)

	// Verify first value
	result, err := ml.Get(ctx, "key1")
	require.NoError(t, err)
	assert.Equal(t, "value1-old", result)

	// Second warmup with new value
	data2 := map[string]any{
		"key1": "value1-new",
	}

	err = warmer.Warmup(ctx, data2)
	require.NoError(t, err)

	// Verify second value overwrote first
	result, err = ml.Get(ctx, "key1")
	require.NoError(t, err)
	assert.Equal(t, "value1-new", result)
}
