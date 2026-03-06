package memory_test

import (
	"sync"
	"testing"

	"github.com/abhipray-cpu/morpheus/pkg/adapter/queue/memory"
	"github.com/abhipray-cpu/morpheus/pkg/domain/entity"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestPriorityRouter_NewPriorityRouter verifies initialization
func TestPriorityRouter_NewPriorityRouter(t *testing.T) {
	config := memory.QueueConfig{
		EnableComplexityRouting: true,
		SimpleJobThresholdMs:    20,
		MediumJobThresholdMs:    100,
	}

	router := memory.NewPriorityRouter(config)
	require.NotNil(t, router)
}

// TestPriorityRouter_Route_ComplexityDisabled
func TestPriorityRouter_Route_ComplexityDisabled(t *testing.T) {
	config := memory.QueueConfig{
		EnableComplexityRouting: false,
	}
	router := memory.NewPriorityRouter(config)

	// Should return original job priority
	job := entity.NewJob("test-1", entity.PriorityLow, string(make([]byte, 5000)))
	priority := router.Route(job)

	assert.Equal(t, entity.PriorityLow, priority)
}

// TestPriorityRouter_Route_SimplePayload
func TestPriorityRouter_Route_SimplePayload(t *testing.T) {
	config := memory.QueueConfig{
		EnableComplexityRouting: true,
		SimpleJobThresholdMs:    20,
		MediumJobThresholdMs:    100,
	}
	router := memory.NewPriorityRouter(config)

	// Small string - should be routed to high priority
	job := entity.NewJob("simple", entity.PriorityMedium, "hi")
	priority := router.Route(job)

	assert.Equal(t, entity.PriorityHigh, priority)
}

// TestPriorityRouter_Route_MediumPayload
func TestPriorityRouter_Route_MediumPayload(t *testing.T) {
	config := memory.QueueConfig{
		EnableComplexityRouting: true,
		SimpleJobThresholdMs:    20,
		MediumJobThresholdMs:    100,
	}
	router := memory.NewPriorityRouter(config)

	// Medium string - should be routed to medium priority
	job := entity.NewJob("medium", entity.PriorityHigh, string(make([]byte, 500)))
	priority := router.Route(job)

	assert.Equal(t, entity.PriorityMedium, priority)
}

// TestPriorityRouter_Route_ComplexPayload
func TestPriorityRouter_Route_ComplexPayload(t *testing.T) {
	config := memory.QueueConfig{
		EnableComplexityRouting: true,
		SimpleJobThresholdMs:    20,
		MediumJobThresholdMs:    100,
	}
	router := memory.NewPriorityRouter(config)

	// Large string - should be routed to low priority
	job := entity.NewJob("complex", entity.PriorityHigh, string(make([]byte, 2000)))
	priority := router.Route(job)

	assert.Equal(t, entity.PriorityLow, priority)
}

// TestPriorityRouter_EstimateComplexity_NilJob
func TestPriorityRouter_EstimateComplexity_NilJob(t *testing.T) {
	config := memory.QueueConfig{}
	router := memory.NewPriorityRouter(config)

	complexity := router.EstimateComplexity(nil)
	assert.Equal(t, 5, complexity)
}

// TestPriorityRouter_EstimateComplexity_NilPayload
func TestPriorityRouter_EstimateComplexity_NilPayload(t *testing.T) {
	config := memory.QueueConfig{}
	router := memory.NewPriorityRouter(config)

	job := entity.NewJob("test", entity.PriorityHigh, nil)
	complexity := router.EstimateComplexity(job)

	assert.Equal(t, 5, complexity)
}

// TestPriorityRouter_EstimateComplexity_String
func TestPriorityRouter_EstimateComplexity_String(t *testing.T) {
	config := memory.QueueConfig{}
	router := memory.NewPriorityRouter(config)

	testCases := []struct {
		name        string
		payload     string
		expectedMin int
		expectedMax int
	}{
		{"small string", "hello", 10, 10},
		{"medium string", string(make([]byte, 500)), 50, 50},
		{"large string", string(make([]byte, 2000)), 200, 200},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			job := entity.NewJob("test", entity.PriorityHigh, tc.payload)
			complexity := router.EstimateComplexity(job)

			assert.GreaterOrEqual(t, complexity, tc.expectedMin)
			assert.LessOrEqual(t, complexity, tc.expectedMax)
		})
	}
}

// TestPriorityRouter_EstimateComplexity_ByteSlice
func TestPriorityRouter_EstimateComplexity_ByteSlice(t *testing.T) {
	config := memory.QueueConfig{}
	router := memory.NewPriorityRouter(config)

	testCases := []struct {
		name        string
		size        int
		expectedMin int
		expectedMax int
	}{
		{"small", 512, 15, 15},
		{"medium", 5000, 75, 75},
		{"large", 50000, 300, 300},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			job := entity.NewJob("test", entity.PriorityHigh, make([]byte, tc.size))
			complexity := router.EstimateComplexity(job)

			assert.GreaterOrEqual(t, complexity, tc.expectedMin)
			assert.LessOrEqual(t, complexity, tc.expectedMax)
		})
	}
}

