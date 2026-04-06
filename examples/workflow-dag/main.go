package main

import (
	"context"
	"fmt"
	"log"

	"github.com/mexyusef/agenticgo"
)

type staticModel struct {
	prefix string
}

func (m staticModel) Generate(_ context.Context, req agenticgo.ModelRequest) (agenticgo.ModelResponse, error) {
	return agenticgo.ModelResponse{Content: m.prefix + ": " + req.Input}, nil
}

func main() {
	researcher, err := agenticgo.NewAgent(agenticgo.AgentConfig{
		Name:  "researcher",
		Model: "mock:researcher",
	}, staticModel{prefix: "research"})
	if err != nil {
		log.Fatal(err)
	}
	editor, err := agenticgo.NewAgent(agenticgo.AgentConfig{
		Name:  "editor",
		Model: "mock:editor",
	}, staticModel{prefix: "edit"})
	if err != nil {
		log.Fatal(err)
	}
	writer, err := agenticgo.NewAgent(agenticgo.AgentConfig{
		Name:  "writer",
		Model: "mock:writer",
	}, staticModel{prefix: "write"})
	if err != nil {
		log.Fatal(err)
	}

	workflow, err := agenticgo.NewWorkflow("report_dag", agenticgo.DAG)
	if err != nil {
		log.Fatal(err)
	}
	if err := workflow.AddStep(agenticgo.WorkflowStep{Name: "research", Agent: researcher}); err != nil {
		log.Fatal(err)
	}
	if err := workflow.AddStep(agenticgo.WorkflowStep{Name: "edit", Agent: editor}); err != nil {
		log.Fatal(err)
	}
	if err := workflow.AddStep(agenticgo.WorkflowStep{
		Name:      "write",
		Agent:     writer,
		DependsOn: []string{"research", "edit"},
	}); err != nil {
		log.Fatal(err)
	}

	results, err := workflow.Run(context.Background(), "Go AI tooling")
	if err != nil {
		log.Fatal(err)
	}

	for _, result := range results {
		fmt.Printf("%s => %s\n", result.Step, result.Output)
	}
}
