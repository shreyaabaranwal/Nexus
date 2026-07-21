package planner

import "testing"

func TestTopologicalOrder_LinearChain(t *testing.T) {
	d := NewDAG()
	d.AddNode(TaskNode{ID: "a"})
	d.AddNode(TaskNode{ID: "b", DependsOn: []string{"a"}})
	d.AddNode(TaskNode{ID: "c", DependsOn: []string{"b"}})

	order, err := d.TopologicalOrder()
	if err != nil {
		t.Fatalf("expected valid order, got error: %v", err)
	}

	pos := map[string]int{}
	for i, id := range order {
		pos[id] = i
	}
	if pos["a"] > pos["b"] || pos["b"] > pos["c"] {
		t.Errorf("expected order a, b, c — got %v", order)
	}
}

func TestValidate_DetectsCycle(t *testing.T) {
	d := NewDAG()
	d.AddNode(TaskNode{ID: "x", DependsOn: []string{"y"}})
	d.AddNode(TaskNode{ID: "y", DependsOn: []string{"x"}})

	if err := d.Validate(); err == nil {
		t.Error("expected cycle to be detected, got no error")
	}
}

func TestValidate_DetectsUnknownDependency(t *testing.T) {
	d := NewDAG()
	d.AddNode(TaskNode{ID: "a", DependsOn: []string{"nonexistent"}})

	if err := d.Validate(); err == nil {
		t.Error("expected unknown dependency to be rejected, got no error")
	}
}

func TestValidate_AcceptsValidDAG(t *testing.T) {
	d := NewDAG()
	d.AddNode(TaskNode{ID: "a"})
	d.AddNode(TaskNode{ID: "b", DependsOn: []string{"a"}})

	if err := d.Validate(); err != nil {
		t.Errorf("expected valid DAG to pass, got error: %v", err)
	}
}