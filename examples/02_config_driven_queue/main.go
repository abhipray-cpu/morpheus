package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"math/rand"
	"os"
	"sync"
	"time"

	"github.com/abhipray-cpu/morpheus/pkg/adapter/queue/memory"
	"github.com/abhipray-cpu/morpheus/pkg/adapter/queue/shared"
	"github.com/abhipray-cpu/morpheus/pkg/domain/entity"
	"github.com/abhipray-cpu/morpheus/pkg/domain/port"
	"gopkg.in/yaml.v3"
)

// ============================================================================
// Configuration Types
// ============================================================================

type Config struct {
	Queue struct {
		Type     string         `yaml:"type"`
		InMemory InMemoryConfig `yaml:"inmemory"`
		Redis    RedisConfig    `yaml:"redis"`
		Priority PriorityConfig `yaml:"priority"`
	} `yaml:"queue"`
	Logging struct {
		Level  string `yaml:"level"`
		Format string `yaml:"format"`
	} `yaml:"logging"`
	Processing struct {
		BatchSize     int `yaml:"batchSize"`
		RetryAttempts int `yaml:"retryAttempts"`
	} `yaml:"processing"`
}

type InMemoryConfig struct {
	Capacity int    `yaml:"capacity"`
	Workers  int    `yaml:"workers"`
	Timeout  string `yaml:"timeout"`
}

type RedisConfig struct {
	Address   string `yaml:"address"`
	Password  string `yaml:"password"`
	DB        int    `yaml:"db"`
	QueueName string `yaml:"queueName"`
	Workers   int    `yaml:"workers"`
	Timeout   string `yaml:"timeout"`
	PoolSize  int    `yaml:"poolSize"`
}

type PriorityConfig struct {
	Capacity int    `yaml:"capacity"`
	Workers  int    `yaml:"workers"`
	Timeout  string `yaml:"timeout"`
	Levels   struct {
		High   int `yaml:"high"`
		Medium int `yaml:"medium"`
		Low    int `yaml:"low"`
	} `yaml:"levels"`
}

// ============================================================================
// Queue Factory
// ============================================================================

type QueueFactory struct {
	config Config
}

func NewQueueFactory(configPath string) (*QueueFactory, error) {
	data, err := os.ReadFile(configPath)
	if err != nil {
		return nil, fmt.Errorf("failed to read config: %w", err)
	}

	var config Config
	if err := yaml.Unmarshal(data, &config); err != nil {
		return nil, fmt.Errorf("failed to parse config: %w", err)
	}

	return &QueueFactory{config: config}, nil
}

func (f *QueueFactory) CreateQueue() (port.QueuePort, error) {
	switch f.config.Queue.Type {
	case "inmemory":
		return f.createInMemoryQueue()
	case "redis":
		return f.createRedisQueue()
	case "priority":
		return f.createPriorityQueue()
	default:
		return nil, fmt.Errorf("unknown queue type: %s", f.config.Queue.Type)
	}
}

func (f *QueueFactory) createInMemoryQueue() (port.QueuePort, error) {
	config := shared.QueueConfig{
		QueueCapacity:           f.config.Queue.InMemory.Capacity,
		MinWorkers:              f.config.Queue.InMemory.Workers,
		MaxWorkers:              f.config.Queue.InMemory.Workers * 2,
		EnableComplexityRouting: false,
		EnableBackpressure:      true,
		MaxMemoryMB:             512,
		EnableCircuitBreaker:    true,
		CircuitBreakerThreshold: 0.8,
	}

	queue := memory.NewMemoryQueueWithConfig(config)
	fmt.Printf("[InMemory Queue] Created with capacity: %d, workers: %d\n",
		f.config.Queue.InMemory.Capacity, f.config.Queue.InMemory.Workers)
	return queue, nil
}

func (f *QueueFactory) createRedisQueue() (port.QueuePort, error) {
	// For demo, we'll simulate Redis with a memory queue
	// In production, you'd use the actual Redis adapter
	config := shared.QueueConfig{
		QueueCapacity:           10000,
		MinWorkers:              f.config.Queue.Redis.Workers,
		MaxWorkers:              f.config.Queue.Redis.Workers * 2,
		EnableComplexityRouting: false,
		EnableBackpressure:      true,
		MaxMemoryMB:             1024,
		EnableCircuitBreaker:    true,
		CircuitBreakerThreshold: 0.9,
	}

	queue := memory.NewMemoryQueueWithConfig(config)
	fmt.Printf("[Redis Queue] Simulated with address: %s, workers: %d\n",
		f.config.Queue.Redis.Address, f.config.Queue.Redis.Workers)
	return queue, nil
}

