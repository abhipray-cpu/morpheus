package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os"
	"sort"
	"strings"
	"sync"
	"time"

	"gopkg.in/yaml.v3"
)

// ============================================================================
// Configuration Types
// ============================================================================

type Config struct {
	Pipeline Pipeline                          `yaml:"pipeline"`
	Stages   []StageConfig                     `yaml:"stages"`
	TestData map[string]map[string]any `yaml:"testData"`
}

type Pipeline struct {
	Name           string `yaml:"name"`
	Description    string `yaml:"description"`
	ErrorHandling  string `yaml:"errorHandling"`
	MaxParallelism int    `yaml:"maxParallelism"`
}

type StageConfig struct {
	Name        string                 `yaml:"name"`
	Description string                 `yaml:"description"`
	Operation   string                 `yaml:"operation"`
	Config      map[string]any `yaml:"config"`
	DependsOn   []string               `yaml:"depends_on"`
}

// ============================================================================
// DAG Types
// ============================================================================

type Stage struct {
	Name        string
	Description string
	Operation   string
	Config      map[string]any
	DependsOn   []string
	State       StageState
	StartTime   time.Time
	EndTime     time.Time
	Error       error
	Output      map[string]any
}

type StageState string

const (
	StatePending   StageState = "pending"
	StateReady     StageState = "ready"
	StateRunning   StageState = "running"
	StateCompleted StageState = "completed"
	StateFailed    StageState = "failed"
	StateSkipped   StageState = "skipped"
)

type DependencyGraph struct {
	stages map[string]*Stage
	edges  map[string][]string // stage -> dependencies
}

type ExecutionWave struct {
	Number int
	Stages []*Stage
}

// ============================================================================
// Pipeline Executor
// ============================================================================

type PipelineExecutor struct {
	config   *Config
	graph    *DependencyGraph
	context  context.Context
	testData map[string]map[string]any
}

func NewPipelineExecutor(config *Config) *PipelineExecutor {
	graph := buildDependencyGraph(config.Stages)
	return &PipelineExecutor{
		config:   config,
		graph:    graph,
		context:  context.Background(),
		testData: config.TestData,
	}
}

func (pe *PipelineExecutor) Execute() error {
	fmt.Println("\n4. EXECUTING PIPELINE...")

	waves := pe.graph.TopologicalSort()
	totalStages := 0
	totalRecords := 0
	startTime := time.Now()

	for i, wave := range waves {
		waveNum := i + 1
		fmt.Printf("   Wave %d: Starting %d stage(s)", waveNum, len(wave.Stages))

		if len(wave.Stages) > 1 {
			fmt.Printf(" in parallel...\n")
		} else {
			fmt.Printf("...\n")
		}

		// Execute stages in wave (parallel or sequential)
		if err := pe.executeWave(wave); err != nil {
			if pe.config.Pipeline.ErrorHandling == "fail_fast" {
				return fmt.Errorf("wave %d failed: %w", waveNum, err)
			}
			fmt.Printf("   ⚠️  Wave %d had errors but continuing...\n", waveNum)
		}

		// Summarize wave results
		for _, stage := range wave.Stages {
			totalStages++
			switch stage.State {
			case StateCompleted:
				duration := stage.EndTime.Sub(stage.StartTime)
				records := pe.getRecordCount(stage)
				totalRecords += records
				fmt.Printf("   ✓ [%s] completed in %.1fs (%d records)\n",
					stage.Name, duration.Seconds(), records)
			case StateFailed:
				fmt.Printf("   ✗ [%s] failed: %v\n", stage.Name, stage.Error)
			case StateSkipped:
				fmt.Printf("   ⊘ [%s] skipped (dependency failed)\n", stage.Name)
			}
		}

		fmt.Println()
	}

	totalTime := time.Since(startTime)

	fmt.Println("5. PIPELINE COMPLETE!")
	fmt.Printf("   Total time: %.1fs\n", totalTime.Seconds())
	fmt.Printf("   Stages executed: %d\n", totalStages)
	fmt.Printf("   Records processed: %d\n", totalRecords)
	fmt.Printf("   Status: SUCCESS ✅\n")

	return nil
}

