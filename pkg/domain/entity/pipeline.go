package entity

import (
	"fmt"
	"time"
)

// StageStatus represents the status of a pipeline stage
type StageStatus string

const (
	StagePending StageStatus = "pending"
	StageRunning StageStatus = "running"
	StageSuccess StageStatus = "success"
	StageFailed  StageStatus = "failed"
	StageSkipped StageStatus = "skipped"
)

// ErrorHandling defines how to handle stage failures
type ErrorHandling string

const (
	ErrorContinue ErrorHandling = "continue" // Continue on failure
	ErrorStop     ErrorHandling = "stop"     // Stop pipeline on failure
	ErrorOptional ErrorHandling = "optional" // Stage is optional, ignore failure
)

// Stage represents a single stage in a pipeline
type Stage struct {
	name          string
	description   string
	executor      string // Function/transformer name to execute
	params        map[string]any
	timeout       time.Duration
	retries       int
	errorHandling ErrorHandling
	dependencies  []string // Stage names this stage depends on
	isAsync       bool     // Can this stage run in parallel?
}

// NewStage creates a new pipeline stage
func NewStage(name, executor string) *Stage {
	return &Stage{
		name:          name,
		executor:      executor,
		params:        make(map[string]any),
		timeout:       30 * time.Second,
		retries:       1,
		errorHandling: ErrorStop,
		dependencies:  make([]string, 0),
		isAsync:       true,
	}
}

// Getter methods
func (s *Stage) Name() string                   { return s.name }
func (s *Stage) Description() string            { return s.description }
func (s *Stage) Executor() string               { return s.executor }
func (s *Stage) Params() map[string]any { return s.params }
func (s *Stage) Timeout() time.Duration         { return s.timeout }
func (s *Stage) Retries() int                   { return s.retries }
func (s *Stage) ErrorHandling() ErrorHandling   { return s.errorHandling }
func (s *Stage) Dependencies() []string         { return s.dependencies }
func (s *Stage) IsAsync() bool                  { return s.isAsync }

// Setter methods for builder pattern
func (s *Stage) WithDescription(desc string) *Stage {
	s.description = desc
	return s
}

func (s *Stage) WithParams(params map[string]any) *Stage {
	s.params = params
	return s
}

func (s *Stage) WithParam(key string, value any) *Stage {
	s.params[key] = value
	return s
}

func (s *Stage) WithTimeout(timeout time.Duration) *Stage {
	s.timeout = timeout
	return s
}

func (s *Stage) WithRetries(retries int) *Stage {
	s.retries = retries
	return s
}

func (s *Stage) WithErrorHandling(handling ErrorHandling) *Stage {
	s.errorHandling = handling
	return s
}

func (s *Stage) DependsOn(stages ...string) *Stage {
	s.dependencies = append(s.dependencies, stages...)
	return s
}

func (s *Stage) WithAsync(async bool) *Stage {
	s.isAsync = async
	return s
}

// StageResult represents the result of executing a stage
type StageResult struct {
	StageName string
	Status    StageStatus
	Output    any
	Error     error
	Duration  time.Duration
	Retried   int
	StartedAt time.Time
	EndedAt   time.Time
}

// NewStageResult creates a new stage result
func NewStageResult(stageName string) *StageResult {
	return &StageResult{
		StageName: stageName,
		Status:    StagePending,
		StartedAt: time.Now(),
	}
}

// Success marks stage as successful
func (sr *StageResult) Success(output any) {
	sr.Status = StageSuccess
	sr.Output = output
	sr.EndedAt = time.Now()
	sr.Duration = sr.EndedAt.Sub(sr.StartedAt)
}

// Fail marks stage as failed
func (sr *StageResult) Fail(err error) {
	sr.Status = StageFailed
	sr.Error = err
	sr.EndedAt = time.Now()
	sr.Duration = sr.EndedAt.Sub(sr.StartedAt)
}

// Skip marks stage as skipped
func (sr *StageResult) Skip() {
	sr.Status = StageSkipped
	sr.EndedAt = time.Now()
	sr.Duration = sr.EndedAt.Sub(sr.StartedAt)
}

// IsSuccess returns true if stage executed successfully
func (sr *StageResult) IsSuccess() bool {
	return sr.Status == StageSuccess
}

// IsFailed returns true if stage failed
func (sr *StageResult) IsFailed() bool {
	return sr.Status == StageFailed
}

// Pipeline represents a complete data transformation pipeline
type Pipeline struct {
	id          string
	name        string
	description string
	stages      map[string]*Stage
	stageOrder  []string // Order stages were added
}

