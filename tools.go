package agenticgo

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"sync"
	"time"
)

const (
	defaultToolMaxIterations = 4
	defaultToolMaxAttempts   = 2
	defaultToolBackoff       = 150 * time.Millisecond
)

func normalizeToolPolicy(config *ToolPolicy, options *RunOptions) ToolPolicy {
	if options != nil && options.ToolPolicy != nil {
		return applyToolDefaults(*options.ToolPolicy, true)
	}
	if config != nil {
		return applyToolDefaults(*config, true)
	}
	return applyToolDefaults(ToolPolicy{}, false)
}

func applyToolDefaults(policy ToolPolicy, explicit bool) ToolPolicy {
	if policy.MaxIterations == 0 {
		if explicit {
			return policy
		}
		policy.MaxIterations = defaultToolMaxIterations
	}
	if policy.MaxIterations < 0 {
		policy.MaxIterations = 0
	}
	if policy.MaxIterations == 0 {
		return policy
	}
	if policy.MaxAttempts <= 0 {
		policy.MaxAttempts = defaultToolMaxAttempts
	}
	if policy.Backoff <= 0 {
		policy.Backoff = defaultToolBackoff
	}
	return policy
}

func buildAllowedToolSet(specs []ToolSpec, tools map[string]Tool) map[string]Tool {
	if len(specs) == 0 {
		return map[string]Tool{}
	}
	allowed := make(map[string]Tool, len(specs))
	for _, spec := range specs {
		if spec.Name == "" {
			continue
		}
		if tool, ok := tools[spec.Name]; ok {
			allowed[spec.Name] = tool
		}
	}
	return allowed
}

func executeToolCalls(ctx context.Context, calls []ToolCall, tools map[string]Tool, policy ToolPolicy) ([]ToolResult, error) {
	if len(calls) == 0 {
		return nil, nil
	}
	if len(tools) == 0 {
		err := NewError("tool_execute", ErrToolFailure, "tool calls requested but no tools are available")
		if policy.ContinueOnError {
			return toolResultsWithError(calls, err), nil
		}
		return nil, err
	}

	if policy.Parallel && len(calls) > 1 {
		return executeToolCallsParallel(ctx, calls, tools, policy)
	}
	return executeToolCallsSequential(ctx, calls, tools, policy)
}

func executeToolCallsSequential(ctx context.Context, calls []ToolCall, tools map[string]Tool, policy ToolPolicy) ([]ToolResult, error) {
	results := make([]ToolResult, 0, len(calls))
	for _, call := range calls {
		result, err := executeToolCall(ctx, call, tools, policy)
		results = append(results, result)
		if err != nil && !policy.ContinueOnError {
			return results, err
		}
	}
	return results, nil
}

func executeToolCallsParallel(ctx context.Context, calls []ToolCall, tools map[string]Tool, policy ToolPolicy) ([]ToolResult, error) {
	results := make([]ToolResult, len(calls))
	errs := make(chan error, len(calls))
	var wg sync.WaitGroup
	for index, call := range calls {
		wg.Add(1)
		go func(i int, call ToolCall) {
			defer wg.Done()
			result, err := executeToolCall(ctx, call, tools, policy)
			results[i] = result
			if err != nil {
				errs <- err
			}
		}(index, call)
	}
	wg.Wait()
	close(errs)
	var joined error
	for err := range errs {
		if err != nil {
			joined = errors.Join(joined, err)
		}
	}
	if joined != nil && !policy.ContinueOnError {
		return results, joined
	}
	return results, nil
}

func executeToolCall(ctx context.Context, call ToolCall, tools map[string]Tool, policy ToolPolicy) (ToolResult, error) {
	if call.Name == "" {
		err := NewError("tool_execute", ErrInvalidArgument, "tool call name is required")
		return ToolResult{Name: call.Name, Error: err.Error()}, err
	}
	tool := tools[call.Name]
	if tool == nil {
		err := NewError("tool_execute", ErrInvalidConfig, fmt.Sprintf("tool %q is not registered", call.Name))
		return ToolResult{Name: call.Name, Error: err.Error()}, err
	}
	args, err := parseToolArguments(call.Arguments)
	if err != nil {
		wrapped := WrapError("tool_execute", ErrInvalidArgument, err, fmt.Sprintf("invalid arguments for tool %q", call.Name))
		return ToolResult{Name: call.Name, Error: wrapped.Error()}, wrapped
	}
	output, err := executeWithRetry(ctx, policy, func() (string, error) {
		return tool.Execute(ctx, args)
	})
	if err != nil {
		wrapped := WrapError("tool_execute", ErrToolFailure, err, fmt.Sprintf("tool %q failed", call.Name))
		return ToolResult{Name: call.Name, Error: wrapped.Error()}, wrapped
	}
	return ToolResult{Name: call.Name, Output: output}, nil
}

func executeWithRetry(ctx context.Context, policy ToolPolicy, fn func() (string, error)) (string, error) {
	var lastErr error
	for attempt := 1; attempt <= policy.MaxAttempts; attempt++ {
		if ctx.Err() != nil {
			return "", ctx.Err()
		}
		output, err := fn()
		if err == nil {
			return output, nil
		}
		if isContextError(err) {
			return "", err
		}
		lastErr = err
		if attempt >= policy.MaxAttempts {
			break
		}
		if err := sleepWithContext(ctx, policy.Backoff*time.Duration(1<<(attempt-1))); err != nil {
			return "", err
		}
	}
	return "", lastErr
}

func isContextError(err error) bool {
	return errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded)
}

func sleepWithContext(ctx context.Context, d time.Duration) error {
	if d <= 0 {
		return nil
	}
	timer := time.NewTimer(d)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}

func parseToolArguments(raw string) (map[string]any, error) {
	if strings.TrimSpace(raw) == "" {
		return map[string]any{}, nil
	}
	var decoded any
	if err := json.Unmarshal([]byte(raw), &decoded); err != nil {
		return nil, err
	}
	switch value := decoded.(type) {
	case map[string]any:
		return value, nil
	default:
		return map[string]any{"_": value}, nil
	}
}

func appendToolResults(base string, round int, results []ToolResult) string {
	if len(results) == 0 {
		return base
	}
	var builder strings.Builder
	builder.WriteString(base)
	if base != "" {
		builder.WriteString("\n\n")
	}
	builder.WriteString(fmt.Sprintf("Tool results (round %d):\n", round))
	for _, result := range results {
		builder.WriteString("- ")
		builder.WriteString(result.Name)
		builder.WriteString(": ")
		if result.Error != "" {
			builder.WriteString("error: ")
			builder.WriteString(result.Error)
		} else {
			builder.WriteString(result.Output)
		}
		builder.WriteString("\n")
	}
	return strings.TrimRight(builder.String(), "\n")
}

func toolResultsWithError(calls []ToolCall, err error) []ToolResult {
	results := make([]ToolResult, 0, len(calls))
	for _, call := range calls {
		results = append(results, ToolResult{
			Name:  call.Name,
			Error: err.Error(),
		})
	}
	return results
}
