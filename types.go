package agenticgo

import (
	"context"
	"time"
)

type ModelRequest struct {
	Model        string         `json:"model"`
	SystemPrompt string         `json:"system_prompt"`
	Input        string         `json:"input"`
	Tools        []ToolSpec     `json:"tools,omitempty"`
	ToolChoice   any            `json:"tool_choice,omitempty"`
	ToolResults  []ToolResult   `json:"tool_results,omitempty"`
	Metadata     map[string]any `json:"metadata,omitempty"`
	TraceID      string         `json:"trace_id,omitempty"`
}

type ModelResponse struct {
	Content   string         `json:"content"`
	ToolCalls []ToolCall     `json:"tool_calls,omitempty"`
	Metadata  map[string]any `json:"metadata,omitempty"`
	TraceID   string         `json:"trace_id,omitempty"`
}

type ModelService interface {
	Generate(context.Context, ModelRequest) (ModelResponse, error)
}

type StreamingModelService interface {
	ModelService
	Stream(context.Context, ModelRequest) (StreamReader, error)
}

type ToolSpec struct {
	Name        string `json:"name"`
	Description string `json:"description,omitempty"`
	Parameters  any    `json:"parameters,omitempty"`
}

type ToolCall struct {
	Name      string `json:"name"`
	Arguments string `json:"arguments,omitempty"`
}

type ToolCallDelta struct {
	Index          int    `json:"index"`
	ID             string `json:"id,omitempty"`
	Name           string `json:"name,omitempty"`
	ArgumentsDelta string `json:"arguments_delta,omitempty"`
}

type StreamEventType string

const (
	StreamEventTextDelta      StreamEventType = "text_delta"
	StreamEventToolCallDelta  StreamEventType = "tool_call_delta"
	StreamEventReasoningDelta StreamEventType = "reasoning_delta"
	StreamEventMetadata       StreamEventType = "metadata"
	StreamEventFinish         StreamEventType = "finish"
)

type Usage struct {
	InputTokens  int `json:"input_tokens"`
	OutputTokens int `json:"output_tokens"`
	TotalTokens  int `json:"total_tokens"`
}

type StreamChunk struct {
	Type          StreamEventType `json:"type"`
	Text          string          `json:"text,omitempty"`
	Reasoning     string          `json:"reasoning,omitempty"`
	ToolCallDelta *ToolCallDelta  `json:"tool_call_delta,omitempty"`
	FinishReason  string          `json:"finish_reason,omitempty"`
	Usage         *Usage          `json:"usage,omitempty"`
	Metadata      map[string]any  `json:"metadata,omitempty"`
	Provider      string          `json:"provider,omitempty"`
	Model         string          `json:"model,omitempty"`
	Done          bool            `json:"done,omitempty"`
}

type StreamReader interface {
	Next() (*StreamChunk, error)
	Close() error
}

type ToolResult struct {
	Name   string `json:"name"`
	Output string `json:"output,omitempty"`
	Error  string `json:"error,omitempty"`
}

type Tool interface {
	Spec() ToolSpec
	Execute(context.Context, map[string]any) (string, error)
}

type Memory interface {
	Load(context.Context, string) (string, error)
	Save(context.Context, string, string) error
}

type AgentConfig struct {
	Name         string         `json:"name"`
	Model        string         `json:"model"`
	SystemPrompt string         `json:"system_prompt"`
	Tools        []string       `json:"tools,omitempty"`
	ToolChoice   any            `json:"tool_choice,omitempty"`
	ToolPolicy   *ToolPolicy    `json:"tool_policy,omitempty"`
	Metadata     map[string]any `json:"metadata,omitempty"`
	TraceID      string         `json:"trace_id,omitempty"`
}

type ToolPolicy struct {
	MaxIterations   int           `json:"max_iterations,omitempty"`
	MaxAttempts     int           `json:"max_attempts,omitempty"`
	Backoff         time.Duration `json:"backoff,omitempty"`
	ContinueOnError bool          `json:"continue_on_error,omitempty"`
	Parallel        bool          `json:"parallel,omitempty"`
}

type RunOptions struct {
	Tools      []string       `json:"tools,omitempty"`
	ToolChoice any            `json:"tool_choice,omitempty"`
	ToolPolicy *ToolPolicy    `json:"tool_policy,omitempty"`
	Hooks      *Hooks         `json:"-"`
	Metadata   map[string]any `json:"metadata,omitempty"`
	TraceID    string         `json:"trace_id,omitempty"`
}

type RunResult struct {
	Agent       string         `json:"agent,omitempty"`
	Step        string         `json:"step,omitempty"`
	Output      string         `json:"output"`
	ToolCalls   []ToolCall     `json:"tool_calls,omitempty"`
	ToolResults []ToolResult   `json:"tool_results,omitempty"`
	Metadata    map[string]any `json:"metadata,omitempty"`
	TraceID     string         `json:"trace_id,omitempty"`
}