// TestPriorityRouter_EstimateComplexity_Map
func TestPriorityRouter_EstimateComplexity_Map(t *testing.T) {
	config := memory.QueueConfig{}
	router := memory.NewPriorityRouter(config)

	// Small map
	smallMap := map[string]any{"a": 1, "b": 2}
	job := entity.NewJob("test", entity.PriorityHigh, smallMap)
	complexity := router.EstimateComplexity(job)
	assert.Equal(t, 25, complexity)

	// Large map
	largeMap := make(map[string]any)
	for i := 0; i < 25; i++ {
		largeMap[string(rune(i))] = i
	}
	job = entity.NewJob("test", entity.PriorityHigh, largeMap)
	complexity = router.EstimateComplexity(job)
	assert.Equal(t, 400, complexity)
}

// TestPriorityRouter_EstimateComplexity_Array
func TestPriorityRouter_EstimateComplexity_Array(t *testing.T) {
	config := memory.QueueConfig{}
	router := memory.NewPriorityRouter(config)

	testCases := []struct {
		name     string
		size     int
		expected int
	}{
		{"small", 5, 20},
		{"large", 50, 150},
		{"very large", 200, 500},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			job := entity.NewJob("test", entity.PriorityHigh, make([]any, tc.size))
			complexity := router.EstimateComplexity(job)
			assert.Equal(t, tc.expected, complexity)
		})
	}
}

// TestPriorityRouter_EstimateComplexity_UnknownType
func TestPriorityRouter_EstimateComplexity_UnknownType(t *testing.T) {
	config := memory.QueueConfig{}
	router := memory.NewPriorityRouter(config)

	job := entity.NewJob("test", entity.PriorityHigh, 42)
	complexity := router.EstimateComplexity(job)

	assert.Equal(t, 50, complexity)
}

// TestPriorityRouter_ShouldUseFastPath_Disabled
func TestPriorityRouter_ShouldUseFastPath_Disabled(t *testing.T) {
	config := memory.QueueConfig{
		EnableFastPath: false,
	}
	router := memory.NewPriorityRouter(config)

	job := entity.NewJob("test", entity.PriorityHigh, "hi")
	assert.False(t, router.ShouldUseFastPath(job))
}

// TestPriorityRouter_ShouldUseFastPath_Enabled
func TestPriorityRouter_ShouldUseFastPath_Enabled(t *testing.T) {
	config := memory.QueueConfig{
		EnableFastPath:      true,
		FastPathThresholdMs: 15,
	}
	router := memory.NewPriorityRouter(config)

	// Simple job should use fast path
	simpleJob := entity.NewJob("simple", entity.PriorityHigh, "hi")
	assert.True(t, router.ShouldUseFastPath(simpleJob))

	// Complex job should not use fast path
	complexJob := entity.NewJob("complex", entity.PriorityHigh, string(make([]byte, 1000)))
	assert.False(t, router.ShouldUseFastPath(complexJob))
}

// TestPriorityRouter_Concurrent_Route
func TestPriorityRouter_Concurrent_Route(t *testing.T) {
	config := memory.QueueConfig{
		EnableComplexityRouting: true,
		SimpleJobThresholdMs:    20,
		MediumJobThresholdMs:    100,
	}
	router := memory.NewPriorityRouter(config)

	var wg sync.WaitGroup
	results := make([]entity.Priority, 100)
	var mu sync.Mutex

	// 100 concurrent route operations
	for i := 0; i < 100; i++ {
		wg.Add(1)
		idx := i
		go func() {
			defer wg.Done()
			size := (idx % 3) * 100
			job := entity.NewJob("test", entity.PriorityMedium, string(make([]byte, size)))
			priority := router.Route(job)

			mu.Lock()
			results[idx] = priority
			mu.Unlock()
		}()
	}

	wg.Wait()

	// All operations should complete successfully
	for _, priority := range results {
		assert.True(t, priority.IsValid())
	}
}

// TestPriorityRouter_Concurrent_EstimateComplexity
func TestPriorityRouter_Concurrent_EstimateComplexity(t *testing.T) {
	config := memory.QueueConfig{}
	router := memory.NewPriorityRouter(config)

	var wg sync.WaitGroup
	complexities := make([]int, 100)
	var mu sync.Mutex

	// 100 concurrent complexity estimation operations
	for i := 0; i < 100; i++ {
		wg.Add(1)
		idx := i
		go func() {
			defer wg.Done()
			size := (idx % 3) * 500
			job := entity.NewJob("test", entity.PriorityHigh, string(make([]byte, size)))
			complexity := router.EstimateComplexity(job)

			mu.Lock()
			complexities[idx] = complexity
			mu.Unlock()
		}()
	}

	wg.Wait()

	// All operations should succeed
	for _, complexity := range complexities {
		assert.Greater(t, complexity, 0)
	}
}

// TestPriorityRouter_Config_Thresholds
func TestPriorityRouter_Config_Thresholds(t *testing.T) {
	config := memory.QueueConfig{
		EnableComplexityRouting: true,
		SimpleJobThresholdMs:    20,  // < 20ms = HIGH
		MediumJobThresholdMs:    100, // < 100ms = MEDIUM, else LOW
	}
	router := memory.NewPriorityRouter(config)

	testCases := []struct {
		name        string
		payloadSize int
		expected    entity.Priority
	}{
		{"tiny string", 10, entity.PriorityHigh},      // 10 < 20
		{"small string", 80, entity.PriorityHigh},     // 10 < 20
		{"medium string", 500, entity.PriorityMedium}, // 50 is < 100
		{"large string", 2500, entity.PriorityLow},    // 200 >= 100
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			job := entity.NewJob("test", entity.PriorityMedium, string(make([]byte, tc.payloadSize)))
			priority := router.Route(job)
			assert.Equal(t, tc.expected, priority)
		})
	}
}
