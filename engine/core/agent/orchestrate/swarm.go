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

// MergeStrategy defines how swarm agent results are combined.
type MergeStrategy interface {
	Merge(results map[string]*agent.TurnResult) (*agent.TurnResult, error)
}

// MergeStrategyFunc adapts a plain function to the MergeStrategy interface.
type MergeStrategyFunc func(results map[string]*agent.TurnResult) (*agent.TurnResult, error)

func (f MergeStrategyFunc) Merge(results map[string]*agent.TurnResult) (*agent.TurnResult, error) {
	return f(results)
}

// SwarmOrchestrator runs multiple agents concurrently and merges their results.
type SwarmOrchestrator struct {
	agents map[string]*agent.Agent
	merge  MergeStrategy
	logger *slog.Logger
}

func NewSwarmOrchestrator(merge MergeStrategy, logger *slog.Logger) *SwarmOrchestrator {
	if logger == nil {
		logger = slog.Default()
	}
	return &SwarmOrchestrator{
		agents: make(map[string]*agent.Agent),
		merge:  merge,
		logger: logger,
	}
}

func (s *SwarmOrchestrator) AddAgent(name string, a *agent.Agent) {
	s.agents[name] = a
}

func (s *SwarmOrchestrator) Name() string { return "swarm" }

func (s *SwarmOrchestrator) Run(ctx context.Context, state *SharedState) (*OrchestrationResult, error) {
	raw := state.Input()

	type agentResult struct {
		name   string
		result *agent.TurnResult
		err    error
		dur    time.Duration
	}

	ch := make(chan agentResult, len(s.agents))
	var wg sync.WaitGroup

	for name, a := range s.agents {
		wg.Add(1)
		go func(name string, a *agent.Agent) {
			defer wg.Done()
			start := time.Now()
			result, err := a.Run(ctx, raw)
			ch <- agentResult{name: name, result: result, err: err, dur: time.Since(start)}
		}(name, a)
	}

	go func() {
		wg.Wait()
		close(ch)
	}()

	results := make(map[string]*agent.TurnResult)
	var trace []TraceEntry
	var firstErr error

	for ar := range ch {
		trace = append(trace, TraceEntry{
			AgentName: ar.name,
			Pattern:   "swarm",
			Duration:  ar.dur,
			Error:     ar.err,
		})
		if ar.err != nil {
			s.logger.ErrorContext(ctx, "swarm: agent failed", "agent", ar.name, "error", ar.err)
			if firstErr == nil {
				firstErr = fmt.Errorf("swarm agent %q: %w", ar.name, ar.err)
			}
			continue
		}
		results[ar.name] = ar.result
	}

	if len(results) == 0 {
		return nil, fmt.Errorf("swarm: all agents failed: %w", firstErr)
	}

	merged, err := s.merge.Merge(results)
	if err != nil {
		return nil, fmt.Errorf("swarm merge: %w", err)
	}

	return &OrchestrationResult{
		Primary:      merged,
		AgentResults: results,
		Trace:        trace,
		Metadata:     map[string]any{"agent_count": len(s.agents), "success_count": len(results)},
	}, nil
}

// FirstSuccessMerge returns the first non-nil result.
func FirstSuccessMerge() MergeStrategy {
	return MergeStrategyFunc(func(results map[string]*agent.TurnResult) (*agent.TurnResult, error) {
		for _, r := range results {
			if r != nil && r.Generated != nil {
				return r, nil
			}
		}
		return nil, fmt.Errorf("no successful results")
	})
}

// VotingMerge picks the result whose reply text appears most often.
func VotingMerge() MergeStrategy {
	return MergeStrategyFunc(func(results map[string]*agent.TurnResult) (*agent.TurnResult, error) {
		if len(results) == 0 {
			return nil, fmt.Errorf("no results")
		}
		counts := make(map[string]int)
		byText := make(map[string]*agent.TurnResult)
		for _, r := range results {
			if r.Generated != nil {
				text := r.Generated.ReplyText
				counts[text]++
				byText[text] = r
			}
		}
		var bestText string
		var bestCount int
		for text, count := range counts {
			if count > bestCount || (count == bestCount && text < bestText) {
				bestText = text
				bestCount = count
			}
		}
		if bestText == "" {
			return nil, fmt.Errorf("no text results to vote on")
		}
		return byText[bestText], nil
	})
}

// ConcatMerge joins all reply texts with the given separator.
func ConcatMerge(sep string) MergeStrategy {
	return MergeStrategyFunc(func(results map[string]*agent.TurnResult) (*agent.TurnResult, error) {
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
		base.Generated.ReplyText = strings.Join(texts, sep)
		return base, nil
	})
}
