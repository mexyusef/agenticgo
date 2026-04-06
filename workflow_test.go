package agenticgo

import (
	"context"
	"testing"
)

func TestSequentialWorkflow(t *testing.T) {
	researcher, err := NewAgent(AgentConfig{
		Name:  "researcher",
		Model: "mock:researcher",
	}, staticModelService{prefix: "research"})
	if err != nil {
		t.Fatalf("NewAgent(researcher) error = %v", err)
	}
	writer, err := NewAgent(AgentConfig{
		Name:  "writer",
		Model: "mock:writer",
	}, staticModelService{prefix: "write"})
	if err != nil {
		t.Fatalf("NewAgent(writer) error = %v", err)
	}

	workflow, err := NewWorkflow("report_flow", Sequential)
	if err != nil {
		t.Fatalf("NewWorkflow() error = %v", err)
	}
	if err := workflow.AddStep(WorkflowStep{Name: "research", Agent: researcher}); err != nil {
		t.Fatalf("AddStep(research) error = %v", err)
	}
	if err := workflow.AddStep(WorkflowStep{Name: "write", Agent: writer}); err != nil {
		t.Fatalf("AddStep(write) error = %v", err)
	}

	results, err := workflow.Run(context.Background(), "Go AI tooling")
	if err != nil {
		t.Fatalf("Run() error = %v", err)
	}
	if len(results) != 2 {
		t.Fatalf("expected 2 results, got %#v", results)
	}
	if results[1].Output != "write: research: Go AI tooling" {
		t.Fatalf("unexpected final output %#v", results[1])
	}
}

func TestDAGWorkflow(t *testing.T) {
	researcher, _ := NewAgent(AgentConfig{Name: "researcher", Model: "mock:r"}, staticModelService{prefix: "research"})
	writer, _ := NewAgent(AgentConfig{Name: "writer", Model: "mock:w"}, staticModelService{prefix: "write"})

	workflow, err := NewWorkflow("report_flow", DAG)
	if err != nil {
		t.Fatalf("NewWorkflow() error = %v", err)
	}
	_ = workflow.AddStep(WorkflowStep{Name: "research", Agent: researcher})
	_ = workflow.AddStep(WorkflowStep{Name: "write", Agent: writer, DependsOn: []string{"research"}})

	results, err := workflow.Run(context.Background(), "Go AI tooling")
	if err != nil {
		t.Fatalf("Run() error = %v", err)
	}
	if len(results) != 2 {
		t.Fatalf("expected 2 results, got %#v", results)
	}
}
