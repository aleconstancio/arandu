package orchestrate

import (
	"context"
	"fmt"
	"log/slog"
	"sync"
	"time"

	"github.com/aleconstancio/arandu/v2/engine/core/agent"
)

// DelegateTask describes a unit of work assigned to a specialist.
type DelegateTask struct {
	AgentName string
	Prompt    string
}

// DelegatePlanner decomposes a high-level task into specialist assignments.
type DelegatePlanner interface {
	Plan(ctx context.Context, input any, specialists map[string]*agent.Agent) ([]DelegateTask, error)
}

// DelegateSynthesizer merges specialist results into a single answer.
type DelegateSynthesizer interface {
	Synthesize(ctx context.Context, input any, results map[string]*agent.TurnResult) (*agent.TurnResult, error)
}

// PlannerFunc adapts a plain function to DelegatePlanner.
type PlannerFunc func(ctx context.Context, input any, specialists map[string]*agent.Agent) ([]DelegateTask, error)

func (f PlannerFunc) Plan(ctx context.Context, input any, specialists map[string]*agent.Agent) ([]DelegateTask, error) {
	return f(ctx, input, specialists)
}

// SynthesizerFunc adapts a plain function to DelegateSynthesizer.
type SynthesizerFunc func(ctx context.Context, input any, results map[string]*agent.TurnResult) (*agent.TurnResult, error)

func (f SynthesizerFunc) Synthesize(ctx context.Context, input any, results map[string]*agent.TurnResult) (*agent.TurnResult, error) {
	return f(ctx, input, results)
}

// SupervisorOrchestrator delegates work to specialists via a planner and
// synthesizes their results.
type SupervisorOrchestrator struct {
	supervisor   *agent.Agent
	specialists  map[string]*agent.Agent
	planner      DelegatePlanner
	synthesizer  DelegateSynthesizer
	logger       *slog.Logger
}

func NewSupervisorOrchestrator(
	supervisor *agent.Agent,
	planner DelegatePlanner,
	synthesizer DelegateSynthesizer,
	logger *slog.Logger,
) *SupervisorOrchestrator {
	if logger == nil {
		logger = slog.Default()
	}
	return &SupervisorOrchestrator{
		specialists: make(map[string]*agent.Agent),
		supervisor:  supervisor,
		planner:     planner,
		synthesizer: synthesizer,
		logger:      logger,
	}
}

func (s *SupervisorOrchestrator) AddSpecialist(name string, a *agent.Agent) {
	s.specialists[name] = a
}

func (s *SupervisorOrchestrator) Name() string { return "supervisor" }

func (s *SupervisorOrchestrator) Run(ctx context.Context, state *SharedState) (*OrchestrationResult, error) {
	raw := state.Input()

	// Step 1: Supervisor analyzes the task (optional, if configured).
	if s.supervisor != nil {
		_, err := s.supervisor.Run(ctx, raw)
		if err != nil {
			s.logger.WarnContext(ctx, "supervisor analysis failed, continuing", "error", err)
		}
	}

	// Step 2: Planner decomposes into tasks.
	tasks, err := s.planner.Plan(ctx, raw, s.specialists)
	if err != nil {
		return nil, fmt.Errorf("supervisor plan: %w", err)
	}

	if len(tasks) == 0 {
		return nil, fmt.Errorf("supervisor: planner returned no tasks")
	}

	// Step 3: Specialists execute concurrently.
	type specResult struct {
		name   string
		result *agent.TurnResult
		err    error
		dur    time.Duration
	}

	ch := make(chan specResult, len(tasks))
	var wg sync.WaitGroup

	for _, t := range tasks {
		spec, ok := s.specialists[t.AgentName]
		if !ok {
			ch <- specResult{name: t.AgentName, err: fmt.Errorf("unknown specialist %q", t.AgentName)}
			continue
		}
		wg.Add(1)
		go func(name string, a *agent.Agent, prompt string) {
			defer wg.Done()
			start := time.Now()
			result, err := a.Run(ctx, prompt)
			ch <- specResult{name: name, result: result, err: err, dur: time.Since(start)}
		}(t.AgentName, spec, t.Prompt)
	}

	go func() {
		wg.Wait()
		close(ch)
	}()

	results := make(map[string]*agent.TurnResult)
	var trace []TraceEntry

	for sr := range ch {
		trace = append(trace, TraceEntry{
			AgentName: sr.name,
			Pattern:   "supervisor",
			Duration:  sr.dur,
			Error:     sr.err,
		})
		if sr.err != nil {
			s.logger.ErrorContext(ctx, "supervisor: specialist failed", "agent", sr.name, "error", sr.err)
			continue
		}
		results[sr.name] = sr.result
	}

	if len(results) == 0 {
		return nil, fmt.Errorf("supervisor: all specialists failed")
	}

	// Step 4: Synthesizer merges results.
	merged, err := s.synthesizer.Synthesize(ctx, raw, results)
	if err != nil {
		return nil, fmt.Errorf("supervisor synthesize: %w", err)
	}

	return &OrchestrationResult{
		Primary:      merged,
		AgentResults: results,
		Trace:        trace,
		Metadata: map[string]any{
			"specialist_count": len(s.specialists),
			"task_count":       len(tasks),
			"success_count":    len(results),
		},
	}, nil
}
