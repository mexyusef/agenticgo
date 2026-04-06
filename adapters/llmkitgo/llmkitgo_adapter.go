//go:build llmkitgo
// +build llmkitgo

package llmkitgo

import (
	"context"

	"github.com/mexyusef/agenticgo"
	llmkit "github.com/mexyusef/llmkitgo"
)

type ClientAdapter struct {
	Client *llmkit.Client
}

func New(client *llmkit.Client) *ClientAdapter {
	return &ClientAdapter{Client: client}
}

func (a *ClientAdapter) Generate(ctx context.Context, req agenticgo.ModelRequest) (agenticgo.ModelResponse, error) {
	if a == nil || a.Client == nil {
		return agenticgo.ModelResponse{}, agenticgo.NewError("llmkitgo_generate", agenticgo.ErrInvalidArgument, "llmkitgo client is required")
	}
	messages := make([]llmkit.Message, 0, 2)
	if req.SystemPrompt != "" {
		messages = append(messages, llmkit.Message{Role: "system", Content: req.SystemPrompt})
	}
	messages = append(messages, llmkit.Message{Role: "user", Content: req.Input})

	llmReq := llmkit.Request{
		Model:      req.Model,
		Messages:   messages,
		Tools:      convertTools(req.Tools),
		ToolChoice: req.ToolChoice,
		Metadata:   req.Metadata,
		TraceID:    req.TraceID,
	}
	resp, err := a.Client.Chat(ctx, &llmReq)
	if err != nil {
		return agenticgo.ModelResponse{}, agenticgo.WrapError("llmkitgo_generate", agenticgo.ErrModelFailure, err, "llmkitgo chat failed")
	}
	return agenticgo.ModelResponse{
		Content:   resp.Content,
		ToolCalls: convertToolCalls(resp.ToolCalls),
		Metadata:  resp.Metadata,
		TraceID:   resp.TraceID,
	}, nil
}

func (a *ClientAdapter) Stream(ctx context.Context, req agenticgo.ModelRequest) (agenticgo.StreamReader, error) {
	if a == nil || a.Client == nil {
		return nil, agenticgo.NewError("llmkitgo_stream", agenticgo.ErrInvalidArgument, "llmkitgo client is required")
	}
	messages := make([]llmkit.Message, 0, 2)
	if req.SystemPrompt != "" {
		messages = append(messages, llmkit.Message{Role: "system", Content: req.SystemPrompt})
	}
	messages = append(messages, llmkit.Message{Role: "user", Content: req.Input})

	llmReq := llmkit.Request{
		Model:      req.Model,
		Messages:   messages,
		Tools:      convertTools(req.Tools),
		ToolChoice: req.ToolChoice,
		Metadata:   req.Metadata,
		TraceID:    req.TraceID,
	}
	stream, err := a.Client.Stream(ctx, &llmReq)
	if err != nil {
		return nil, agenticgo.WrapError("llmkitgo_stream", agenticgo.ErrModelFailure, err, "llmkitgo stream failed")
	}
	return &streamAdapter{inner: stream}, nil
}

func convertTools(specs []agenticgo.ToolSpec) []llmkit.Tool {
	if len(specs) == 0 {
		return nil
	}
	tools := make([]llmkit.Tool, 0, len(specs))
	for _, spec := range specs {
		if spec.Name == "" {
			continue
		}
		tools = append(tools, llmkit.Tool{
			Name:        spec.Name,
			Description: spec.Description,
			Parameters:  spec.Parameters,
		})
	}
	return tools
}

func convertToolCalls(calls []llmkit.ToolCall) []agenticgo.ToolCall {
	if len(calls) == 0 {
		return nil
	}
	out := make([]agenticgo.ToolCall, 0, len(calls))
	for _, call := range calls {
		out = append(out, agenticgo.ToolCall{
			Name:      call.Name,
			Arguments: call.Arguments,
		})
	}
	return out
}

type streamAdapter struct {
	inner llmkit.StreamReader
}

func (s *streamAdapter) Next() (*agenticgo.StreamChunk, error) {
	chunk, err := s.inner.Next()
	if err != nil {
		return nil, err
	}
	return convertStreamChunk(chunk), nil
}

func (s *streamAdapter) Close() error {
	return s.inner.Close()
}

func convertStreamChunk(chunk *llmkit.StreamChunk) *agenticgo.StreamChunk {
	if chunk == nil {
		return nil
	}
	return &agenticgo.StreamChunk{
		Type:          agenticgo.StreamEventType(chunk.Type),
		Text:          chunk.Text,
		Reasoning:     chunk.Reasoning,
		ToolCallDelta: convertToolCallDelta(chunk.ToolCallDelta),
		FinishReason:  string(chunk.FinishReason),
		Usage:         convertUsage(chunk.Usage),
		Metadata:      chunk.Metadata,
		Provider:      chunk.Provider,
		Model:         chunk.Model,
		Done:          chunk.Done,
	}
}

func convertToolCallDelta(delta *llmkit.ToolCallDelta) *agenticgo.ToolCallDelta {
	if delta == nil {
		return nil
	}
	return &agenticgo.ToolCallDelta{
		Index:          delta.Index,
		ID:             delta.ID,
		Name:           delta.Name,
		ArgumentsDelta: delta.ArgumentsDelta,
	}
}

func convertUsage(usage *llmkit.Usage) *agenticgo.Usage {
	if usage == nil {
		return nil
	}
	return &agenticgo.Usage{
		InputTokens:  usage.InputTokens,
		OutputTokens: usage.OutputTokens,
		TotalTokens:  usage.TotalTokens,
	}
}
