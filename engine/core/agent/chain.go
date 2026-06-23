package agent

import (
	"context"
	"fmt"
	"log/slog"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"
)

// ChainStep represents one step in a chain.
type ChainStep struct {
	Tool        string         `json:"tool"`
	Description string         `json:"description"`
	Params      map[string]any `json:"params,omitempty"`
	Parallel    bool           `json:"parallel,omitempty"`
	Condition   string         `json:"condition,omitempty"`
	OnError     string         `json:"on_error,omitempty"` // "abort" (default), "skip", "retry"
	MaxRetries  int            `json:"max_retries,omitempty"`
}

// ChainDefinition defines a predefined chain of tool calls triggered by user intent.
type ChainDefinition struct {
	Name        string      `json:"name"`
	Description string      `json:"description"`
	Trigger     string      `json:"trigger"`
	Steps       []ChainStep `json:"steps"`
}

// ChainRegistry holds all available chain definitions and matches user intent.
// ChainRegistry is goroutine-safe. All public methods are protected by sync.RWMutex.
// Register uses write lock, read methods use read locks.
type ChainRegistry struct {
	mu       sync.RWMutex
	chains   map[string]*ChainDefinition
	patterns map[string]*regexp.Regexp
	logger   *slog.Logger
}

// NewChainRegistry creates a new chain registry.
func NewChainRegistry() *ChainRegistry {
	return &ChainRegistry{
		chains:   make(map[string]*ChainDefinition),
		patterns: make(map[string]*regexp.Regexp),
		logger:   slog.Default().With("component", "chain_registry"),
	}
}

// Register adds a chain definition to the registry.
func (r *ChainRegistry) Register(chain *ChainDefinition) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if chain == nil || chain.Name == "" {
		return
	}
	r.chains[chain.Name] = chain
	if chain.Trigger != "" {
		re, err := regexp.Compile("(?i)" + chain.Trigger)
		if err != nil {
			r.logger.Warn("invalid chain trigger regex", "chain", chain.Name, "error", err)
			return
		}
		r.patterns[chain.Name] = re
	}
}

// MatchChain finds the first chain whose trigger matches the user's message.
func (r *ChainRegistry) MatchChain(message string) *ChainDefinition {
	r.mu.RLock()
	defer r.mu.RUnlock()
	for name, re := range r.patterns {
		if re.MatchString(message) {
			return r.chains[name]
		}
	}
	return nil
}

// GetChain returns a chain by name.
func (r *ChainRegistry) GetChain(name string) (*ChainDefinition, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	chain, ok := r.chains[name]
	return chain, ok
}

// ListChains returns all registered chain names.
func (r *ChainRegistry) ListChains() []string {
	r.mu.RLock()
	defer r.mu.RUnlock()
	names := make([]string, 0, len(r.chains))
	for name := range r.chains {
		names = append(names, name)
	}
	return names
}

// MatchChainByKeywords matches by keyword presence when no regex matches.
func (r *ChainRegistry) MatchChainByKeywords(message string) *ChainDefinition {
	r.mu.RLock()
	defer r.mu.RUnlock()
	lower := strings.ToLower(message)
	for _, chain := range r.chains {
		keywords := extractKeywords(chain.Trigger)
		for _, kw := range keywords {
			if len(kw) >= 3 && strings.Contains(lower, strings.ToLower(kw)) {
				return chain
			}
		}
	}
	return nil
}

// extractKeywords splits a trigger pattern into individual keywords.
func extractKeywords(pattern string) []string {
	var words []string
	current := ""
	for _, ch := range pattern {
		if ch == '|' || ch == '(' || ch == ')' || ch == '.' || ch == '*' || ch == '?' {
			if current != "" {
				words = append(words, current)
				current = ""
			}
		} else {
			current += string(ch)
		}
	}
	if current != "" {
		words = append(words, current)
	}
	return words
}

// --- Chain Execution ---

// ToolExecutor is the interface for executing tools by name.
type ToolExecutor interface {
	ExecuteTool(ctx context.Context, name string, params map[string]any) (any, error)
}

// ChainEventType identifies the type of chain execution event.
type ChainEventType string

const (
	ChainEventStepStarted  ChainEventType = "step_started"
	ChainEventStepComplete ChainEventType = "step_complete"
	ChainEventStepSkipped  ChainEventType = "step_skipped"
	ChainEventStepFailed   ChainEventType = "step_failed"
	ChainEventStepRetry    ChainEventType = "step_retry"
	ChainEventParallel     ChainEventType = "parallel_start"
)

// ChainEvent is emitted during chain execution.
type ChainEvent struct {
	Type     ChainEventType
	Step     int
	Tool     string
	Error    error
	Duration time.Duration
}

// ChainEmitter emits chain execution events.
type ChainEmitter interface {
	Emit(ChainEvent)
}

// ChainEmitterFunc adapts a function to the ChainEmitter interface.
type ChainEmitterFunc func(ChainEvent)

func (f ChainEmitterFunc) Emit(e ChainEvent) { f(e) }

