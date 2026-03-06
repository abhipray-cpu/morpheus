package orchestrator

import (
	"context"
	"fmt"
	"sync"

	"github.com/abhipray-cpu/morpheus/pkg/adapter/pipeline/dag"
	"github.com/abhipray-cpu/morpheus/pkg/domain/entity"
	"github.com/abhipray-cpu/morpheus/pkg/domain/port"
)

// StageExecutor defines the interface for executing a single stage
type StageExecutor interface {
	Execute(ctx context.Context, stageName string, input any) (any, error)
}

// PipelineOrchestrator implements port.PipelineExecutorPort
type PipelineOrchestrator struct {
	stageExecutor StageExecutor
	dag           *dag.DAG
	stats         *port.PipelineExecutorStats
	mu            sync.RWMutex
}

// NewPipelineOrchestrator creates a new pipeline orchestrator
func NewPipelineOrchestrator(stageExecutor StageExecutor, _ any) *PipelineOrchestrator {
	return &PipelineOrchestrator{
		stageExecutor: stageExecutor,
		dag:           dag.NewDAG(),
		stats: &port.PipelineExecutorStats{
			TotalPipelines:  0,
			SuccessfulCount: 0,
			FailedCount:     0,
		},
	}
}

// Execute runs a complete pipeline
func (po *PipelineOrchestrator) Execute(ctx context.Context, pipeline *entity.Pipeline, input map[string]any) (*entity.PipelineResult, error) {
	po.mu.Lock()
	po.stats.TotalPipelines++
	po.mu.Unlock()

	// Create result
	result := entity.NewPipelineResult(pipeline.ID())

	// Validate pipeline
	if err := po.ValidatePipeline(ctx, pipeline); err != nil {
		result.Fail(err)
		po.recordFailure()
		return result, err
	}

	// Get execution plan
	layers, err := po.GetExecutionPlan(ctx, pipeline)
	if err != nil {
		result.Fail(err)
		po.recordFailure()
		return result, err
	}

	// Execute stages layer by layer
	stageOutputs := make(map[string]any)
	for _, layer := range layers {
		if err := po.executeLayer(ctx, pipeline, layer, stageOutputs, result); err != nil {
			// Check if we should stop
			anyStop := false
			for _, stageName := range layer {
				stage, _ := pipeline.GetStage(stageName)
				if stage.ErrorHandling() == entity.ErrorStop {
					anyStop = true
					break
				}
			}
			if anyStop {
				result.Fail(err)
				po.recordFailure()
				return result, err
			}
		}
	}

	// Mark as successful
	result.Success()
	po.recordSuccess()
	return result, nil
}

// executeLayer executes all stages in a layer in parallel
func (po *PipelineOrchestrator) executeLayer(ctx context.Context, pipeline *entity.Pipeline, layer []string, stageOutputs map[string]any, result *entity.PipelineResult) error {
	var wg sync.WaitGroup
	errChan := make(chan error, len(layer))

	for _, stageName := range layer {
		wg.Add(1)
		go func(name string) {
			defer wg.Done()

			stage, _ := pipeline.GetStage(name)
			stageResult := po.executeStage(ctx, stage, stageOutputs)

			result.AddStageResult(stageResult)

			if stageResult.IsSuccess() {
				stageOutputs[name] = stageResult.Output
			} else if stageResult.IsFailed() && stage.ErrorHandling() != entity.ErrorOptional && stage.ErrorHandling() != entity.ErrorContinue {
				errChan <- fmt.Errorf("stage %s failed: %w", name, stageResult.Error)
			}
		}(stageName)
	}

	wg.Wait()
	close(errChan)

	// Check for errors
	for err := range errChan {
		return err
	}

	return nil
}

