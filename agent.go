package agenticgo

import (
	"context"
	"fmt"
	"time"
)

type Agent struct {
	config    AgentConfig
	model     ModelService
	memory    Memory
	toolSet   map[string]Tool
	toolOrder []string
	hooks     Hooks
}

func NewAgent(config AgentConfig, model ModelService, tools ...Tool) (*Agent, error) {
	if config.Name == "" {
		return nil, NewError("new_agent", ErrInvalidConfig, "agent name is required")
	}
	if config.Model == "" {
		return nil, NewError("new_agent", ErrInvalidConfig, "agent model is required")
	}
	if model == nil {
		return nil, NewError("new_agent", ErrInvalidArgument, "model service is required")
	}
	toolSet := make(map[string]Tool, len(tools))
	toolOrder := make([]string, 0, len(tools))
	for _, tool := range tools {
		if tool == nil {
			continue
		}
		spec := tool.Spec()
		if spec.Name == "" {
			return nil, NewError("new_agent", ErrInvalidConfig, "tool name is required")
		}
		if _, ok := toolSet[spec.Name]; ok {
			return nil, NewError("new_agent", ErrInvalidConfig, fmt.Sprintf("duplicate tool %q", spec.Name))
		}
		toolSet[spec.Name] = tool
		toolOrder = append(toolOrder, spec.Name)
	}
	if err := validateToolAllowlist(config.Tools, toolSet); err != nil {
		return nil, err
	}
	return &Agent{
		config:    config,
		model:     model,
		toolSet:   toolSet,
		toolOrder: toolOrder,
	}, nil
}

func (a *Agent) Name() string { return a.config.Name }

func (a *Agent) Config() AgentConfig { return a.config }

func (a *Agent) SetMemory(memory Memory) {
	a.memory = memory
}

func (a *Agent) WithHooks(hooks Hooks) *Agent {
	if a == nil {
		return nil
	}
	a.hooks = hooks
	return a
}

func (a *Agent) Run(ctx context.Context, input string) (RunResult, error) {
	return a.RunWithOptions(ctx, input, nil)
}

