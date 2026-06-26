// Package chain implements the tool chain execution system.
// This package provides a mechanism for defining and executing sequences of
// tool calls with conditional logic, parallel execution, and retry support.
package chain

import (
	"context"
	"fmt"
	"strings"
	"sync"
)

// ChainStep defines a single step in a tool chain.
type ChainStep struct {
	Name        string         `yaml:"name" json:"name"`
	Tool        string         `yaml:"tool" json:"tool"`
	Description string         `yaml:"description,omitempty" json:"description,omitempty"`
	Params      map[string]any `yaml:"params,omitempty" json:"params,omitempty"`
	Condition   string         `yaml:"condition,omitempty" json:"condition,omitempty"`
	Parallel    bool           `yaml:"parallel,omitempty" json:"parallel,omitempty"`
	Steps       []ChainStep    `yaml:"steps,omitempty" json:"steps,omitempty"`
	Retry       *RetryConfig   `yaml:"retry,omitempty" json:"retry,omitempty"`
}

// RetryConfig defines retry behavior for a chain step.
type RetryConfig struct {
	MaxAttempts int     `yaml:"max_attempts" json:"max_attempts"`
	BackoffMs   int     `yaml:"backoff_ms" json:"backoff_ms"`
	MaxBackoffMs int    `yaml:"max_backoff_ms" json:"max_backoff_ms"`
}

// ChainDefinition defines a complete tool chain.
type ChainDefinition struct {
	Name        string      `yaml:"name" json:"name"`
	Description string      `yaml:"description,omitempty" json:"description,omitempty"`
	Trigger     ChainTrigger `yaml:"trigger" json:"trigger"`
	Steps       []ChainStep `yaml:"steps" json:"steps"`
}

// ChainTrigger defines when a chain should be triggered.
type ChainTrigger struct {
	Keywords  []string `yaml:"keywords,omitempty" json:"keywords,omitempty"`
	Pattern   string   `yaml:"pattern,omitempty" json:"pattern,omitempty"`
	Exact     string   `yaml:"exact,omitempty" json:"exact,omitempty"`
}

// ChainRegistry manages registered chain definitions.
type ChainRegistry struct {
	mu      sync.RWMutex
	chains  map[string]*ChainDefinition
}

// NewChainRegistry creates a new ChainRegistry.
func NewChainRegistry() *ChainRegistry {
	return &ChainRegistry{
		chains: make(map[string]*ChainDefinition),
	}
}

// Register adds a chain definition to the registry.
func (r *ChainRegistry) Register(chain *ChainDefinition) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.chains[chain.Name] = chain
}

