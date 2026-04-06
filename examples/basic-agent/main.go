package main

import (
	"context"
	"fmt"
	"log"

	"github.com/mexyusef/agenticgo"
)

type staticModel struct{}

func (staticModel) Generate(_ context.Context, req agenticgo.ModelRequest) (agenticgo.ModelResponse, error) {
	return agenticgo.ModelResponse{Content: "answer: " + req.Input}, nil
}

func main() {
	agent, err := agenticgo.NewAgent(agenticgo.AgentConfig{
		Name:         "researcher",
		Model:        "mock:model",
		SystemPrompt: "You research topics",
	}, staticModel{})
	if err != nil {
		log.Fatal(err)
	}

	result, err := agent.Run(context.Background(), "hello")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(result.Output)
}
