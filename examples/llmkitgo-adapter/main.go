//go:build llmkitgo
// +build llmkitgo

package main

import (
	"context"
	"fmt"
	"log"

	"github.com/mexyusef/agenticgo"
	agkllm "github.com/mexyusef/agenticgo/adapters/llmkitgo"
	llmkit "github.com/mexyusef/llmkitgo"
)

func main() {
	client, err := llmkit.NewWithProvider("openai", llmkit.ProviderConfig{
		APIKey:  "replace-me",
		BaseURL: "https://api.openai.com/v1",
	})
	if err != nil {
		log.Fatal(err)
	}

	adapter := agkllm.New(client)
	agent, err := agenticgo.NewAgent(agenticgo.AgentConfig{
		Name:  "llmkit-agent",
		Model: "gpt-4o-mini",
	}, adapter)
	if err != nil {
		log.Fatal(err)
	}

	result, err := agent.Run(context.Background(), "Explain Go interfaces in 30 words.")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(result.Output)
}
