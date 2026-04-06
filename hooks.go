package agenticgo

import (
	"context"
	"time"
)

type Hooks struct {
	OnAgentStart    func(ctx context.Context, event AgentRunEvent)
	OnAgentEnd      func(ctx context.Context, event AgentRunEvent)
	OnWorkflowStart func(ctx context.Context, event WorkflowRunEvent)
	OnWorkflowEnd   func(ctx context.Context, event WorkflowRunEvent)
	OnStepStart     func(ctx context.Context, event WorkflowStepEvent)
	OnStepEnd       func(ctx context.Context, event WorkflowStepEvent)
}

type AgentRunEvent struct {
	Agent       string
	Input       string
	Output      string
	ToolCalls   []ToolCall
	ToolResults []ToolResult
	Metadata    map[string]any
	TraceID     string
	StartedAt   time.Time
	FinishedAt  time.Time
	Duration    time.Duration
	Err         error
}

type WorkflowRunEvent struct {
	Workflow   string
	Mode       WorkflowMode
	Steps      int
	StartedAt  time.Time
	FinishedAt time.Time
	Duration   time.Duration
	Err        error
}

type WorkflowStepEvent struct {
	Workflow   string
	Step       string
	Agent      string
	Output     string
	StartedAt  time.Time
	FinishedAt time.Time
	Duration   time.Duration
	Err        error
}

func mergeHooks(base Hooks, override Hooks) Hooks {
	if override.OnAgentStart != nil {
		base.OnAgentStart = override.OnAgentStart
	}
	if override.OnAgentEnd != nil {
		base.OnAgentEnd = override.OnAgentEnd
	}
	if override.OnWorkflowStart != nil {
		base.OnWorkflowStart = override.OnWorkflowStart
	}
	if override.OnWorkflowEnd != nil {
		base.OnWorkflowEnd = override.OnWorkflowEnd
	}
	if override.OnStepStart != nil {
		base.OnStepStart = override.OnStepStart
	}
	if override.OnStepEnd != nil {
		base.OnStepEnd = override.OnStepEnd
	}
	return base
}
