package entity

import (
	"fmt"

	"github.com/abhipray-cpu/morpheus/pkg/domain/valueobject"
)

// ============================================================================
// Chain Transformer
// ============================================================================

// ChainTransformer applies transformers sequentially (pipe)
type ChainTransformer struct {
	transformers []Transformer
}

func NewChainTransformer(transformers ...Transformer) *ChainTransformer {
	return &ChainTransformer{transformers: transformers}
}

// Name returns the transformer name
func (t *ChainTransformer) Name() string {
	return "chain"
}

// Version returns the transformer version
func (t *ChainTransformer) Version() string {
	return "1.0.0"
}

// Description returns transformer description
func (t *ChainTransformer) Description() string {
	return "chain transformers sequentially"
}

// Category returns the transformer category
func (t *ChainTransformer) Category() string {
	return "composition"
}

// Validate checks if the input is valid for this transformer
func (t *ChainTransformer) Validate(input any) error {
	if input == nil {
		return valueobject.NewValidationError("input cannot be nil")
	}

	_, ok := input.(string)
	if !ok {
		return valueobject.NewValidationError("input must be string")
	}

	return nil
}

// Transform applies all transformers in sequence
func (t *ChainTransformer) Transform(ctx *TransformContext, input any) (any, error) {
	_, ok := input.(string)
	if !ok {
		return nil, valueobject.NewValidationError("input must be string")
	}

	current := input
	for _, transformer := range t.transformers {
		output, err := transformer.Transform(ctx, current)
		if err != nil {
			return nil, err
		}
		current = output
	}

	return current, nil
}

// ============================================================================
// Conditional Transformer
// ============================================================================

// ConditionFunc defines a condition function
type ConditionFunc func(input any) bool

// ConditionalTransformer applies different transformers based on a condition
type ConditionalTransformer struct {
	condition        ConditionFunc
	trueTransformer  Transformer
	falseTransformer Transformer
}

func NewConditionalTransformer(
	condition ConditionFunc,
	trueTransformer Transformer,
	falseTransformer Transformer,
) *ConditionalTransformer {
	return &ConditionalTransformer{
		condition:        condition,
		trueTransformer:  trueTransformer,
		falseTransformer: falseTransformer,
	}
}

// Name returns the transformer name
func (t *ConditionalTransformer) Name() string {
	return "conditional"
}

// Version returns the transformer version
func (t *ConditionalTransformer) Version() string {
	return "1.0.0"
}

// Description returns transformer description
func (t *ConditionalTransformer) Description() string {
	return "conditional transformer that applies one of two transformers"
}

// Category returns the transformer category
func (t *ConditionalTransformer) Category() string {
	return "composition"
}

// Validate checks if the input is valid for this transformer
func (t *ConditionalTransformer) Validate(input any) error {
	if input == nil {
		return valueobject.NewValidationError("input cannot be nil")
	}

	_, ok := input.(string)
	if !ok {
		return valueobject.NewValidationError("input must be string")
	}

	return nil
}

// Transform applies the appropriate transformer based on condition
func (t *ConditionalTransformer) Transform(ctx *TransformContext, input any) (any, error) {
	_, ok := input.(string)
	if !ok {
		return nil, valueobject.NewValidationError("input must be string")
	}

	if t.condition(input) {
		return t.trueTransformer.Transform(ctx, input)
	}
	return t.falseTransformer.Transform(ctx, input)
}

// ============================================================================
// Branch Transformer
// ============================================================================

// BranchTransformer applies multiple transformers in parallel (returns array)
type BranchTransformer struct {
	transformers []Transformer
}

func NewBranchTransformer(transformers ...Transformer) *BranchTransformer {
	return &BranchTransformer{transformers: transformers}
}

// Name returns the transformer name
func (t *BranchTransformer) Name() string {
	return "branch"
}

// Version returns the transformer version
func (t *BranchTransformer) Version() string {
	return "1.0.0"
}

// Description returns transformer description
func (t *BranchTransformer) Description() string {
	return fmt.Sprintf("branch into %d parallel transformers", len(t.transformers))
}

// Category returns the transformer category
func (t *BranchTransformer) Category() string {
	return "composition"
}

// Validate checks if the input is valid for this transformer
func (t *BranchTransformer) Validate(input any) error {
	if input == nil {
		return valueobject.NewValidationError("input cannot be nil")
	}

	_, ok := input.(string)
	if !ok {
		return valueobject.NewValidationError("input must be string")
	}

	return nil
}

// Transform applies all transformers and returns results as array
func (t *BranchTransformer) Transform(ctx *TransformContext, input any) (any, error) {
	_, ok := input.(string)
	if !ok {
		return nil, valueobject.NewValidationError("input must be string")
	}

	results := make([]any, len(t.transformers))
	for i, transformer := range t.transformers {
		output, err := transformer.Transform(ctx, input)
		if err != nil {
			return nil, err
		}
		results[i] = output
	}

	return results, nil
}

// ============================================================================
// Pipeline Transformer
// ============================================================================

// PipelineTransformer is an alias for ChainTransformer with a different name
type PipelineTransformer struct {
	transformers []Transformer
}

func NewPipelineTransformer(transformers ...Transformer) *PipelineTransformer {
	return &PipelineTransformer{transformers: transformers}
}

// Name returns the transformer name
func (t *PipelineTransformer) Name() string {
	return "pipeline"
}

// Version returns the transformer version
func (t *PipelineTransformer) Version() string {
	return "1.0.0"
}

// Description returns transformer description
func (t *PipelineTransformer) Description() string {
	return fmt.Sprintf("pipeline through %d transformers", len(t.transformers))
}

// Category returns the transformer category
func (t *PipelineTransformer) Category() string {
	return "composition"
}

// Validate checks if the input is valid for this transformer
func (t *PipelineTransformer) Validate(input any) error {
	if input == nil {
		return valueobject.NewValidationError("input cannot be nil")
	}

	_, ok := input.(string)
	if !ok {
		return valueobject.NewValidationError("input must be string")
	}

	return nil
}

// Transform applies all transformers in sequence (same as chain)
func (t *PipelineTransformer) Transform(ctx *TransformContext, input any) (any, error) {
	_, ok := input.(string)
	if !ok {
		return nil, valueobject.NewValidationError("input must be string")
	}

	current := input
	for _, transformer := range t.transformers {
		output, err := transformer.Transform(ctx, current)
		if err != nil {
			return nil, err
		}
		current = output
	}

	return current, nil
}
