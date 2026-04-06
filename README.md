# AgenticGo

AgenticGo is a focused, production‑minded runtime for agents and workflows built on a narrow model‑service boundary.
It keeps orchestration and tool wiring in this repo, while leaving model transport and provider details to lower layers such as `llmkitgo`.

The core runtime is **dependency‑free**. Optional model adapters are gated behind build tags.

## Core Features
- **Agent runtime** with tool loop, retries, and exponential backoff
- **Agent config** with per‑run overrides (tools, tool choice, policy, hooks, metadata, trace ID)
- **Tool registry + allowlist** — tools passed at construction, `AgentConfig.Tools` acts as an allowlist
- **Automatic tool execution with retries** — configurable max attempts, backoff, continue‑on‑error, parallel execution
- **Workflow orchestration** — sequential, parallel, and DAG modes with cycle detection
- **Optional streaming** via `StreamingModelService` with hooked stream wrapper
- **Agent/workflow hooks** for structured telemetry (start/end callbacks with timing and error info)
- **Optional memory** via `Memory` interface (load/save per agent session)
- **Structured error system** — typed error codes (`ErrInvalidArgument`, `ErrToolFailure`, `ErrWorkflowFailure`, etc.) with `errors.Is`/`errors.As` support
- **Narrow `ModelService` interface** — single‑method interface for easy adapters

## Install

```bash
go get github.com/mexyusef/agenticgo
```

Requires Go 1.25+.

## Quick Start
```go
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
```

## Using llmkitgo

1. Build with the tag `llmkitgo` to enable the adapter.
2. Import `github.com/mexyusef/agenticgo/adapters/llmkitgo` and wrap a `*llmkitgo.Client`.
3. The adapter implements both `ModelService` and `StreamingModelService`.

```bash
go run -tags llmkitgo ./examples/llmkitgo-adapter
```

Keep provider config and transport concerns inside `llmkitgo`.

## Examples

See `examples/README.md` for runnable examples:

| Example | Description |
|---|---|
| `basic-agent` | Minimal agent with a mock model |
| `tool-loop` | Agent with tool calling and result feedback |
| `workflow` | Sequential workflow (researcher → writer) |
| `workflow-dag` | DAG workflow with dependency resolution |
| `workflow-parallel` | Parallel workflow (concurrent steps) |
| `hooks` | Agent with telemetry hooks |
| `streaming` | Streaming agent with `StreamingModelService` |
| `llmkitgo-adapter` | Real llmkitgo client wrapped as adapter (requires `-tags llmkitgo`) |

## License

MIT. See `LICENSE`.