// ChainResult is the output of a chain execution.
type ChainResult struct {
	ChainName string
	Steps     []StepResult
	Outputs   map[string]any
	Error     error
	Duration  time.Duration
}

// StepResult is the output of a single step in a chain.
type StepResult struct {
	Tool     string
	Output   any
	Error    error
	Skipped  bool
	Duration time.Duration
}

// ToolChainExecutor executes chain definitions against a tool registry.
type ToolChainExecutor struct {
	chains  *ChainRegistry
	tools   ToolExecutor
	emitter ChainEmitter
	logger  *slog.Logger
}

// NewToolChainExecutor creates a new chain executor.
func NewToolChainExecutor(chains *ChainRegistry, tools ToolExecutor) *ToolChainExecutor {
	return &ToolChainExecutor{
		chains: chains,
		tools:  tools,
		logger: slog.Default().With("component", "chain_executor"),
	}
}

// WithEmitter sets the event emitter for chain execution.
func (e *ToolChainExecutor) WithEmitter(em ChainEmitter) *ToolChainExecutor {
	e.emitter = em
	return e
}

// ExecuteChain runs a named chain with the given parameters.
func (e *ToolChainExecutor) ExecuteChain(ctx context.Context, chainName string, params map[string]any) (*ChainResult, error) {
	chain, ok := e.chains.GetChain(chainName)
	if !ok {
		return nil, fmt.Errorf("chain %q not found", chainName)
	}
	return e.executeChain(ctx, chain, params)
}

// MatchAndExecute finds a matching chain and executes it.
// Returns (result, matched, error).
func (e *ToolChainExecutor) MatchAndExecute(ctx context.Context, message string, params map[string]any) (*ChainResult, bool, error) {
	chain := e.chains.MatchChain(message)
	if chain == nil {
		chain = e.chains.MatchChainByKeywords(message)
	}
	if chain == nil {
		return nil, false, nil
	}

	result, err := e.executeChain(ctx, chain, params)
	return result, true, err
}

func (e *ToolChainExecutor) executeChain(ctx context.Context, chain *ChainDefinition, params map[string]any) (*ChainResult, error) {
	startTime := time.Now()
	result := &ChainResult{
		ChainName: chain.Name,
		Outputs:   make(map[string]any),
	}

	outputs := make(map[string]any)
	for k, v := range params {
		outputs[k] = v
	}

	for i := 0; i < len(chain.Steps); i++ {
		step := chain.Steps[i]

		// Check condition
		if step.Condition != "" && !evalCondition(step.Condition, outputs) {
			result.Steps = append(result.Steps, StepResult{
				Tool:    step.Tool,
				Skipped: true,
			})
			if e.emitter != nil {
				e.emitter.Emit(ChainEvent{Type: ChainEventStepSkipped, Step: i, Tool: step.Tool})
			}
			continue
		}

		// Merge static params with accumulated outputs
		stepParams := make(map[string]any)
		for k, v := range outputs {
			stepParams[k] = v
		}
		for k, v := range step.Params {
			stepParams[k] = v
		}

		if step.Parallel {
			// Collect all consecutive parallel steps
			parallelSteps := []struct {
				step   ChainStep
				params map[string]any
				index  int
			}{}
			for j := i; j < len(chain.Steps) && chain.Steps[j].Parallel; j++ {
				p := make(map[string]any)
				for k, v := range outputs {
					p[k] = v
				}
				for k, v := range chain.Steps[j].Params {
					p[k] = v
				}
				parallelSteps = append(parallelSteps, struct {
					step   ChainStep
					params map[string]any
					index  int
				}{step: chain.Steps[j], params: p, index: j})
				i = j // Skip parallel steps in main loop
			}

			if e.emitter != nil {
				e.emitter.Emit(ChainEvent{Type: ChainEventParallel, Step: parallelSteps[0].index, Tool: parallelSteps[0].step.Tool})
			}

			// Execute parallel steps concurrently
			var wg sync.WaitGroup
			var mu sync.Mutex
			var errs []error

			for _, ps := range parallelSteps {
				wg.Add(1)
				go func(ps struct {
					step   ChainStep
					params map[string]any
					index  int
				}) {
					defer wg.Done()
					stepResult := e.executeStepWithRetry(ctx, ps.step, ps.params, ps.index)
					mu.Lock()
					result.Steps = append(result.Steps, stepResult)
					if stepResult.Error != nil {
						errs = append(errs, stepResult.Error)
					} else {
						outputs[ps.step.Tool] = stepResult.Output
					}
					mu.Unlock()
				}(ps)
			}

			wg.Wait()

			if len(errs) > 0 {
				result.Error = fmt.Errorf("parallel execution failed: %v", errs)
				result.Duration = time.Since(startTime)
				return result, nil
			}
		} else {
			// Execute sequential step
			stepResult := e.executeStepWithRetry(ctx, step, stepParams, i)
			result.Steps = append(result.Steps, stepResult)
			outputs[step.Tool] = stepResult.Output

			if stepResult.Error != nil {
				if step.OnError == "skip" {
					// Clear the error for skip behavior
					stepResult.Error = nil
					result.Steps[len(result.Steps)-1].Error = nil
				} else {
					result.Error = stepResult.Error
					result.Duration = time.Since(startTime)
					return result, nil
				}
			}
		}
	}

	result.Duration = time.Since(startTime)
	return result, nil
}

