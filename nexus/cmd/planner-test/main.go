package main

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/shreyaabaranwal/nexus/internal/planner"
)

func main() {
	provider := planner.NewOllamaProvider("http://localhost:11434", "deepseek-coder:6.7b")

	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	task := "Analyze the logs in the workspace, find the error, write a fix, and run the tests."

	fmt.Printf("decomposing task: %q\n", task)
	fmt.Println("(this may take a few seconds — local model inference)")

	dag, err := planner.Decompose(ctx, provider, task)
	if err != nil {
		log.Fatalf("decomposition failed: %v", err)
	}

	fmt.Printf("\ndecomposition succeeded — %d nodes\n", len(dag.Nodes))

	order, err := dag.TopologicalOrder()
	if err != nil {
		log.Fatalf("expected valid topological order, got: %v", err)
	}

	fmt.Println("\nexecution order:")
	for _, id := range order {
		node := dag.Nodes[id]
		fmt.Printf("  [%s] %s -> %s (depends on: %v)\n", node.AgentType, node.ID, node.Command, node.DependsOn)
	}
}