package agenticgo

import (
	"context"
	"fmt"
	"strings"
	"testing"
)

type toolLoopModel struct {
	calls int
}

func (m *toolLoopModel) Generate(_ context.Context, req ModelRequest) (ModelResponse, error) {
	m.calls++
	if m.calls == 1 {
		return ModelResponse{
			ToolCalls: []ToolCall{{Name: "lookup", Arguments: `{"query":"go"}`}},
		}, nil
	}
	if !strings.Contains(req.Input, "Tool results (round 1):") {
		return ModelResponse{Content: "missing tool results"}, nil
	}
	return ModelResponse{Content: "done"}, nil
}

type lookupTool struct {
	calls int
}

func (t *lookupTool) Spec() ToolSpec {
	return ToolSpec{Name: "lookup", Description: "lookup data"}
}

func (t *lookupTool) Execute(_ context.Context, args map[string]any) (string, error) {
	t.calls++
	return fmt.Sprintf("query=%v", args["query"]), nil
}

func TestAgentToolLoop(t *testing.T) {
	model := &toolLoopModel{}
	tool := &lookupTool{}
	agent, err := NewAgent(AgentConfig{
		Name:  "researcher",
		Model: "mock:model",
	}, model, tool)
	if err != nil {
		t.Fatalf("NewAgent() error = %v", err)
	}

	result, err := agent.Run(context.Background(), "hello")
	if err != nil {
		t.Fatalf("Run() error = %v", err)
	}
	if result.Output != "done" {
		t.Fatalf("unexpected result %#v", result)
	}
	if len(result.ToolResults) != 1 {
		t.Fatalf("expected 1 tool result, got %#v", result.ToolResults)
	}
	if tool.calls != 1 {
		t.Fatalf("expected tool to run once, got %d", tool.calls)
	}
}

type retryTool struct {
	failures int
	calls    int
}

func (t *retryTool) Spec() ToolSpec {
	return ToolSpec{Name: "unstable"}
}

func (t *retryTool) Execute(_ context.Context, _ map[string]any) (string, error) {
	t.calls++
	if t.calls <= t.failures {
		return "", fmt.Errorf("transient error")
	}
	return "ok", nil
}

type singleToolModel struct {
	calls int
}

func (m *singleToolModel) Generate(_ context.Context, req ModelRequest) (ModelResponse, error) {
	m.calls++
	if m.calls == 1 {
		return ModelResponse{ToolCalls: []ToolCall{{Name: "unstable", Arguments: `{}`}}}, nil
	}
	return ModelResponse{Content: "final"}, nil
}

func TestAgentToolRetry(t *testing.T) {
	model := &singleToolModel{}
	tool := &retryTool{failures: 1}
	agent, err := NewAgent(AgentConfig{
		Name:  "retry-agent",
		Model: "mock:model",
	}, model, tool)
	if err != nil {
		t.Fatalf("NewAgent() error = %v", err)
	}

	result, err := agent.RunWithOptions(context.Background(), "hello", &RunOptions{
		ToolPolicy: &ToolPolicy{
			MaxIterations: 2,
			MaxAttempts:   2,
			Backoff:       0,
		},
	})
	if err != nil {
		t.Fatalf("RunWithOptions() error = %v", err)
	}
	if result.Output != "final" {
		t.Fatalf("unexpected result %#v", result)
	}
	if tool.calls != 2 {
		t.Fatalf("expected 2 tool attempts, got %d", tool.calls)
	}
}
