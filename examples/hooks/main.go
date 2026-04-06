package main

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/mexyusef/agenticgo"
)

type staticModel struct{}

func (staticModel) Generate(_ context.Context, req agenticgo.ModelRequest) (agenticgo.ModelResponse, error) {
	return agenticgo.ModelResponse{Content: "answer: " + req.Input}, nil
}

func main() {
	agent, err := agenticgo.NewAgent(agenticgo.AgentConfig{
		Name:  "hooked-agent",
		Model: "mock:model",
	}, staticModel{})
	if err != nil {
		log.Fatal(err)
	}

	agent.WithHooks(agenticgo.Hooks{
		OnAgentStart: func(_ context.Context, event agenticgo.AgentRunEvent) {
			fmt.Printf("agent %s started at %s\n", event.Agent, event.StartedAt.Format(time.RFC3339))
		},
		OnAgentEnd: func(_ context.Context, event agenticgo.AgentRunEvent) {
			fmt.Printf("agent %s finished in %s (err=%v)\n", event.Agent, event.Duration, event.Err)
		},
	})

	result, err := agent.Run(context.Background(), "hello")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(result.Output)
}
