package dag_test

import (
	"testing"

	"github.com/abhipray-cpu/morpheus/pkg/adapter/pipeline/dag"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestDAG_AddNode_Success(t *testing.T) {
	d := dag.NewDAG()

	err := d.AddNode("stage1", "metadata1")
	require.NoError(t, err)

	assert.Equal(t, 1, d.NodeCount())
}

func TestDAG_AddNode_Duplicate_Error(t *testing.T) {
	d := dag.NewDAG()
	d.AddNode("stage1", "metadata1")

	err := d.AddNode("stage1", "metadata2")
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "already exists")
}

func TestDAG_AddEdge_Success(t *testing.T) {
	d := dag.NewDAG()
	d.AddNode("stage1", nil)
	d.AddNode("stage2", nil)

	err := d.AddEdge("stage2", "stage1")
	require.NoError(t, err)

	assert.Equal(t, 1, d.EdgeCount())
}

func TestDAG_AddEdge_NonExistentNode_Error(t *testing.T) {
	d := dag.NewDAG()
	d.AddNode("stage1", nil)

	err := d.AddEdge("stage2", "stage1")
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "does not exist")
}

func TestDAG_AddEdge_Duplicate_Error(t *testing.T) {
	d := dag.NewDAG()
	d.AddNode("stage1", nil)
	d.AddNode("stage2", nil)
	d.AddEdge("stage2", "stage1")

	err := d.AddEdge("stage2", "stage1")
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "already exists")
}

func TestDAG_GetDependencies_Success(t *testing.T) {
	d := dag.NewDAG()
	d.AddNode("stage1", nil)
	d.AddNode("stage2", nil)
	d.AddNode("stage3", nil)
	d.AddEdge("stage1", "stage2")
	d.AddEdge("stage1", "stage3")

	deps, err := d.GetDependencies("stage1")
	require.NoError(t, err)

	assert.Len(t, deps, 2)
	assert.Contains(t, deps, "stage2")
	assert.Contains(t, deps, "stage3")
}

func TestDAG_GetDependencies_NoNode_Error(t *testing.T) {
	d := dag.NewDAG()

	_, err := d.GetDependencies("nonexistent")
	assert.Error(t, err)
}

func TestDAG_HasCycle_NoCycle(t *testing.T) {
	d := dag.NewDAG()
	d.AddNode("stage1", nil)
	d.AddNode("stage2", nil)
	d.AddNode("stage3", nil)
	d.AddEdge("stage1", "stage2")
	d.AddEdge("stage2", "stage3")

	assert.False(t, d.HasCycle())
}

func TestDAG_HasCycle_WithCycle(t *testing.T) {
	d := dag.NewDAG()
	d.AddNode("stage1", nil)
	d.AddNode("stage2", nil)
	d.AddNode("stage3", nil)
	d.AddEdge("stage1", "stage2")
	d.AddEdge("stage2", "stage3")
	d.AddEdge("stage3", "stage1")

	assert.True(t, d.HasCycle())
}

func TestDAG_TopologicalSort_LinearDependency(t *testing.T) {
	d := dag.NewDAG()
	d.AddNode("stage1", nil)
	d.AddNode("stage2", nil)
	d.AddNode("stage3", nil)
	d.AddEdge("stage2", "stage1")
	d.AddEdge("stage3", "stage2")

	layers, err := d.TopologicalSort()
	require.NoError(t, err)

	// Should have 3 layers: [stage1], [stage2], [stage3]
	assert.Len(t, layers, 3)
	assert.Contains(t, layers[0], "stage1")
	assert.Contains(t, layers[1], "stage2")
	assert.Contains(t, layers[2], "stage3")
}

func TestDAG_TopologicalSort_ParallelExecution(t *testing.T) {
	d := dag.NewDAG()
	d.AddNode("validate", nil)
	d.AddNode("enrich1", nil)
	d.AddNode("enrich2", nil)
	d.AddNode("merge", nil)

	// validate must run first
	d.AddEdge("enrich1", "validate")
	d.AddEdge("enrich2", "validate")
	// merge depends on both enrichments
	d.AddEdge("merge", "enrich1")
	d.AddEdge("merge", "enrich2")

	layers, err := d.TopologicalSort()
	require.NoError(t, err)

	// Should have 3 layers: [validate], [enrich1, enrich2], [merge]
	assert.Len(t, layers, 3)
	assert.Contains(t, layers[0], "validate")

	// enrich1 and enrich2 should be in same layer (can run in parallel)
	assert.Len(t, layers[1], 2)
	assert.Contains(t, layers[1], "enrich1")
	assert.Contains(t, layers[1], "enrich2")

	assert.Contains(t, layers[2], "merge")
}

func TestDAG_TopologicalSort_WithCycle_Error(t *testing.T) {
	d := dag.NewDAG()
	d.AddNode("stage1", nil)
	d.AddNode("stage2", nil)
	d.AddEdge("stage1", "stage2")
	d.AddEdge("stage2", "stage1")

	_, err := d.TopologicalSort()
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "cycle")
}

func TestDAG_GetAllDependencies_Recursive(t *testing.T) {
	d := dag.NewDAG()
	d.AddNode("stage1", nil)
	d.AddNode("stage2", nil)
	d.AddNode("stage3", nil)
	d.AddNode("stage4", nil)

	d.AddEdge("stage2", "stage1")
	d.AddEdge("stage3", "stage2")
	d.AddEdge("stage4", "stage3")

	// stage4 depends on stage3, which depends on stage2, which depends on stage1
	deps, err := d.GetAllDependencies("stage4")
	require.NoError(t, err)

	assert.Len(t, deps, 3)
	assert.Contains(t, deps, "stage3")
	assert.Contains(t, deps, "stage2")
	assert.Contains(t, deps, "stage1")
}

func TestDAG_GetNode_Success(t *testing.T) {
	d := dag.NewDAG()
	d.AddNode("stage1", "test metadata")

	node, err := d.GetNode("stage1")
	require.NoError(t, err)

	assert.Equal(t, "stage1", node.ID)
	assert.Equal(t, "test metadata", node.Metadata)
}

func TestDAG_GetNode_NotFound(t *testing.T) {
	d := dag.NewDAG()

	_, err := d.GetNode("nonexistent")
	assert.Error(t, err)
}

func TestDAG_ComplexPipeline(t *testing.T) {
	// Real-world pipeline example:
	// validate -> (enrich_customer || enrich_product) -> transform -> (format_json || format_xml)
	d := dag.NewDAG()

	stages := []string{"validate", "enrich_customer", "enrich_product", "transform", "format_json", "format_xml"}
	for _, stage := range stages {
		d.AddNode(stage, stage)
	}

	// Dependencies
	d.AddEdge("enrich_customer", "validate")
	d.AddEdge("enrich_product", "validate")
	d.AddEdge("transform", "enrich_customer")
	d.AddEdge("transform", "enrich_product")
	d.AddEdge("format_json", "transform")
	d.AddEdge("format_xml", "transform")

	// Verify no cycles
	assert.False(t, d.HasCycle())

	// Get execution plan
	layers, err := d.TopologicalSort()
	require.NoError(t, err)

	// Layer 0: validate
	// Layer 1: enrich_customer, enrich_product (parallel)
	// Layer 2: transform
	// Layer 3: format_json, format_xml (parallel)
	assert.Len(t, layers, 4)
	assert.Len(t, layers[1], 2) // enrich stages in parallel
	assert.Len(t, layers[3], 2) // format stages in parallel
}
