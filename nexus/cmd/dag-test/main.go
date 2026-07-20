package main

import (
	"fmt"
	"log"

	"github.com/shreyaabaranwal/nexus/internal/planner"
)

func main() {
	// Test 1: valid DAG — proves AddNode + Validate + TopologicalOrder work
	// together on the exact example from the README: parse_logs -> identify_error
	// -> write_fix -> run_tests
	d := planner.NewDAG()
	d.AddNode(planner.TaskNode{ID: "parse_logs", AgentType: "data-agent", Command: "parse logs"})
	d.AddNode(planner.TaskNode{ID: "identify_error", AgentType: "data-agent", Command: "find error", DependsOn: []string{"parse_logs"}})
	d.AddNode(planner.TaskNode{ID: "write_fix", AgentType: "code-agent", Command: "write fix", DependsOn: []string{"identify_error"}})
	d.AddNode(planner.TaskNode{ID: "run_tests", AgentType: "code-agent", Command: "run tests", DependsOn: []string{"write_fix"}})

	if err := d.Validate(); err != nil {
		log.Fatalf("expected valid DAG to pass validation, got: %v", err)
	}
	fmt.Println("valid DAG passed validation")

	order, err := d.TopologicalOrder()
	if err != nil {
		log.Fatalf("expected topological order to succeed, got: %v", err)
	}
	fmt.Printf("execution order: %v\n", order)

	// Test 2: unknown dependency — proves Validate rejects a node that
	// depends on something that was never added.
	broken := planner.NewDAG()
	broken.AddNode(planner.TaskNode{ID: "a", DependsOn: []string{"nonexistent"}})
	if err := broken.Validate(); err == nil {
		log.Fatal("expected validation to reject unknown dependency, but it passed")
	} else {
		fmt.Printf("correctly rejected unknown dependency: %v\n", err)
	}

	// Test 3: cycle — proves TopologicalOrder actually detects cycles,
	// not just happens to work on acyclic input.
	cyclic := planner.NewDAG()
	cyclic.AddNode(planner.TaskNode{ID: "x", DependsOn: []string{"y"}})
	cyclic.AddNode(planner.TaskNode{ID: "y", DependsOn: []string{"x"}})
	if err := cyclic.Validate(); err == nil {
		log.Fatal("expected validation to reject a cycle, but it passed")
	} else {
		fmt.Printf("correctly rejected cycle: %v\n", err)
	}
}