// executeStage executes a single stage
func (po *PipelineOrchestrator) executeStage(ctx context.Context, stage *entity.Stage, stageOutputs map[string]any) *entity.StageResult {
	stageResult := entity.NewStageResult(stage.Name())

	// Prepare input from dependencies
	var stageInput any
	if len(stage.Dependencies()) > 0 {
		// If multiple dependencies, combine outputs
		if len(stage.Dependencies()) == 1 {
			stageInput = stageOutputs[stage.Dependencies()[0]]
		} else {
			// Combine multiple inputs into map
			combined := make(map[string]any)
			for _, dep := range stage.Dependencies() {
				combined[dep] = stageOutputs[dep]
			}
			stageInput = combined
		}
	} else {
		stageInput = make(map[string]any)
	}

	// Create context with timeout
	stageCtx := ctx
	if stage.Timeout() > 0 {
		var cancel context.CancelFunc
		stageCtx, cancel = context.WithTimeout(ctx, stage.Timeout())
		defer cancel()
	}

	// Execute with retries
	var lastErr error
	for attempt := 0; attempt <= stage.Retries(); attempt++ {
		if attempt > 0 {
			stageResult.Retried = attempt
		}

		output, err := po.stageExecutor.Execute(stageCtx, stage.Name(), stageInput)
		if err == nil {
			stageResult.Success(output)
			return stageResult
		}

		lastErr = err

		// If not retrying, mark as failed
		if attempt == stage.Retries() {
			stageResult.Fail(err)
		}
	}

	if lastErr != nil {
		stageResult.Fail(lastErr)
	}

	return stageResult
}

// ExecuteStage executes a single stage (implements port interface)
func (po *PipelineOrchestrator) ExecuteStage(ctx context.Context, stage *entity.Stage, input map[string]any) (*entity.StageResult, error) {
	stageResult := entity.NewStageResult(stage.Name())

	// Create context with timeout
	stageCtx := ctx
	if stage.Timeout() > 0 {
		var cancel context.CancelFunc
		stageCtx, cancel = context.WithTimeout(ctx, stage.Timeout())
		defer cancel()
	}

	// Execute with retries
	for attempt := 0; attempt <= stage.Retries(); attempt++ {
		if attempt > 0 {
			stageResult.Retried = attempt
		}

		output, err := po.stageExecutor.Execute(stageCtx, stage.Name(), input)
		if err == nil {
			stageResult.Success(output)
			return stageResult, nil
		}

		if attempt == stage.Retries() {
			stageResult.Fail(err)
			return stageResult, err
		}
	}

	return stageResult, nil
}

// ValidatePipeline validates the pipeline structure
func (po *PipelineOrchestrator) ValidatePipeline(ctx context.Context, pipeline *entity.Pipeline) error {
	return pipeline.ValidateDAG()
}

// GetExecutionPlan returns the optimal execution order
func (po *PipelineOrchestrator) GetExecutionPlan(ctx context.Context, pipeline *entity.Pipeline) ([][]string, error) {
	// Build DAG from pipeline
	d := dag.NewDAG()

	stages := pipeline.Stages()
	for stageName := range stages {
		if err := d.AddNode(stageName, nil); err != nil {
			// If DAG already has this node, that's fine; skip
			continue
		}
	}

	// Add edges for dependencies
	for stageName, stage := range stages {
		for _, dep := range stage.Dependencies() {
			if err := d.AddEdge(stageName, dep); err != nil {
				// If edge already exists, skip
				continue
			}
		}
	}

	// Get topological sort
	return d.TopologicalSort()
}

// Helper methods

func (po *PipelineOrchestrator) recordSuccess() {
	po.mu.Lock()
	defer po.mu.Unlock()
	po.stats.SuccessfulCount++
}

func (po *PipelineOrchestrator) recordFailure() {
	po.mu.Lock()
	defer po.mu.Unlock()
	po.stats.FailedCount++
}

// GetStats returns execution statistics
func (po *PipelineOrchestrator) GetStats() *port.PipelineExecutorStats {
	po.mu.RLock()
	defer po.mu.RUnlock()

	statsCopy := *po.stats
	return &statsCopy
}
