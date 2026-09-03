package orchestrate

import (
	"context"
	"fmt"
	"log/slog"
	"strings"
	"sync"
	"time"

	"github.com/aleconstancio/arandu/v2/engine/core/agent"
)

// FanOutInputFunc extracts the input for a branch from the shared state.
type FanOutInputFunc func(state *SharedState) any

// FanOutMergeFunc combines branch results into a single result.
type FanOutMergeFunc func(results map[string]*agent.TurnResult) (*agent.TurnResult, error)

// FanOutStep is a single concurrent branch.
type FanOutStep struct {
	Name      string
	Agent     *agent.Agent
	InputFunc FanOutInputFunc
}

// FanOutOrchestrator executes branches concurrently and merges results.
type FanOutOrchestrator struct {
	steps []FanOutStep
	merge FanOutMergeFunc
	logger *slog.Logger
}

func NewFanOutOrchestrator(merge FanOutMergeFunc, logger *slog.Logger) *FanOutOrchestrator {
	if logger == nil {
		logger = slog.Default()
	}
	if merge == nil {
		merge = defaultFanOutMerge
	}
	return &FanOutOrchestrator{
		merge:  merge,
		logger: logger,
	}
}

func (f *FanOutOrchestrator) AddBranch(step FanOutStep) {
	f.steps = append(f.steps, step)
}

func (f *FanOutOrchestrator) Name() string { return "fanout" }

func (f *FanOutOrchestrator) Run(ctx context.Context, state *SharedState) (*OrchestrationResult, error) {
	type branchResult struct {
		name   string
		result *agent.TurnResult
		err    error
		dur    time.Duration
	}

	ch := make(chan branchResult, len(f.steps))
	var wg sync.WaitGroup

	for _, step := range f.steps {
		wg.Add(1)
		go func(s FanOutStep) {
			defer wg.Done()
			var input any
			if s.InputFunc != nil {
				input = s.InputFunc(state)
			} else {
				input = state.Input()
			}
			start := time.Now()
			result, err := s.Agent.Run(ctx, input)
			ch <- branchResult{name: s.Name, result: result, err: err, dur: time.Since(start)}
		}(step)
	}

	go func() {
		wg.Wait()
		close(ch)
	}()

	results := make(map[string]*agent.TurnResult)
	var trace []TraceEntry
	var firstErr error

	for br := range ch {
		trace = append(trace, TraceEntry{
			AgentName: br.name,
			Pattern:   "fanout",
			Duration:  br.dur,
			Error:     br.err,
		})
		if br.err != nil {
			f.logger.ErrorContext(ctx, "fanout: branch failed", "branch", br.name, "error", br.err)
			if firstErr == nil {
				firstErr = fmt.Errorf("fanout branch %q: %w", br.name, br.err)
			}
			continue
		}
		results[br.name] = br.result
	}

	if len(results) == 0 {
		return nil, fmt.Errorf("fanout: all branches failed: %w", firstErr)
	}

	merged, err := f.merge(results)
	if err != nil {
		return nil, fmt.Errorf("fanout merge: %w", err)
	}

	return &OrchestrationResult{
		Primary:      merged,
		AgentResults: results,
		Trace:        trace,
		Metadata:     map[string]any{"branch_count": len(f.steps), "success_count": len(results)},
	}, nil
}

// defaultFanOutMerge concatenates all branch reply texts.
func defaultFanOutMerge(results map[string]*agent.TurnResult) (*agent.TurnResult, error) {
	if len(results) == 0 {
		return nil, fmt.Errorf("no results")
	}
	var base *agent.TurnResult
	for _, r := range results {
		if base == nil {
			base = r
			break
		}
	}
	var texts []string
	for _, r := range results {
		if r.Generated != nil {
			texts = append(texts, r.Generated.ReplyText)
		}
	}
	if base.Generated == nil {
		base.Generated = &agent.GatewayTurnResult{}
	}
	base.Generated.ReplyText = strings.Join(texts, "\n")
	return base, nil
}