func (f *QueueFactory) createPriorityQueue() (port.QueuePort, error) {
	config := shared.QueueConfig{
		QueueCapacity:           f.config.Queue.Priority.Capacity,
		MinWorkers:              f.config.Queue.Priority.Workers,
		MaxWorkers:              f.config.Queue.Priority.Workers * 2,
		EnableComplexityRouting: true, // Enable priority routing
		EnableBackpressure:      true,
		MaxMemoryMB:             512,
		EnableCircuitBreaker:    true,
		CircuitBreakerThreshold: 0.8,
	}

	queue := memory.NewMemoryQueueWithConfig(config)
	fmt.Printf("[Priority Queue] Created with %d workers, priority routing enabled\n",
		f.config.Queue.Priority.Workers)
	return queue, nil
}

// ============================================================================
// Job Processing
// ============================================================================

type JobProcessor struct {
	queue          port.QueuePort
	processedJobs  map[string]bool
	processMutex   sync.RWMutex
	retryAttempts  int
	processingTime time.Duration
}

func NewJobProcessor(queue port.QueuePort, retryAttempts int) *JobProcessor {
	return &JobProcessor{
		queue:          queue,
		processedJobs:  make(map[string]bool),
		retryAttempts:  retryAttempts,
		processingTime: 50 * time.Millisecond, // Simulate work
	}
}

func (p *JobProcessor) ProcessJob(ctx context.Context, job *entity.Job) error {
	// Simulate processing time
	time.Sleep(p.processingTime)

	// Random 10% failure rate for demo (simulate transient errors)
	if rand.Float64() < 0.1 {
		return fmt.Errorf("transient processing error")
	}

	p.processMutex.Lock()
	p.processedJobs[job.ID()] = true
	p.processMutex.Unlock()

	return nil
}

func (p *JobProcessor) GetProcessedCount() int {
	p.processMutex.RLock()
	defer p.processMutex.RUnlock()
	return len(p.processedJobs)
}

// ============================================================================
// Main Application
// ============================================================================

func main() {
	configPath := flag.String("config", "config.inmemory.yaml", "Path to configuration file")
	flag.Parse()

	fmt.Println("===========================================")
	fmt.Println("Config-Driven Queue Example")
	fmt.Println("===========================================")
	fmt.Printf("Using config: %s\n\n", *configPath)

	// Create queue factory from config
	factory, err := NewQueueFactory(*configPath)
	if err != nil {
		log.Fatalf("Failed to create factory: %v", err)
	}

	// Create queue instance (type determined by config!)
	queue, err := factory.CreateQueue()
	if err != nil {
		log.Fatalf("Failed to create queue: %v", err)
	}

	ctx := context.Background()

	// Start the queue
	if err := queue.Start(ctx); err != nil {
		log.Fatalf("Failed to start queue: %v", err)
	}
	defer func() {
		stopCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := queue.Stop(stopCtx); err != nil {
			log.Printf("Warning: error stopping queue: %v", err)
		}
	}()

	// Run demo operations - same code works with ANY queue adapter!
	runQueueDemo(ctx, queue, factory.config)

	fmt.Println("\n===========================================")
	fmt.Println("✅ Demo complete!")
	fmt.Println("===========================================")
	fmt.Println("\nTry running with different configs:")
	fmt.Println("  go run . -config config.inmemory.yaml")
	fmt.Println("  go run . -config config.redis.yaml")
	fmt.Println("  go run . -config config.priority.yaml")
}