// NewPipeline creates a new pipeline
func NewPipeline(id, name string) *Pipeline {
	return &Pipeline{
		id:         id,
		name:       name,
		stages:     make(map[string]*Stage),
		stageOrder: make([]string, 0),
	}
}

// Getter methods
func (p *Pipeline) ID() string          { return p.id }
func (p *Pipeline) Name() string        { return p.name }
func (p *Pipeline) Description() string { return p.description }
func (p *Pipeline) Stages() map[string]*Stage {
	// Return copy to prevent external modifications
	copy := make(map[string]*Stage)
	for k, v := range p.stages {
		copy[k] = v
	}
	return copy
}
func (p *Pipeline) StageOrder() []string { return p.stageOrder }

// WithDescription sets pipeline description
func (p *Pipeline) WithDescription(desc string) *Pipeline {
	p.description = desc
	return p
}

// AddStage adds a stage to the pipeline
func (p *Pipeline) AddStage(stage *Stage) *Pipeline {
	p.stages[stage.Name()] = stage
	p.stageOrder = append(p.stageOrder, stage.Name())
	return p
}

// GetStage retrieves a stage by name
func (p *Pipeline) GetStage(name string) (*Stage, bool) {
	stage, exists := p.stages[name]
	return stage, exists
}

// ValidateDAG validates the pipeline has no cycles and all dependencies exist
func (p *Pipeline) ValidateDAG() error {
	// Check all dependencies exist
	for _, stage := range p.stages {
		for _, dep := range stage.Dependencies() {
			if _, exists := p.stages[dep]; !exists {
				return fmt.Errorf("stage %s depends on non-existent stage %s", stage.Name(), dep)
			}
		}
	}

	// Check for cycles (using DFS)
	visited := make(map[string]bool)
	recStack := make(map[string]bool)

	var hasCycle func(name string) bool
	hasCycle = func(name string) bool {
		visited[name] = true
		recStack[name] = true

		stage := p.stages[name]
		for _, dep := range stage.Dependencies() {
			if !visited[dep] {
				if hasCycle(dep) {
					return true
				}
			} else if recStack[dep] {
				return true
			}
		}

		recStack[name] = false
		return false
	}

	for stageName := range p.stages {
		if !visited[stageName] {
			if hasCycle(stageName) {
				return fmt.Errorf("pipeline contains a cycle")
			}
		}
	}

	return nil
}

// PipelineResult represents the result of executing a complete pipeline
type PipelineResult struct {
	PipelineID   string
	Status       StageStatus // Overall status
	StageResults map[string]*StageResult
	Error        error
	Duration     time.Duration
	StartedAt    time.Time
	EndedAt      time.Time
}

// NewPipelineResult creates a new pipeline result
func NewPipelineResult(pipelineID string) *PipelineResult {
	return &PipelineResult{
		PipelineID:   pipelineID,
		Status:       StagePending,
		StageResults: make(map[string]*StageResult),
		StartedAt:    time.Now(),
	}
}

// AddStageResult adds a stage result
func (pr *PipelineResult) AddStageResult(result *StageResult) {
	pr.StageResults[result.StageName] = result
}

// GetStageResult retrieves a stage result
func (pr *PipelineResult) GetStageResult(stageName string) (*StageResult, bool) {
	result, exists := pr.StageResults[stageName]
	return result, exists
}

// Success marks pipeline as successful
func (pr *PipelineResult) Success() {
	pr.Status = StageSuccess
	pr.EndedAt = time.Now()
	pr.Duration = pr.EndedAt.Sub(pr.StartedAt)
}

// Fail marks pipeline as failed
func (pr *PipelineResult) Fail(err error) {
	pr.Status = StageFailed
	pr.Error = err
	pr.EndedAt = time.Now()
	pr.Duration = pr.EndedAt.Sub(pr.StartedAt)
}

// IsSuccess returns true if pipeline succeeded
func (pr *PipelineResult) IsSuccess() bool {
	return pr.Status == StageSuccess
}

// FailureCount returns number of failed stages
func (pr *PipelineResult) FailureCount() int {
	count := 0
	for _, result := range pr.StageResults {
		if result.IsFailed() {
			count++
		}
	}
	return count
}

// SuccessCount returns number of successful stages
func (pr *PipelineResult) SuccessCount() int {
	count := 0
	for _, result := range pr.StageResults {
		if result.IsSuccess() {
			count++
		}
	}
	return count
}