func (e *ToolChainExecutor) executeStepWithRetry(ctx context.Context, step ChainStep, params map[string]any, stepIdx int) StepResult {
	maxRetries := step.MaxRetries
	if step.OnError == "retry" && maxRetries <= 0 {
		maxRetries = 3
	}

	var lastErr error
	for attempt := 0; attempt <= maxRetries; attempt++ {
		if attempt > 0 {
			if e.emitter != nil {
				e.emitter.Emit(ChainEvent{Type: ChainEventStepRetry, Step: stepIdx, Tool: step.Tool})
			}
		}

		stepResult := e.executeStep(ctx, step, params, stepIdx)
		if stepResult.Error == nil {
			return stepResult
		}

		lastErr = stepResult.Error
		if step.OnError != "retry" {
			return stepResult
		}
	}

	return StepResult{
		Tool:  step.Tool,
		Error: fmt.Errorf("step %q failed after %d retries: %w", step.Tool, maxRetries, lastErr),
	}
}

func (e *ToolChainExecutor) executeStep(ctx context.Context, step ChainStep, params map[string]any, stepIdx int) StepResult {
	startTime := time.Now()

	if e.emitter != nil {
		e.emitter.Emit(ChainEvent{Type: ChainEventStepStarted, Step: stepIdx, Tool: step.Tool})
	}

	output, err := e.tools.ExecuteTool(ctx, step.Tool, params)

	duration := time.Since(startTime)
	if err != nil {
		if e.emitter != nil {
			e.emitter.Emit(ChainEvent{Type: ChainEventStepFailed, Step: stepIdx, Tool: step.Tool, Error: err, Duration: duration})
		}
		return StepResult{Tool: step.Tool, Error: err, Duration: duration}
	}

	if e.emitter != nil {
		e.emitter.Emit(ChainEvent{Type: ChainEventStepComplete, Step: stepIdx, Tool: step.Tool, Duration: duration})
	}
	return StepResult{Tool: step.Tool, Output: output, Duration: duration}
}

// evalCondition evaluates a simple condition against accumulated outputs.
// Supports: "field == value", "field != value", "field > value", "field < value"
// Attempts numeric comparison when both values parse as floats, otherwise falls back to string comparison.
func evalCondition(condition string, outputs map[string]any) bool {
	condition = strings.TrimSpace(condition)

	// Try simple equality checks
	for _, op := range []string{"==", "!=", ">=", "<=", ">", "<"} {
		parts := strings.SplitN(condition, op, 2)
		if len(parts) == 2 {
			field := strings.TrimSpace(parts[0])
			expected := strings.TrimSpace(parts[1])

			val, ok := outputs[field]
			if !ok {
				return false
			}

			valStr := fmt.Sprintf("%v", val)
			// Remove quotes from expected
			expected = strings.Trim(expected, `"'`)

			switch op {
			case "==":
				return valStr == expected
			case "!=":
				return valStr != expected
			case ">", "<", ">=", "<=":
				valNum, valErr := strconv.ParseFloat(valStr, 64)
				expNum, expErr := strconv.ParseFloat(expected, 64)
				if valErr == nil && expErr == nil {
					switch op {
					case ">":
						return valNum > expNum
					case "<":
						return valNum < expNum
					case ">=":
						return valNum >= expNum
					case "<=":
						return valNum <= expNum
					}
				}
				// Fall back to string comparison
				switch op {
				case ">":
					return valStr > expected
				case "<":
					return valStr < expected
				case ">=":
					return valStr >= expected
				case "<=":
					return valStr <= expected
				}
			}
		}
	}

	// If no operator matched, check if the field exists and is truthy
	val, ok := outputs[condition]
	if !ok {
		return false
	}
	return isTruthy(val)
}

func isTruthy(v any) bool {
	switch val := v.(type) {
	case bool:
		return val
	case string:
		return val != "" && val != "false" && val != "0"
	case int:
		return val != 0
	case float64:
		return val != 0
	default:
		return v != nil
	}
}

// ExecuteParallelToolSteps executes multiple steps concurrently and waits for all.
func ExecuteParallelToolSteps(ctx context.Context, executor ToolExecutor, steps []ChainStep, params map[string]any) []StepResult {
	results := make([]StepResult, len(steps))
	var wg sync.WaitGroup

	for i, step := range steps {
		wg.Add(1)
		go func(idx int, s ChainStep) {
			defer wg.Done()

			stepParams := make(map[string]any)
			for k, v := range params {
				stepParams[k] = v
			}
			for k, v := range s.Params {
				stepParams[k] = v
			}

			start := time.Now()
			output, err := executor.ExecuteTool(ctx, s.Tool, stepParams)
			results[idx] = StepResult{
				Tool:     s.Tool,
				Output:   output,
				Error:    err,
				Duration: time.Since(start),
			}
		}(i, step)
	}

	wg.Wait()
	return results
}