func (pe *PipelineExecutor) executeWave(wave *ExecutionWave) error {
	if len(wave.Stages) == 1 {
		// Sequential execution
		return pe.executeStage(wave.Stages[0])
	}

	// Parallel execution
	var wg sync.WaitGroup
	errChan := make(chan error, len(wave.Stages))

	for _, stage := range wave.Stages {
		wg.Add(1)
		go func(s *Stage) {
			defer wg.Done()
			if err := pe.executeStage(s); err != nil {
				errChan <- err
			}
		}(stage)
	}

	wg.Wait()
	close(errChan)

	// Check for errors
	for err := range errChan {
		if pe.config.Pipeline.ErrorHandling == "fail_fast" {
			return err
		}
	}

	return nil
}

func (pe *PipelineExecutor) executeStage(stage *Stage) error {
	// Check if dependencies succeeded
	for _, depName := range stage.DependsOn {
		dep := pe.graph.stages[depName]
		if dep.State != StateCompleted {
			stage.State = StateSkipped
			return fmt.Errorf("dependency %s did not complete", depName)
		}
	}

	stage.State = StateRunning
	stage.StartTime = time.Now()

	// Simulate stage execution with test data
	if testData, ok := pe.testData[stage.Name]; ok {
		if processingTime, ok := testData["processingTime"].(string); ok {
			duration, _ := time.ParseDuration(processingTime)
			time.Sleep(duration)
		}

		stage.Output = testData
	}

	// Execute operation (simulated)
	if err := pe.executeOperation(stage); err != nil {
		stage.State = StateFailed
		stage.Error = err
		stage.EndTime = time.Now()
		return err
	}

	stage.State = StateCompleted
	stage.EndTime = time.Now()
	return nil
}

func (pe *PipelineExecutor) executeOperation(stage *Stage) error {
	// Simulate different operations
	switch stage.Operation {
	case "extract":
		// Simulate data extraction
		return nil
	case "transform":
		// Simulate data transformation
		return nil
	case "load":
		// Simulate data loading
		return nil
	case "merge":
		// Simulate data merging
		return nil
	case "notify":
		// Simulate notification
		return nil
	case "index":
		// Simulate indexing
		return nil
	case "cache":
		// Simulate caching
		return nil
	default:
		return fmt.Errorf("unknown operation: %s", stage.Operation)
	}
}

func (pe *PipelineExecutor) getRecordCount(stage *Stage) int {
	if stage.Output == nil {
		return 0
	}

	if count, ok := stage.Output["recordCount"].(int); ok {
		return count
	}

	return 0
}

// ============================================================================
// Dependency Graph Operations
// ============================================================================

func buildDependencyGraph(stageConfigs []StageConfig) *DependencyGraph {
	graph := &DependencyGraph{
		stages: make(map[string]*Stage),
		edges:  make(map[string][]string),
	}

	for _, sc := range stageConfigs {
		stage := &Stage{
			Name:        sc.Name,
			Description: sc.Description,
			Operation:   sc.Operation,
			Config:      sc.Config,
			DependsOn:   sc.DependsOn,
			State:       StatePending,
		}
		graph.stages[sc.Name] = stage
		graph.edges[sc.Name] = sc.DependsOn
	}

	return graph
}

