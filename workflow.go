package agenticgo

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"sync"
	"time"
)

type WorkflowMode string

const (
	Sequential WorkflowMode = "sequential"
	Parallel   WorkflowMode = "parallel"
	DAG        WorkflowMode = "dag"
)

type WorkflowStep struct {
	Name      string
	Agent     *Agent
	DependsOn []string
}

type Workflow struct {
	name  string
	mode  WorkflowMode
	steps []WorkflowStep
	hooks Hooks
}

func NewWorkflow(name string, mode WorkflowMode) (*Workflow, error) {
	if name == "" {
		return nil, NewError("new_workflow", ErrInvalidConfig, "workflow name is required")
	}
	switch mode {
	case Sequential, Parallel, DAG:
	default:
		return nil, NewError("new_workflow", ErrInvalidConfig, fmt.Sprintf("unsupported workflow mode %q", mode))
	}
	return &Workflow{name: name, mode: mode, steps: []WorkflowStep{}}, nil
}

func (w *Workflow) WithHooks(hooks Hooks) *Workflow {
	if w == nil {
		return nil
	}
	w.hooks = hooks
	return w
}

func (w *Workflow) AddStep(step WorkflowStep) error {
	if step.Name == "" {
		return NewError("workflow_add_step", ErrInvalidConfig, "workflow step name is required")
	}
	if step.Agent == nil {
		return NewError("workflow_add_step", ErrInvalidConfig, "workflow step agent is required")
	}
	for _, existing := range w.steps {
		if existing.Name == step.Name {
			return NewError("workflow_add_step", ErrInvalidConfig, fmt.Sprintf("duplicate workflow step %q", step.Name))
		}
	}
	w.steps = append(w.steps, step)
	return nil
}

func (w *Workflow) Run(ctx context.Context, input string) ([]RunResult, error) {
	if w == nil {
		return nil, NewError("workflow_run", ErrInvalidArgument, "workflow is nil")
	}
	started := time.Now()
	if w.hooks.OnWorkflowStart != nil {
		w.hooks.OnWorkflowStart(ctx, WorkflowRunEvent{
			Workflow:  w.name,
			Mode:      w.mode,
			Steps:     len(w.steps),
			StartedAt: started,
		})
	}
	results, err := w.runWithHooks(ctx, input)
	if w.hooks.OnWorkflowEnd != nil {
		finished := time.Now()
		w.hooks.OnWorkflowEnd(ctx, WorkflowRunEvent{
			Workflow:   w.name,
			Mode:       w.mode,
			Steps:      len(w.steps),
			StartedAt:  started,
			FinishedAt: finished,
			Duration:   finished.Sub(started),
			Err:        err,
		})
	}
	return results, err
}

func (w *Workflow) runWithHooks(ctx context.Context, input string) ([]RunResult, error) {
	switch w.mode {
	case Sequential:
		return w.runSequential(ctx, input)
	case Parallel:
		return w.runParallel(ctx, input)
	case DAG:
		return w.runDAG(ctx, input)
	default:
		return nil, NewError("workflow_run", ErrInvalidConfig, fmt.Sprintf("unsupported workflow mode %q", w.mode))
	}
}

func (w *Workflow) runSequential(ctx context.Context, input string) ([]RunResult, error) {
	results := make([]RunResult, 0, len(w.steps))
	current := input
	for _, step := range w.steps {
		stepStarted := time.Now()
		if w.hooks.OnStepStart != nil {
			w.hooks.OnStepStart(ctx, WorkflowStepEvent{
				Workflow:  w.name,
				Step:      step.Name,
				Agent:     step.Agent.Name(),
				StartedAt: stepStarted,
			})
		}
		result, err := step.Agent.Run(ctx, current)
		if err != nil {
			w.emitStepEnd(ctx, step, stepStarted, RunResult{}, err)
			return results, WrapError("workflow_run_sequential", ErrWorkflowFailure, err, fmt.Sprintf("step %q failed", step.Name))
		}
		result.Step = step.Name
		results = append(results, result)
		w.emitStepEnd(ctx, step, stepStarted, result, nil)
		current = result.Output
	}
	return results, nil
}

