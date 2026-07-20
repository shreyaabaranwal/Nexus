package planner

import (
	"context"
	"encoding/json"
	"fmt"
)

// LLMProvider is the interface any model backend must satisfy — OpenAI,
// Anthropic, Ollama, or a local model. Keeping this abstract means
// decompose.go doesn't hard-couple the planner to one vendor's SDK;
// swapping providers later is a config change, not a rewrite.
type LLMProvider interface {
	Complete(ctx context.Context, systemPrompt, userPrompt string) (string, error)
}

// llmTaskNode mirrors TaskNode but with JSON tags — kept separate from
// TaskNode itself so the planner's internal type isn't dictated by
// whatever shape the LLM happens to return.
type llmTaskNode struct {
	ID        string   `json:"id"`
	AgentType string   `json:"agent_type"`
	Command   string   `json:"command"`
	DependsOn []string `json:"depends_on"`
}

const decomposeSystemPrompt = `You are a task decomposition engine for NEXUS, a secure AI agent execution platform.

Given a user's task, break it into a sequence of atomic subtasks. Each subtask must be assigned to exactly one agent type: "code-agent", "data-agent", "file-agent", or "web-agent".

CRITICAL RULES:
- Always respond with a JSON ARRAY, even if there is only one subtask. Never respond with a single JSON object.
- Break multi-step tasks into MULTIPLE separate nodes. Do not collapse several distinct actions (e.g. "find the bug" and "fix the bug" and "run tests") into one node.
- Respond with ONLY the JSON array, no other text, no markdown code fences, no explanation before or after.

Each element must have this exact shape:
{"id": "short_snake_case_id", "agent_type": "code-agent", "command": "human-readable description", "depends_on": ["id_of_prerequisite_task"]}

EXAMPLE

Task: "Analyze the logs, find the error, write a fix, and run the tests."

Correct response:
[
  {"id": "parse_logs", "agent_type": "data-agent", "command": "Read and parse the log files in the workspace", "depends_on": []},
  {"id": "identify_error", "agent_type": "data-agent", "command": "Analyze parsed logs to locate the root-cause error", "depends_on": ["parse_logs"]},
  {"id": "write_fix", "agent_type": "code-agent", "command": "Write a code fix addressing the identified error", "depends_on": ["identify_error"]},
  {"id": "run_tests", "agent_type": "code-agent", "command": "Run the test suite to confirm the fix works", "depends_on": ["write_fix"]}
]

Notice each distinct action became its own node, in dependency order. Follow this same pattern: one node per distinct action, not one node per task.`

// Decompose turns a natural-language task into a validated DAG. This is
// the ONLY function in this package that talks to an LLM — everything
// downstream (DAG, TopologicalOrder) is pure Go and was already proven
// independently of any model call.
func Decompose(ctx context.Context, provider LLMProvider, task string) (*DAG, error) {
	raw, err := provider.Complete(ctx, decomposeSystemPrompt, task)
	if err != nil {
		return nil, fmt.Errorf("llm completion failed: %w", err)
	}
var nodes []llmTaskNode
	if err := json.Unmarshal([]byte(raw), &nodes); err != nil {
		// Small local models sometimes return a single task object
		// instead of an array, even when explicitly told to return an
		// array — especially for tasks the model interprets as a
		// single step. Fall back to parsing as one node before giving
		// up entirely.
		var single llmTaskNode
		if singleErr := json.Unmarshal([]byte(raw), &single); singleErr != nil {
			return nil, fmt.Errorf("failed to parse LLM response as JSON array or object: %w (raw: %s)", err, raw)
		}
		nodes = []llmTaskNode{single}
	}

	if len(nodes) == 0 {
		return nil, fmt.Errorf("llm returned zero tasks for input: %q", task)
	}

	d := NewDAG()
	for _, n := range nodes {
		if n.ID == "" || n.AgentType == "" || n.Command == "" {
			return nil, fmt.Errorf("llm returned an incomplete task node: %+v", n)
		}
		d.AddNode(TaskNode{
			ID:        n.ID,
			AgentType: n.AgentType,
			Command:   n.Command,
			DependsOn: n.DependsOn,
		})
	}

	// This is exactly why dag.go's Validate() exists as a separate,
	// already-tested function — an LLM can hallucinate a dependency on
	// a task ID it never actually created, or (rarely) loop back on
	// itself. Validate catches both before this DAG ever reaches the
	// coordinator.
	if err := d.Validate(); err != nil {
		return nil, fmt.Errorf("llm produced an invalid DAG: %w", err)
	}

	return d, nil
}