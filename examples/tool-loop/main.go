package main

import (
	"context"
	"fmt"
	"log"

	"github.com/mexyusef/agenticgo"
)

type toolLoopModel struct{}

func (toolLoopModel) Generate(_ context.Context, req agenticgo.ModelRequest) (agenticgo.ModelResponse, error) {
	if len(req.ToolResults) == 0 {
		return agenticgo.ModelResponse{
			ToolCalls: []agenticgo.ToolCall{
				{Name: "lookup", Arguments: `{"query":"gophers"}`},
			},
		}, nil
	}
	return agenticgo.ModelResponse{
		Content: "final: " + req.ToolResults[0].Output,
	}, nil
}

type lookupTool struct{}

func (lookupTool) Spec() agenticgo.ToolSpec {
	return agenticgo.ToolSpec{
		Name:        "lookup",
		Description: "returns a fake lookup result",
	}
}

func (lookupTool) Execute(_ context.Context, args map[string]any) (string, error) {
	return fmt.Sprintf("query=%v", args["query"]), nil
}

func main() {
	agent, err := agenticgo.NewAgent(agenticgo.AgentConfig{
		Name:  "tool-agent",
		Model: "mock:model",
	}, toolLoopModel{}, lookupTool{})
	if err != nil {
		log.Fatal(err)
	}

	result, err := agent.RunWithOptions(context.Background(), "find info", &agenticgo.RunOptions{
		ToolPolicy: &agenticgo.ToolPolicy{
			MaxIterations: 2,
			MaxAttempts:   2,
			Backoff:       0,
		},
	})
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println(result.Output)
}