func runQueueDemo(ctx context.Context, queue port.QueuePort, config Config) {
	processor := NewJobProcessor(queue, config.Processing.RetryAttempts)

	// 1. Create and enqueue jobs with different priorities
	fmt.Println("1. ENQUEUE: Adding jobs to queue...")
	jobs := createDemoJobs()

	for _, job := range jobs {
		if err := queue.Enqueue(ctx, job); err != nil {
			log.Printf("Failed to enqueue job %s: %v", job.ID(), err)
			continue
		}

		// Extract job name from payload
		jobName := "Unknown"
		if payload, ok := job.Payload().(map[string]string); ok {
			jobName = payload["name"]
		}
		fmt.Printf("   ✅ Enqueued: %s [%s priority]\n", jobName, job.Priority())
	}

	// 2. Show queue stats
	fmt.Println("\n2. STATS: Queue depths after enqueue...")
	stats := queue.GetStats()
	fmt.Printf("   High Priority:   %d jobs\n", stats.HighDepth)
	fmt.Printf("   Medium Priority: %d jobs\n", stats.MediumDepth)
	fmt.Printf("   Low Priority:    %d jobs\n", stats.LowDepth)
	fmt.Printf("   Total:           %d jobs\n", stats.HighDepth+stats.MediumDepth+stats.LowDepth)

	// 3. Process jobs
	fmt.Println("\n3. PROCESS: Dequeuing and processing jobs...")

	// Process high priority first
	fmt.Println("   Processing HIGH priority jobs...")
	processJobs(ctx, queue, entity.PriorityHigh, processor, stats.HighDepth)

	// Then medium
	fmt.Println("   Processing MEDIUM priority jobs...")
	processJobs(ctx, queue, entity.PriorityMedium, processor, stats.MediumDepth)

	// Finally low
	fmt.Println("   Processing LOW priority jobs...")
	processJobs(ctx, queue, entity.PriorityLow, processor, stats.LowDepth)

	// 4. Final stats
	fmt.Println("\n4. FINAL STATS: Queue statistics...")
	finalStats := queue.GetStats()
	fmt.Printf("   Processed: %d jobs\n", finalStats.ProcessedCount)
	fmt.Printf("   Failed:    %d jobs\n", finalStats.FailedCount)
	fmt.Printf("   Remaining: %d jobs\n",
		finalStats.HighDepth+finalStats.MediumDepth+finalStats.LowDepth)

	if finalStats.ProcessedCount > 0 {
		fmt.Printf("   Avg Latency: %.2f ms\n", finalStats.AvgLatencyMs)
	}

	fmt.Printf("\n   ✅ Successfully processed %d/%d jobs\n",
		processor.GetProcessedCount(), len(jobs))
}

func createDemoJobs() []*entity.Job {
	jobs := []*entity.Job{
		// High priority jobs (critical)
		entity.NewJob(
			"job-001",
			entity.PriorityHigh,
			map[string]string{
				"name": "Critical Database Backup",
				"type": "backup",
			},
		),
		entity.NewJob(
			"job-002",
			entity.PriorityHigh,
			map[string]string{
				"name": "Security Alert Processing",
				"type": "security",
			},
		),
		entity.NewJob(
			"job-003",
			entity.PriorityHigh,
			map[string]string{
				"name": "Payment Processing",
				"type": "payment",
			},
		),

		// Medium priority jobs (normal)
		entity.NewJob(
			"job-004",
			entity.PriorityMedium,
			map[string]string{
				"name": "User Report Generation",
				"type": "report",
			},
		),
		entity.NewJob(
			"job-005",
			entity.PriorityMedium,
			map[string]string{
				"name": "Email Campaign",
				"type": "email",
			},
		),
		entity.NewJob(
			"job-006",
			entity.PriorityMedium,
			map[string]string{
				"name": "Data Synchronization",
				"type": "sync",
			},
		),

		// Low priority jobs (background)
		entity.NewJob(
			"job-007",
			entity.PriorityLow,
			map[string]string{
				"name": "Log Cleanup",
				"type": "maintenance",
			},
		),
		entity.NewJob(
			"job-008",
			entity.PriorityLow,
			map[string]string{
				"name": "Analytics Processing",
				"type": "analytics",
			},
		),
		entity.NewJob(
			"job-009",
			entity.PriorityLow,
			map[string]string{
				"name": "Cache Warming",
				"type": "cache",
			},
		),
	}

	return jobs
}

func processJobs(ctx context.Context, queue port.QueuePort, priority entity.Priority, processor *JobProcessor, count int) {
	for i := 0; i < count; i++ {
		job, err := queue.Dequeue(ctx, priority)
		if err != nil {
			continue
		}

		// Extract job name from payload
		jobName := "Unknown"
		if payload, ok := job.Payload().(map[string]string); ok {
			jobName = payload["name"]
		}

		if err := processor.ProcessJob(ctx, job); err != nil {
			fmt.Printf("   ⚠️  Failed: %s (will retry)\n", jobName)
			// Re-enqueue for retry
			if err := queue.Enqueue(ctx, job); err != nil {
				fmt.Printf("   ⚠️  Re-enqueue failed: %v\n", err)
			}
		} else {
			fmt.Printf("   ✅ Completed: %s\n", jobName)
		}
	}
}
