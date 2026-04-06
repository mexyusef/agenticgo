package agenticgo

import (
	"context"
	"testing"
)

func TestAgentRun(t *testing.T) {
	agent, err := NewAgent(AgentConfig{
		Name:         "researcher",
		Model:        "mock:model",
		SystemPrompt: "You research topics",
	}, staticModelService{prefix: "answer"})
	if err != nil {
		t.Fatalf("NewAgent() error = %v", err)
	}

	result, err := agent.Run(context.Background(), "hello")
	if err != nil {
		t.Fatalf("Run() error = %v", err)
	}
	if result.Output != "answer: hello" {
		t.Fatalf("unexpected result %#v", result)
	}
}

type staticModelService struct {
	prefix string
}

func (s staticModelService) Generate(_ context.Context, req ModelRequest) (ModelResponse, error) {
	return ModelResponse{Content: s.prefix + ": " + req.Input}, nil
}