func (w *Workflow) runParallel(ctx context.Context, input string) ([]RunResult, error) {
	results := make([]RunResult, len(w.steps))
	errs := make(chan error, len(w.steps))
	var wg sync.WaitGroup
	for index, step := range w.steps {
		wg.Add(1)
		go func(i int, step WorkflowStep) {
			defer wg.Done()
			stepStarted := time.Now()
			if w.hooks.OnStepStart != nil {
				w.hooks.OnStepStart(ctx, WorkflowStepEvent{
					Workflow:  w.name,
					Step:      step.Name,
					Agent:     step.Agent.Name(),
					StartedAt: stepStarted,
				})
			}
			result, err := step.Agent.Run(ctx, input)
			if err != nil {
				w.emitStepEnd(ctx, step, stepStarted, RunResult{}, err)
				errs <- WrapError("workflow_run_parallel", ErrWorkflowFailure, err, fmt.Sprintf("step %q failed", step.Name))
				return
			}
			result.Step = step.Name
			results[i] = result
			w.emitStepEnd(ctx, step, stepStarted, result, nil)
		}(index, step)
	}
	wg.Wait()
	close(errs)
	var joined error
	for err := range errs {
		if err != nil {
			joined = errors.Join(joined, err)
		}
	}
	if joined != nil {
		return results, joined
	}
	return results, nil
}

func (w *Workflow) runDAG(ctx context.Context, input string) ([]RunResult, error) {
	state, err := w.buildDAG()
	if err != nil {
		return nil, err
	}
	outputs := make(map[string]string, len(state.stepsByName))
	results := make([]RunResult, 0, len(state.stepsByName))
	queue := append([]string{}, state.queue...)

	for len(queue) > 0 {
		name := queue[0]
		queue = queue[1:]
		step := state.stepsByName[name]
		stepStarted := time.Now()
		if w.hooks.OnStepStart != nil {
			w.hooks.OnStepStart(ctx, WorkflowStepEvent{
				Workflow:  w.name,
				Step:      step.Name,
				Agent:     step.Agent.Name(),
				StartedAt: stepStarted,
			})
		}
		stepInput := input
		if len(step.DependsOn) > 0 {
			parts := make([]string, 0, len(step.DependsOn))
			for _, dep := range step.DependsOn {
				parts = append(parts, outputs[dep])
			}
			stepInput = strings.Join(parts, "\n")
		}
		result, err := step.Agent.Run(ctx, stepInput)
		if err != nil {
			w.emitStepEnd(ctx, step, stepStarted, RunResult{}, err)
			return results, WrapError("workflow_run_dag", ErrWorkflowFailure, err, fmt.Sprintf("step %q failed", step.Name))
		}
		result.Step = step.Name
		results = append(results, result)
		w.emitStepEnd(ctx, step, stepStarted, result, nil)
		outputs[name] = result.Output
		for _, dependent := range state.dependents[name] {
			state.indegree[dependent]--
			if state.indegree[dependent] == 0 {
				queue = append(queue, dependent)
			}
		}
	}

	if len(results) != len(state.stepsByName) {
		return results, NewError("workflow_run_dag", ErrWorkflowFailure, fmt.Sprintf("workflow %q has unresolved or cyclic dependencies", w.name))
	}
	return results, nil
}

type dagState struct {
	stepsByName map[string]WorkflowStep
	dependents  map[string][]string
	indegree    map[string]int
	queue       []string
}

func (w *Workflow) buildDAG() (*dagState, error) {
	stepsByName := make(map[string]WorkflowStep, len(w.steps))
	dependents := make(map[string][]string, len(w.steps))
	indegree := make(map[string]int, len(w.steps))
	for _, step := range w.steps {
		stepsByName[step.Name] = step
		indegree[step.Name] = 0
	}
	for _, step := range w.steps {
		for _, dep := range step.DependsOn {
			if dep == step.Name {
				return nil, NewError("workflow_build_dag", ErrInvalidConfig, fmt.Sprintf("step %q cannot depend on itself", step.Name))
			}
			if _, ok := stepsByName[dep]; !ok {
				return nil, NewError("workflow_build_dag", ErrInvalidConfig, fmt.Sprintf("step %q depends on unknown step %q", step.Name, dep))
			}
			dependents[dep] = append(dependents[dep], step.Name)
			indegree[step.Name]++
		}
	}
	queue := make([]string, 0, len(w.steps))
	for _, step := range w.steps {
		if indegree[step.Name] == 0 {
			queue = append(queue, step.Name)
		}
	}
	return &dagState{
		stepsByName: stepsByName,
		dependents:  dependents,
		indegree:    indegree,
		queue:       queue,
	}, nil
}

func (w *Workflow) emitStepEnd(ctx context.Context, step WorkflowStep, started time.Time, result RunResult, err error) {
	if w.hooks.OnStepEnd == nil {
		return
	}
	finished := time.Now()
	w.hooks.OnStepEnd(ctx, WorkflowStepEvent{
		Workflow:   w.name,
		Step:       step.Name,
		Agent:      step.Agent.Name(),
		Output:     result.Output,
		StartedAt:  started,
		FinishedAt: finished,
		Duration:   finished.Sub(started),
		Err:        err,
	})
}
