package prompt

import (
	"context"
	"log/slog"
	"time"

	"github.com/urupedev/arandu/v2/engine/core/compliance"
	"github.com/urupedev/arandu/v2/engine/core/errors"
	"github.com/urupedev/arandu/v2/engine/core/prompt/steps"
)

// PostAssemblyHook runs after context assembly completes.
type PostAssemblyHook = steps.PostAssemblyHook

// OutputHook runs after LLM generation, can modify output.
type OutputHook interface {
	Name() string
	AfterGeneration(ctx context.Context, output string, assembled *AssembledContext) (string, error)
}

// Engine coordinates retrieval, budgeting, gating, and rendering.
type Engine struct {
	tokenizer         TokenCounter
	deduplicator      *Deduplicator
	renderer          Renderer
	rendererRegistry  map[string]Renderer
	logger            *slog.Logger
	postAssemblyHooks []PostAssemblyHook
	outputHooks       []OutputHook
	anonymizer        compliance.Anonymizer
	customSteps       []AssemblyStep
}

// Logger returns the engine's logger. Satisfies steps.HookRunner.
func (e *Engine) Logger() *slog.Logger { return e.logger }

// PostAssemblyHooks returns the engine's post-assembly hooks. Satisfies steps.HookRunner.
func (e *Engine) PostAssemblyHooks() []PostAssemblyHook { return e.postAssemblyHooks }

// EngineOption configures an Engine.
type EngineOption func(*Engine)

// NewEngine creates an engine with the given options.
// If no tokenizer is provided, a SimpleTokenCounter is used (word-count heuristic).
func NewEngine(opts ...EngineOption) *Engine {
	e := &Engine{
		tokenizer:        &SimpleTokenCounter{},
		deduplicator:     NewDeduplicator(DefaultJaccardThreshold),
		renderer:         &XMLRenderer{},
		rendererRegistry: make(map[string]Renderer),
		logger:           slog.Default(),
	}
	for _, opt := range opts {
		opt(e)
	}
	return e
}

// NewEngineWithOptions creates an engine with a specific tokenizer and custom options.
func NewEngineWithOptions(tokenizer TokenCounter, opts ...EngineOption) *Engine {
	return NewEngine(append([]EngineOption{WithTokenizer(tokenizer)}, opts...)...)
}

// WithTokenizer sets the token counter used for budget calculations.
func WithTokenizer(t TokenCounter) EngineOption {
	return func(e *Engine) {
		if t != nil {
			e.tokenizer = t
		}
	}
}

// WithRenderer registers a named renderer in the engine's registry.
// Blueprints can select it via the RendererName field.
func WithRenderer(name string, r Renderer) EngineOption {
	return func(e *Engine) {
		e.rendererRegistry[name] = r
	}
}

// WithDefaultRenderer sets the default renderer (used when blueprint has no RendererName).
func WithDefaultRenderer(r Renderer) EngineOption {
	return func(e *Engine) {
		e.renderer = r
	}
}

// WithPostAssemblyHook appends a hook that runs after context assembly completes.
// Post-assembly hooks are non-blocking: if a hook returns an error it is logged
// but does not abort the pipeline. This is intentional — these hooks are designed
// for audit logging, telemetry, and other observability tasks that should never
// prevent a valid assembly from reaching the caller.
func WithPostAssemblyHook(h PostAssemblyHook) EngineOption {
	return func(e *Engine) {
		e.postAssemblyHooks = append(e.postAssemblyHooks, h)
	}
}

// WithOutputHook appends a hook that runs after LLM generation, with the ability
// to modify output text. Output hooks are blocking: if a hook returns an error
// the error propagates to the caller and the pipeline stops. This is intentional
// — these hooks enforce post-flight constraints like PII redaction or content
// policy compliance where failing to apply the hook would be worse than aborting.
func WithOutputHook(h OutputHook) EngineOption {
	return func(e *Engine) {
		e.outputHooks = append(e.outputHooks, h)
	}
}

// WithAnonymizer sets an anonymizer that redacts PII from context items
// before LLM processing. The anonymizer runs after allocation and before rendering.
func WithAnonymizer(a compliance.Anonymizer) EngineOption {
	return func(e *Engine) {
		e.anonymizer = a
	}
}

// Anonymizer returns the anonymizer configured on the engine, or nil if none
// was set. It lets hosts and framework wiring verify that redaction is active
// without mutating the engine after construction.
func (e *Engine) Anonymizer() compliance.Anonymizer { return e.anonymizer }

