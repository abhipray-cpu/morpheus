package dag

import (
	"fmt"
)

// DAG represents a Directed Acyclic Graph for pipeline dependencies
type DAG struct {
	nodes map[string]*Node
	edges map[string][]string // adjacency list: node -> [dependencies]
}

// Node represents a vertex in the DAG
type Node struct {
	ID       string
	Metadata any
}

// NewDAG creates a new DAG
func NewDAG() *DAG {
	return &DAG{
		nodes: make(map[string]*Node),
		edges: make(map[string][]string),
	}
}

// AddNode adds a node to the DAG
func (d *DAG) AddNode(id string, metadata any) error {
	if _, exists := d.nodes[id]; exists {
		return fmt.Errorf("node %s already exists", id)
	}
	d.nodes[id] = &Node{
		ID:       id,
		Metadata: metadata,
	}
	d.edges[id] = make([]string, 0)
	return nil
}

// AddEdge adds a dependency edge (from -> to means from depends on to)
func (d *DAG) AddEdge(from, to string) error {
	if _, exists := d.nodes[from]; !exists {
		return fmt.Errorf("node %s does not exist", from)
	}
	if _, exists := d.nodes[to]; !exists {
		return fmt.Errorf("node %s does not exist", to)
	}

	// Check if edge already exists
	for _, dep := range d.edges[from] {
		if dep == to {
			return fmt.Errorf("edge from %s to %s already exists", from, to)
		}
	}

	d.edges[from] = append(d.edges[from], to)
	return nil
}

// GetDependencies returns all dependencies of a node
func (d *DAG) GetDependencies(id string) ([]string, error) {
	deps, exists := d.edges[id]
	if !exists {
		return nil, fmt.Errorf("node %s does not exist", id)
	}
	// Return a copy
	result := make([]string, len(deps))
	copy(result, deps)
	return result, nil
}

// GetNode retrieves a node by ID
func (d *DAG) GetNode(id string) (*Node, error) {
	node, exists := d.nodes[id]
	if !exists {
		return nil, fmt.Errorf("node %s does not exist", id)
	}
	return node, nil
}

// HasCycle detects if the DAG contains a cycle
func (d *DAG) HasCycle() bool {
	visited := make(map[string]bool)
	recStack := make(map[string]bool)

	var hasCycle func(id string) bool
	hasCycle = func(id string) bool {
		visited[id] = true
		recStack[id] = true

		for _, dep := range d.edges[id] {
			if !visited[dep] {
				if hasCycle(dep) {
					return true
				}
			} else if recStack[dep] {
				return true
			}
		}

		recStack[id] = false
		return false
	}

	for nodeID := range d.nodes {
		if !visited[nodeID] {
			if hasCycle(nodeID) {
				return true
			}
		}
	}

	return false
}

// TopologicalSort performs topological sort on the DAG
// Returns layers where each layer contains nodes that can be executed in parallel
func (d *DAG) TopologicalSort() ([][]string, error) {
	if d.HasCycle() {
		return nil, fmt.Errorf("DAG contains a cycle")
	}

	// Calculate in-degree (number of dependencies)
	inDegree := make(map[string]int)
	for nodeID := range d.nodes {
		inDegree[nodeID] = len(d.edges[nodeID])
	}

	// Find all nodes with no dependencies
	queue := make([]string, 0)
	for nodeID, degree := range inDegree {
		if degree == 0 {
			queue = append(queue, nodeID)
		}
	}

	var layers [][]string
	processed := make(map[string]bool)

	for len(queue) > 0 {
		// Current layer contains all nodes that can be executed in parallel
		currentLayer := make([]string, len(queue))
		copy(currentLayer, queue)
		layers = append(layers, currentLayer)

		// Mark as processed and find next layer
		newQueue := make([]string, 0)
		for _, nodeID := range queue {
			processed[nodeID] = true

			// Find all nodes that depend on this node
			for otherID, deps := range d.edges {
				if processed[otherID] {
					continue
				}

				// Reduce in-degree for dependent nodes
				for _, dep := range deps {
					if dep == nodeID {
						inDegree[otherID]--
						if inDegree[otherID] == 0 {
							newQueue = append(newQueue, otherID)
						}
						break
					}
				}
			}
		}

		queue = newQueue
	}

	// Verify all nodes were processed
	if len(processed) != len(d.nodes) {
		return nil, fmt.Errorf("failed to process all nodes (cycle detected)")
	}

	return layers, nil
}

// GetAllDependencies recursively gets all dependencies of a node
func (d *DAG) GetAllDependencies(id string) ([]string, error) {
	if _, exists := d.nodes[id]; !exists {
		return nil, fmt.Errorf("node %s does not exist", id)
	}

	visited := make(map[string]bool)
	var result []string

	var walk func(nodeID string)
	walk = func(nodeID string) {
		if visited[nodeID] {
			return
		}
		visited[nodeID] = true

		for _, dep := range d.edges[nodeID] {
			if !visited[dep] {
				result = append(result, dep)
				walk(dep)
			}
		}
	}

	walk(id)
	return result, nil
}

// NodeCount returns number of nodes in DAG
func (d *DAG) NodeCount() int {
	return len(d.nodes)
}

// EdgeCount returns number of edges in DAG
func (d *DAG) EdgeCount() int {
	count := 0
	for _, deps := range d.edges {
		count += len(deps)
	}
	return count
}