func (dg *DependencyGraph) TopologicalSort() []*ExecutionWave {
	// Calculate in-degrees
	inDegree := make(map[string]int)
	for name := range dg.stages {
		inDegree[name] = len(dg.edges[name])
	}

	waves := []*ExecutionWave{}
	processed := make(map[string]bool)

	for len(processed) < len(dg.stages) {
		// Find all stages with no pending dependencies
		ready := []*Stage{}
		for name, stage := range dg.stages {
			if processed[name] {
				continue
			}

			allDepsReady := true
			for _, dep := range stage.DependsOn {
				if !processed[dep] {
					allDepsReady = false
					break
				}
			}

			if allDepsReady {
				ready = append(ready, stage)
			}
		}

		if len(ready) == 0 {
			break // No more stages to process (or cycle detected)
		}

		wave := &ExecutionWave{
			Number: len(waves) + 1,
			Stages: ready,
		}
		waves = append(waves, wave)

		for _, stage := range ready {
			processed[stage.Name] = true
		}
	}

	return waves
}

func (dg *DependencyGraph) PrintGraph() {
	fmt.Println("\n2. DEPENDENCY GRAPH:")

	// Group stages by wave
	waves := dg.TopologicalSort()

	for waveNum, wave := range waves {
		stageNames := []string{}
		for _, stage := range wave.Stages {
			stageNames = append(stageNames, stage.Name)
		}
		sort.Strings(stageNames)

		fmt.Printf("   Wave %d: %s\n", waveNum+1, strings.Join(stageNames, ", "))

		for _, stageName := range stageNames {
			stage := dg.stages[stageName]
			if len(stage.DependsOn) > 0 {
				fmt.Printf("      ↑ depends on: %s\n", strings.Join(stage.DependsOn, ", "))
			}
		}
	}
}

func (dg *DependencyGraph) PrintExecutionPlan() {
	fmt.Println("\n3. EXECUTION PLAN:")

	waves := dg.TopologicalSort()

	for i, wave := range waves {
		waveNum := i + 1
		executionMode := "sequential"
		if len(wave.Stages) > 1 {
			executionMode = "parallel"
		}

		stageNames := []string{}
		for _, stage := range wave.Stages {
			stageNames = append(stageNames, stage.Name)
		}
		sort.Strings(stageNames)

		fmt.Printf("   Wave %d (%s): %s\n", waveNum, executionMode, strings.Join(stageNames, ", "))
	}
}

// ============================================================================
// Main Application
// ============================================================================

func main() {
	configPath := flag.String("config", "pipeline.simple.yaml", "Path to pipeline configuration file")
	flag.Parse()

	fmt.Println("===========================================")
	fmt.Println("DAG Pipeline Orchestration Example")
	fmt.Println("===========================================")
	fmt.Printf("Using config: %s\n", *configPath)

	// Load configuration
	config, err := loadConfig(*configPath)
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	fmt.Printf("\n1. PIPELINE: %s\n", config.Pipeline.Name)
	fmt.Printf("   Description: %s\n", config.Pipeline.Description)
	fmt.Printf("   Stages: %d\n", len(config.Stages))
	fmt.Printf("   Error Handling: %s\n", config.Pipeline.ErrorHandling)

	// Create executor
	executor := NewPipelineExecutor(config)

	// Show dependency graph
	executor.graph.PrintGraph()

	// Show execution plan
	executor.graph.PrintExecutionPlan()

	// Execute pipeline
	if err := executor.Execute(); err != nil {
		log.Fatalf("Pipeline execution failed: %v", err)
	}

	fmt.Println("\n===========================================")
	fmt.Println("✅ Demo complete!")
	fmt.Println("===========================================")
	fmt.Println("\nTry running with different configs:")
	fmt.Println("  go run . -config pipeline.simple.yaml    # Linear pipeline")
	fmt.Println("  go run . -config pipeline.parallel.yaml  # Complex DAG with parallelism")
	fmt.Println("  go run . -config pipeline.diamond.yaml   # Diamond pattern")
}

func loadConfig(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("failed to read config: %w", err)
	}

	var config Config
	if err := yaml.Unmarshal(data, &config); err != nil {
		return nil, fmt.Errorf("failed to parse config: %w", err)
	}

	return &config, nil
}
