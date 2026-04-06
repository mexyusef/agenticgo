package agenticgo

import (
	"context"
	"io"
	"strings"
	"time"
)

func (a *Agent) Stream(ctx context.Context, input string, options *RunOptions) (StreamReader, error) {
	if a == nil {
		return nil, NewError("agent_stream", ErrInvalidArgument, "agent is nil")
	}
	streaming, ok := a.model.(StreamingModelService)
	if !ok {
		return nil, NewError("agent_stream", ErrUnsupported, "model service does not support streaming")
	}

	metadata := mergeMetadata(a.config.Metadata, options)
	traceID := pickTraceID(a.config.TraceID, options)
	hooks := pickHooks(a.hooks, options)
	started := time.Now()

	if hooks.OnAgentStart != nil {
		hooks.OnAgentStart(ctx, AgentRunEvent{
			Agent:     a.config.Name,
			Input:     input,
			Metadata:  metadata,
			TraceID:   traceID,
			StartedAt: started,
		})
	}

	enriched := input
	if a.memory != nil {
		prefix, err := a.memory.Load(ctx, input)
		if err == nil && prefix != "" {
			enriched = prefix + "\n" + input
		}
	}

	toolSpecs, err := a.collectToolSpecs(options)
	if err != nil {
		if hooks.OnAgentEnd != nil {
			finished := time.Now()
			hooks.OnAgentEnd(ctx, AgentRunEvent{
				Agent:      a.config.Name,
				Input:      input,
				Metadata:   metadata,
				TraceID:    traceID,
				StartedAt:  started,
				FinishedAt: finished,
				Duration:   finished.Sub(started),
				Err:        err,
			})
		}
		return nil, err
	}

	stream, err := streaming.Stream(ctx, ModelRequest{
		Model:        a.config.Model,
		SystemPrompt: a.config.SystemPrompt,
		Input:        enriched,
		Tools:        toolSpecs,
		ToolChoice:   pickToolChoice(a.config.ToolChoice, options),
		Metadata:     metadata,
		TraceID:      traceID,
	})
	if err != nil {
		wrapped := WrapError("agent_stream", ErrModelFailure, err, "model stream failed")
		if hooks.OnAgentEnd != nil {
			finished := time.Now()
			hooks.OnAgentEnd(ctx, AgentRunEvent{
				Agent:      a.config.Name,
				Input:      input,
				Metadata:   metadata,
				TraceID:    traceID,
				StartedAt:  started,
				FinishedAt: finished,
				Duration:   finished.Sub(started),
				Err:        wrapped,
			})
		}
		return nil, wrapped
	}

	return &hookedStream{
		inner:  stream,
		onEnd:  buildStreamEndHook(ctx, hooks, a.config.Name, input, metadata, traceID, started),
		closed: false,
	}, nil
}

type hookedStream struct {
	inner  StreamReader
	onEnd  func(output string, err error)
	output strings.Builder
	closed bool
}

func (h *hookedStream) Next() (*StreamChunk, error) {
	chunk, err := h.inner.Next()
	if err != nil {
		if err == io.EOF {
			h.finish(nil)
		} else {
			h.finish(err)
		}
		return nil, err
	}
	if chunk != nil && chunk.Text != "" {
		h.output.WriteString(chunk.Text)
	}
	if chunk != nil && chunk.Done {
		h.finish(nil)
	}
	return chunk, nil
}

func (h *hookedStream) Close() error {
	if h.closed {
		return nil
	}
	h.closed = true
	err := h.inner.Close()
	h.finish(err)
	return err
}

func (h *hookedStream) finish(err error) {
	if h.onEnd == nil {
		return
	}
	onEnd := h.onEnd
	h.onEnd = nil
	onEnd(h.output.String(), err)
}

func buildStreamEndHook(ctx context.Context, hooks Hooks, agentName, input string, metadata map[string]any, traceID string, started time.Time) func(output string, err error) {
	if hooks.OnAgentEnd == nil {
		return nil
	}
	return func(output string, err error) {
		finished := time.Now()
		hooks.OnAgentEnd(ctx, AgentRunEvent{
			Agent:      agentName,
			Input:      input,
			Output:     output,
			Metadata:   metadata,
			TraceID:    traceID,
			StartedAt:  started,
			FinishedAt: finished,
			Duration:   finished.Sub(started),
			Err:        err,
		})
	}
}