func (a *Agent) RunWithOptions(ctx context.Context, input string, options *RunOptions) (RunResult, error) {
	if a == nil {
		return RunResult{}, NewError("agent_run", ErrInvalidArgument, "agent is nil")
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

	var result RunResult
	var runErr error
	defer func() {
		if hooks.OnAgentEnd == nil {
			return
		}
		finished := time.Now()
		hooks.OnAgentEnd(ctx, AgentRunEvent{
			Agent:       a.config.Name,
			Input:       input,
			Output:      result.Output,
			ToolCalls:   result.ToolCalls,
			ToolResults: result.ToolResults,
			Metadata:    metadata,
			TraceID:     traceID,
			StartedAt:   started,
			FinishedAt:  finished,
			Duration:    finished.Sub(started),
			Err:         runErr,
		})
	}()

	enriched := input
	if a.memory != nil {
		prefix, err := a.memory.Load(ctx, input)
		if err == nil && prefix != "" {
			enriched = prefix + "\n" + input
		}
	}

	toolSpecs, err := a.collectToolSpecs(options)
	if err != nil {
		return RunResult{}, err
	}
	toolPolicy := normalizeToolPolicy(a.config.ToolPolicy, options)
	allowedTools := buildAllowedToolSet(toolSpecs, a.toolSet)

	currentInput := enriched
	currentResp, err := a.model.Generate(ctx, ModelRequest{
		Model:        a.config.Model,
		SystemPrompt: a.config.SystemPrompt,
		Input:        currentInput,
		Tools:        toolSpecs,
		ToolChoice:   pickToolChoice(a.config.ToolChoice, options),
		Metadata:     metadata,
		TraceID:      traceID,
	})
	if err != nil {
		runErr = WrapError("agent_run", ErrModelFailure, err, "model request failed")
		return RunResult{}, runErr
	}

	collected := make([]ToolResult, 0)
	for iteration := 0; iteration < toolPolicy.MaxIterations; iteration++ {
		if len(currentResp.ToolCalls) == 0 {
			break
		}
		iterationResults, err := executeToolCalls(ctx, currentResp.ToolCalls, allowedTools, toolPolicy)
		collected = append(collected, iterationResults...)
		if err != nil {
			result = runResultFromResponse(a.config.Name, currentResp)
			result.ToolResults = collected
			runErr = err
			return result, runErr
		}
		currentInput = appendToolResults(currentInput, iteration+1, iterationResults)
		currentResp, err = a.model.Generate(ctx, ModelRequest{
			Model:        a.config.Model,
			SystemPrompt: a.config.SystemPrompt,
			Input:        currentInput,
			Tools:        toolSpecs,
			ToolChoice:   pickToolChoice(a.config.ToolChoice, options),
			ToolResults:  iterationResults,
			Metadata:     metadata,
			TraceID:      traceID,
		})
		if err != nil {
			result = runResultFromResponse(a.config.Name, currentResp)
			result.ToolResults = collected
			runErr = WrapError("agent_run", ErrModelFailure, err, "model request failed")
			return result, runErr
		}
	}

	result = runResultFromResponse(a.config.Name, currentResp)
	result.ToolResults = collected
	if toolPolicy.MaxIterations > 0 && len(currentResp.ToolCalls) > 0 {
		runErr = NewError("agent_tools", ErrToolFailure, "tool loop exceeded max iterations")
		return result, runErr
	}
	if a.memory != nil {
		_ = a.memory.Save(ctx, input, currentResp.Content)
	}
	runErr = nil
	return result, nil
}

func (a *Agent) collectToolSpecs(options *RunOptions) ([]ToolSpec, error) {
	allowed := a.config.Tools
	if options != nil && len(options.Tools) > 0 {
		allowed = options.Tools
	}
	if len(allowed) == 0 {
		allowed = a.toolOrder
	}
	if err := validateToolAllowlist(allowed, a.toolSet); err != nil {
		return nil, err
	}
	specs := make([]ToolSpec, 0, len(allowed))
	allowSet := make(map[string]struct{}, len(allowed))
	for _, name := range allowed {
		allowSet[name] = struct{}{}
	}
	for _, name := range a.toolOrder {
		if _, ok := allowSet[name]; !ok {
			continue
		}
		tool := a.toolSet[name]
		if tool == nil {
			return nil, NewError("agent_run", ErrInvalidConfig, fmt.Sprintf("tool %q is not registered", name))
		}
		spec := tool.Spec()
		if spec.Name == "" {
			return nil, NewError("agent_run", ErrInvalidConfig, "tool name is required")
		}
		specs = append(specs, spec)
	}
	return specs, nil
}

func validateToolAllowlist(allowlist []string, tools map[string]Tool) error {
	if len(allowlist) == 0 {
		return nil
	}
	seen := make(map[string]struct{}, len(allowlist))
	for _, name := range allowlist {
		if name == "" {
			return NewError("agent_tools", ErrInvalidConfig, "tool name must not be empty")
		}
		if _, ok := seen[name]; ok {
			return NewError("agent_tools", ErrInvalidConfig, fmt.Sprintf("duplicate tool %q", name))
		}
		seen[name] = struct{}{}
		if tools != nil {
			if _, ok := tools[name]; !ok {
				return NewError("agent_tools", ErrInvalidConfig, fmt.Sprintf("tool %q is not registered", name))
			}
		}
	}
	return nil
}

func pickToolChoice(defaultChoice any, options *RunOptions) any {
	if options != nil && options.ToolChoice != nil {
		return options.ToolChoice
	}
	return defaultChoice
}

func pickTraceID(defaultTraceID string, options *RunOptions) string {
	if options != nil && options.TraceID != "" {
		return options.TraceID
	}
	return defaultTraceID
}

func mergeMetadata(defaults map[string]any, options *RunOptions) map[string]any {
	if defaults == nil && (options == nil || options.Metadata == nil) {
		return nil
	}
	merged := make(map[string]any, len(defaults))
	for key, value := range defaults {
		merged[key] = value
	}
	if options != nil && options.Metadata != nil {
		for key, value := range options.Metadata {
			merged[key] = value
		}
	}
	return merged
}

func pickHooks(defaultHooks Hooks, options *RunOptions) Hooks {
	if options != nil && options.Hooks != nil {
		return mergeHooks(defaultHooks, *options.Hooks)
	}
	return defaultHooks
}

func runResultFromResponse(agentName string, resp ModelResponse) RunResult {
	return RunResult{
		Agent:     agentName,
		Output:    resp.Content,
		ToolCalls: resp.ToolCalls,
		Metadata:  resp.Metadata,
		TraceID:   resp.TraceID,
	}
}
