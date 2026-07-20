package planner

import "fmt"

// TaskNode is one unit of work in a decomposed plan. AgentType decides
// which specialized agent (code/data/file/web) picks it up in Phase 6 —
// the planner's only job is to say WHAT needs doing and in what order,
// not WHO does it or HOW.
type TaskNode struct {
	ID        string
	AgentType string
	Command   string
	DependsOn []string // IDs of nodes that must complete before this one
}

// DAG is a set of tasks plus their dependency edges. Kept as a plain
// slice + map (not a graph library) — the graphs here are small
// (single-digit nodes per task), so a hand-rolled structure stays
// readable without pulling in a dependency for something this size.
type DAG struct {
	Nodes map[string]TaskNode
}

func NewDAG() *DAG {
	return &DAG{Nodes: make(map[string]TaskNode)}
}

func (d *DAG) AddNode(n TaskNode) {
	d.Nodes[n.ID] = n
}

// Validate checks two things a DAG must never violate: every DependsOn
// reference points to a node that actually exists, and there are no
// cycles. Both are checked BEFORE the coordinator (Phase 6) ever tries
// to schedule anything — a cycle discovered mid-execution would mean
// some tasks wait forever for a dependency that waits for them.
func (d *DAG) Validate() error {
	for id, node := range d.Nodes {
		for _, dep := range node.DependsOn {
			if _, ok := d.Nodes[dep]; !ok {
				return fmt.Errorf("node %q depends on unknown node %q", id, dep)
			}
		}
	}

	if _, err := d.TopologicalOrder(); err != nil {
		return err
	}

	return nil
}

// TopologicalOrder returns task IDs in an order where every node comes
// after all of its dependencies — this is literally "the order the
// coordinator should run things in." Uses Kahn's algorithm: repeatedly
// pull nodes with zero remaining dependencies, which naturally detects
// a cycle if it ever runs out of zero-dependency nodes before every
// node is placed.
func (d *DAG) TopologicalOrder() ([]string, error) {
	inDegree := make(map[string]int)
	for id := range d.Nodes {
		inDegree[id] = 0
	}
	for _, node := range d.Nodes {
		for range node.DependsOn {
			inDegree[node.ID]++
		}
	}

	var queue []string
	for id, deg := range inDegree {
		if deg == 0 {
			queue = append(queue, id)
		}
	}

	var order []string
	for len(queue) > 0 {
		id := queue[0]
		queue = queue[1:]
		order = append(order, id)

		for _, node := range d.Nodes {
			for _, dep := range node.DependsOn {
				if dep == id {
					inDegree[node.ID]--
					if inDegree[node.ID] == 0 {
						queue = append(queue, node.ID)
					}
				}
			}
		}
	}

	if len(order) != len(d.Nodes) {
		return nil, fmt.Errorf("cycle detected: only resolved %d of %d nodes", len(order), len(d.Nodes))
	}

	return order, nil
}