// MatchChain finds a chain that matches the given message.
func (r *ChainRegistry) MatchChain(message string) *ChainDefinition {
	r.mu.RLock()
	defer r.mu.RUnlock()

	for _, chain := range r.chains {
		if matchTrigger(message, chain.Trigger) {
			return chain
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

// ListChains returns the names of all registered chains.
func (r *ChainRegistry) ListChains() []string {
	r.mu.RLock()
	defer r.mu.RUnlock()

	names := make([]string, 0, len(r.chains))
	for name := range r.chains {
		names = append(names, name)
	}
	return names
}

// MatchChainByKeywords finds a chain by keyword matching.
func (r *ChainRegistry) MatchChainByKeywords(message string) *ChainDefinition {
	r.mu.RLock()
	defer r.mu.RUnlock()

	lower := strings.ToLower(message)
	for _, chain := range r.chains {
		for _, keyword := range chain.Trigger.Keywords {
			if strings.Contains(lower, strings.ToLower(keyword)) {
				return chain
			}
		}
	}
	return nil
}

// matchTrigger checks if a message matches a chain trigger.
func matchTrigger(message string, trigger ChainTrigger) bool {
	if trigger.Exact != "" {
		return strings.EqualFold(message, trigger.Exact)
	}
	if trigger.Pattern != "" {
		// Simple pattern matching - check if pattern is contained in message
		return strings.Contains(strings.ToLower(message), strings.ToLower(trigger.Pattern))
	}
	return false
}

// extractKeywords extracts keywords from a pattern string.
func extractKeywords(pattern string) []string {
	words := strings.Fields(pattern)
	keywords := make([]string, 0, len(words))
	for _, word := range words {
		if len(word) > 2 {
			keywords = append(keywords, strings.ToLower(word))
		}
	}
	return keywords
}

// ToolExecutor is the interface for executing tools.
type ToolExecutor interface {
	Execute(ctx context.Context, toolName string, params map[string]any) (any, error)
}

// ChainEventType identifies the kind of chain event.
type ChainEventType string

const (
	ChainEventStepStart    ChainEventType = "step_start"
	ChainEventStepComplete ChainEventType = "step_complete"
	ChainEventStepError    ChainEventType = "step_error"
	ChainEventChainStart   ChainEventType = "chain_start"
	ChainEventChainComplete ChainEventType = "chain_complete"
	ChainEventChainError   ChainEventType = "chain_error"
)

// ChainEvent is emitted during chain execution for observability.
type ChainEvent struct {
	Type      ChainEventType
	ChainName string
	StepName  string
	StepIndex int
	Data      map[string]any
	Error     error
}

// ChainEmitter emits chain events for observability.
type ChainEmitter interface {
	Emit(e ChainEvent)
}

// ChainEmitterFunc is a function adapter for ChainEmitter.
type ChainEmitterFunc func(ChainEvent)

// Emit implements ChainEmitter.
func (f ChainEmitterFunc) Emit(e ChainEvent) { f(e) }

// ChainResult captures the outcome of a chain execution.
type ChainResult struct {
	ChainName string
	Success   bool
	Outputs   map[string]any
	Steps     []StepResult
	Error     error
}

// StepResult captures the outcome of a single step execution.
type StepResult struct {
	StepName string
	Success  bool
	Output   any
	Error    error
	Duration int64 // milliseconds
}

// ToolChainExecutor executes tool chains.
type ToolChainExecutor struct {
	chains  *ChainRegistry
	tools   ToolExecutor
	emitter ChainEmitter
}

// NewToolChainExecutor creates a new ToolChainExecutor.
func NewToolChainExecutor(chains *ChainRegistry, tools ToolExecutor) *ToolChainExecutor {
	return &ToolChainExecutor{
		chains: chains,
		tools:  tools,
	}
}

// WithEmitter sets the event emitter for observability.
func (e *ToolChainExecutor) WithEmitter(em ChainEmitter) *ToolChainExecutor {
	e.emitter = em
	return e
}

// ExecuteChain executes a named chain with the given parameters.
func (e *ToolChainExecutor) ExecuteChain(ctx context.Context, chainName string, params map[string]any) (*ChainResult, error) {
	chain, ok := e.chains.GetChain(chainName)
	if !ok {
		return nil, fmt.Errorf("chain not found: %s", chainName)
	}
	return e.executeChain(ctx, chain, params)
}

// MatchAndExecute finds a matching chain and executes it.
func (e *ToolChainExecutor) MatchAndExecute(ctx context.Context, message string, params map[string]any) (*ChainResult, bool, error) {
	chain := e.chains.MatchChain(message)
	if chain == nil {
		return nil, false, nil
	}
	result, err := e.executeChain(ctx, chain, params)
	return result, true, err
}

// executeChain executes a chain definition.
func (e *ToolChainExecutor) executeChain(ctx context.Context, chain *ChainDefinition, params map[string]any) (*ChainResult, error) {
	e.emit(ChainEvent{
		Type:      ChainEventChainStart,
		ChainName: chain.Name,
		Data:      map[string]any{"steps": len(chain.Steps)},
	})

	result := &ChainResult{
		ChainName: chain.Name,
		Outputs:   make(map[string]any),
		Steps:     make([]StepResult, 0, len(chain.Steps)),
	}

	for i, step := range chain.Steps {
		// Check condition
		if step.Condition != "" && !evalCondition(step.Condition, result.Outputs) {
			continue
		}

		e.emit(ChainEvent{
			Type:      ChainEventStepStart,
			ChainName: chain.Name,
			StepName:  step.Name,
			StepIndex: i,
		})

		stepResult := e.executeStepWithRetry(ctx, step, params, i)
		result.Steps = append(result.Steps, stepResult)

		if !stepResult.Success {
			result.Error = stepResult.Error
			e.emit(ChainEvent{
				Type:      ChainEventStepError,
				ChainName: chain.Name,
				StepName:  step.Name,
				StepIndex: i,
				Error:     stepResult.Error,
			})
			e.emit(ChainEvent{
				Type:      ChainEventChainError,
				ChainName: chain.Name,
				Error:     stepResult.Error,
			})
			return result, stepResult.Error
		}

		// Store output
		if stepResult.Output != nil {
			result.Outputs[step.Name] = stepResult.Output
		}

		e.emit(ChainEvent{
			Type:      ChainEventStepComplete,
			ChainName: chain.Name,
			StepName:  step.Name,
			StepIndex: i,
			Data:      map[string]any{"output": stepResult.Output},
		})
	}

	result.Success = true
	e.emit(ChainEvent{
		Type:      ChainEventChainComplete,
		ChainName: chain.Name,
		Data:      map[string]any{"outputs": result.Outputs},
	})
	return result, nil
}

// executeStepWithRetry executes a step with retry logic.
func (e *ToolChainExecutor) executeStepWithRetry(ctx context.Context, step ChainStep, params map[string]any, stepIdx int) StepResult {
	maxAttempts := 1
	if step.Retry != nil && step.Retry.MaxAttempts > 0 {
		maxAttempts = step.Retry.MaxAttempts
	}

	var lastErr error
	for attempt := 0; attempt < maxAttempts; attempt++ {
		result := e.executeStep(ctx, step, params, stepIdx)
		if result.Success {
			return result
		}
		lastErr = result.Error
	}
	return StepResult{
		StepName: step.Name,
		Success:  false,
		Error:    lastErr,
	}
}

// executeStep executes a single chain step.
func (e *ToolChainExecutor) executeStep(ctx context.Context, step ChainStep, params map[string]any, stepIdx int) StepResult {
	// Merge step params with provided params
	stepParams := make(map[string]any)
	for k, v := range params {
		stepParams[k] = v
	}
	for k, v := range step.Params {
		stepParams[k] = v
	}

	// Execute the tool
	output, err := e.tools.Execute(ctx, step.Tool, stepParams)
	if err != nil {
		return StepResult{
			StepName: step.Name,
			Success:  false,
			Error:    err,
		}
	}

	return StepResult{
		StepName: step.Name,
		Success:  true,
		Output:   output,
	}
}

// emit sends an event if an emitter is configured.
func (e *ToolChainExecutor) emit(event ChainEvent) {
	if e.emitter != nil {
		e.emitter.Emit(event)
	}
}

// evalCondition evaluates a condition string against outputs.
func evalCondition(condition string, outputs map[string]any) bool {
	// Simple condition evaluation
	// Supports: "step_name", "!step_name", "step_name.field"
	parts := strings.SplitN(condition, ".", 2)
	stepName := parts[0]
 negate := strings.HasPrefix(stepName, "!")
	if negate {
		stepName = strings.TrimPrefix(stepName, "!")
	}

	_, exists := outputs[stepName]
	if negate {
		return !exists
	}
	return exists
}

// isTruthy checks if a value is truthy.
func isTruthy(v any) bool {
	if v == nil {
		return false
	}
	switch val := v.(type) {
	case bool:
		return val
	case string:
		return val != ""
	case int:
		return val != 0
	case float64:
		return val != 0
	default:
		return true
	}
}

// ExecuteParallelToolSteps executes multiple steps in parallel.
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

			output, err := executor.Execute(ctx, s.Tool, stepParams)
			if err != nil {
				results[idx] = StepResult{
					StepName: s.Name,
					Success:  false,
					Error:    err,
				}
				return
			}

			results[idx] = StepResult{
				StepName: s.Name,
				Success:  true,
				Output:   output,
			}
		}(i, step)
	}

	wg.Wait()
	return results
}