// WithCustomSteps appends custom assembly steps after the default chain.
func WithCustomSteps(customSteps ...AssemblyStep) EngineOption {
	return func(e *Engine) {
		e.customSteps = append(e.customSteps, customSteps...)
	}
}

// selectRenderer picks the renderer for a blueprint.
func (e *Engine) selectRenderer(bp Blueprint) Renderer {
	if e.rendererRegistry == nil {
		return e.renderer
	}
	if bp.RendererName != "" {
		if r, ok := e.rendererRegistry[bp.RendererName]; ok {
			return r
		}
	}
	return e.renderer
}

// DefaultModelContextWindow is the default token context window (128K for GPT-4o/Gemini 1.5).
const DefaultModelContextWindow = 128000

// DefaultResponseReserve is the default token budget reserved for LLM response output.
const DefaultResponseReserve = 8000

// AssembleOptions configures an assembly run.
type AssembleOptions struct {
	ModelContextWindow int
	ResponseReserve    int
	ExternalTokens     int
}

func (o AssembleOptions) withDefaults() AssembleOptions {
	if o.ModelContextWindow == 0 {
		o.ModelContextWindow = DefaultModelContextWindow
	}
	if o.ResponseReserve == 0 {
		o.ResponseReserve = DefaultResponseReserve
	}
	return o
}

// Assemble executes the full context assembly pipeline:
// validate → preamble → retrieve → deduplicate → allocate → gate → render → hooks.
func (e *Engine) Assemble(
	ctx context.Context,
	bp Blueprint,
	params map[string]string,
	opts AssembleOptions,
) (*AssembledContext, error) {
	startTime := time.Now()
	opts = opts.withDefaults()

	select {
	case <-ctx.Done():
		return nil, errors.E("Assemble", "context cancelled", ctx.Err())
	default:
	}

	if err := bp.Validate(); err != nil {
		e.logger.Error("blueprint validation failed", "error", err, "blueprint", bp.Name)
		return nil, err
	}

	state := &AssemblyState{
		Blueprint:          bp,
		Params:             params,
		ModelContextWindow: opts.ModelContextWindow,
		ResponseReserve:    opts.ResponseReserve,
	}

	pipelineSteps := []AssemblyStep{
		&PreambleStep{Renderer: e.selectRenderer(bp), Tokenizer: e.tokenizer},
		&RetrieveStep{},
		&DedupStep{Deduplicator: e.deduplicator},
		&AllocateStep{},
		&GateStep{},
		&AnonymizeStep{Anonymizer: e.anonymizer},
		&RenderStep{Renderer: e.selectRenderer(bp)},
	}
	pipelineSteps = append(pipelineSteps, e.customSteps...)
	chain := NewStepChain(pipelineSteps...)

	if err := chain.Run(ctx, state); err != nil {
		return nil, err
	}

	e.logger.Info("context assembly completed successfully",
		"blueprint", bp.Name,
		"audit_id", state.AuditID,
		"duration", time.Since(startTime),
		"total_budget", state.BudgetReport.Total,
		"used_budget", state.BudgetReport.Used,
	)

	assembled := &AssembledContext{
		Preamble:       state.Preamble,
		Prompt:         state.Prompt,
		TokenUsage:     state.TokenUsage,
		Truncated:      state.Truncated,
		BudgetReport:   state.BudgetReport,
		GateResults:    state.GateResults,
		Blocked:        state.Blocked,
		AuditID:        state.AuditID,
		AssembledAt:    time.Now(),
		AllocatedItems: state.Allocated,
	}

	hookStep := NewHookStep(e, assembled)
	if err := hookStep.Run(ctx, state); err != nil {
		return nil, err
	}

	return assembled, nil
}

// ApplyOutputHooks runs all output hooks on the generated text.
func (e *Engine) ApplyOutputHooks(ctx context.Context, output string, assembled *AssembledContext) (string, error) {
	for _, hook := range e.outputHooks {
		modified, err := hook.AfterGeneration(ctx, output, assembled)
		if err != nil {
			e.logger.Error("output hook failed",
				"hook", hook.Name(),
				"error", err,
			)
			return output, err
		}
		output = modified
	}
	return output, nil
}

// Note on concurrency: An Engine is safe to call from multiple goroutines.
// All configuration is set at construction time via EngineOption; there are
// no exported mutable fields to race on.
