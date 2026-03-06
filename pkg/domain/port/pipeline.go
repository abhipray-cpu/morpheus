package port

import (
	"context"

	"github.com/abhipray-cpu/morpheus/pkg/domain/entity"
)

// PipelineExecutorPort defines the interface for executing pipelines
type PipelineExecutorPort interface {
	// Execute runs a complete pipeline and returns results
	Execute(ctx context.Context, pipeline *entity.Pipeline, input map[string]any) (*entity.PipelineResult, error)

	// ExecuteStage executes a single stage within a pipeline
	ExecuteStage(ctx context.Context, stage *entity.Stage, input map[string]any) (*entity.StageResult, error)

	// ValidatePipeline validates pipeline structure
	ValidatePipeline(ctx context.Context, pipeline *entity.Pipeline) error

	// GetExecutionPlan returns the optimal execution order for stages
	GetExecutionPlan(ctx context.Context, pipeline *entity.Pipeline) ([][]string, error)
}

// PipelineExecutorStats tracks execution statistics
type PipelineExecutorStats struct {
	TotalPipelines    int64
	SuccessfulCount   int64
	FailedCount       int64
	AverageExecTime   int64 // milliseconds
	FastestExecTime   int64 // milliseconds
	SlowestExecTime   int64 // milliseconds
	ParallelGainRatio float64
}
