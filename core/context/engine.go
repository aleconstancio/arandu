package maat

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/aleconstancio/thoth/go-libs/compliance"
	"github.com/aleconstancio/thoth/go-libs/util/errors"
)

// PostAssemblyHook runs after context assembly completes.
type PostAssemblyHook interface {
	Name() string
	AfterAssembly(ctx context.Context, assembled *AssembledContext) error
}

// OutputHook runs after LLM generation, can modify output.
type OutputHook interface {
	Name() string
	AfterGeneration(ctx context.Context, output string, assembled *AssembledContext) (string, error)
}

// Engine coordinates retrieval, budgeting, gating, and rendering.
type Engine struct {
	Tokenizer         TokenCounter
	Deduplicator      *Deduplicator
	Renderer          Renderer
	RendererRegistry  map[string]Renderer
	Logger            *slog.Logger
	PostAssemblyHooks []PostAssemblyHook
	OutputHooks       []OutputHook
	Anonymizer        *compliance.PipelineAnonymizer
	customSteps       []AssemblyStep
}

// NewEngine creates an engine with the given token counter.
// If tokenizer is nil, a SimpleTokenCounter is used (word-count heuristic).
func NewEngine(tokenizer TokenCounter) *Engine {
	if tokenizer == nil {
		tokenizer = &SimpleTokenCounter{}
	}
	return &Engine{
		Tokenizer:        tokenizer,
		Deduplicator:     NewDeduplicator(DefaultJaccardThreshold),
		Renderer:         &XMLRenderer{},
		RendererRegistry: make(map[string]Renderer),
		Logger:           slog.Default(),
	}
}

// EngineOption configures an Engine.
type EngineOption func(*Engine)

// WithRenderer registers a named renderer in the engine's registry.
// Blueprints can select it via the RendererName field.
func WithRenderer(name string, r Renderer) EngineOption {
	return func(e *Engine) {
		e.RendererRegistry[name] = r
	}
}

// WithDefaultRenderer sets the default renderer (used when blueprint has no RendererName).
func WithDefaultRenderer(r Renderer) EngineOption {
	return func(e *Engine) {
		e.Renderer = r
	}
}

// WithPostAssemblyHook appends a hook that runs after context assembly completes.
// Post-assembly hooks are non-blocking: if a hook returns an error it is logged
// but does not abort the pipeline. This is intentional — these hooks are designed
// for audit logging, telemetry, and other observability tasks that should never
// prevent a valid assembly from reaching the caller.
func WithPostAssemblyHook(h PostAssemblyHook) EngineOption {
	return func(e *Engine) {
		e.PostAssemblyHooks = append(e.PostAssemblyHooks, h)
	}
}

// WithOutputHook appends a hook that runs after LLM generation, with the ability
// to modify output text. Output hooks are blocking: if a hook returns an error
// the error propagates to the caller and the pipeline stops. This is intentional
// — these hooks enforce post-flight constraints like PII redaction or content
// policy compliance where failing to apply the hook would be worse than aborting.
func WithOutputHook(h OutputHook) EngineOption {
	return func(e *Engine) {
		e.OutputHooks = append(e.OutputHooks, h)
	}
}

// WithAnonymizer sets a pipeline anonymizer that redacts PII from context items
// before LLM processing. The anonymizer runs after allocation and before rendering.
func WithAnonymizer(a *compliance.PipelineAnonymizer) EngineOption {
	return func(e *Engine) {
		e.Anonymizer = a
	}
}

// WithCustomSteps appends custom assembly steps after the default chain.
func WithCustomSteps(steps ...AssemblyStep) EngineOption {
	return func(e *Engine) {
		e.customSteps = append(e.customSteps, steps...)
	}
}

// NewEngineWithOptions creates an engine with custom options.
func NewEngineWithOptions(tokenizer TokenCounter, opts ...EngineOption) *Engine {
	e := NewEngine(tokenizer)
	for _, opt := range opts {
		opt(e)
	}
	return e
}

// selectRenderer picks the renderer for a blueprint.
func (e *Engine) selectRenderer(bp Blueprint) Renderer {
	if e.RendererRegistry == nil {
		return e.Renderer
	}
	if bp.RendererName != "" {
		if r, ok := e.RendererRegistry[bp.RendererName]; ok {
			return r
		}
	}
	return e.Renderer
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

	select { case <-ctx.Done(): return nil, errors.E("Assemble", "context cancelled", ctx.Err()); default: }

	if err := bp.Validate(); err != nil {
		e.Logger.Error("blueprint validation failed", "error", err, "blueprint", bp.Name)
		return nil, err
	}

	state := &AssemblyState{
		Blueprint:          bp,
		Params:             params,
		ModelContextWindow: opts.ModelContextWindow,
		ResponseReserve:    opts.ResponseReserve,
	}

	steps := []AssemblyStep{
		&PreambleStep{Renderer: e.selectRenderer(bp), Tokenizer: e.Tokenizer},
		&RetrieveStep{},
		&DedupStep{Deduplicator: e.Deduplicator},
		&AllocateStep{},
		&GateStep{},
		&AnonymizeStep{Anonymizer: e.Anonymizer},
		&RenderStep{Renderer: e.selectRenderer(bp)},
	}
	steps = append(steps, e.customSteps...)
	chain := NewStepChain(steps...)

	if err := chain.Run(ctx, state); err != nil {
		return nil, err
	}

	e.Logger.Info("context assembly completed successfully",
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

// renderGroundingInstructions generates the grounding instruction string
// from the blueprint's GroundingRule and the available layer/item IDs.
func renderGroundingInstructions(rule *GroundingRule, layers []Layer) string {
	if rule == nil {
		return ""
	}

	var b []string
	b = append(b, "CITATION REQUIRED: Reference source items using the format "+rule.AnchorFormat)
	if len(rule.RequiredAnchors) > 0 {
		b = append(b, fmt.Sprintf("Required sources: %v", rule.RequiredAnchors))
	}
	if rule.MinAnchors > 0 {
		b = append(b, fmt.Sprintf("Minimum citations: %d", rule.MinAnchors))
	}
	return joinNonEmpty(b, "\n")
}

func joinNonEmpty(parts []string, sep string) string {
	var nonEmpty []string
	for _, p := range parts {
		if p != "" {
			nonEmpty = append(nonEmpty, p)
		}
	}
	return join(nonEmpty, sep)
}

func join(s []string, sep string) string {
	if len(s) == 0 {
		return ""
	}
	result := s[0]
	for _, part := range s[1:] {
		result += sep + part
	}
	return result
}

// ApplyOutputHooks runs all output hooks on the generated text.
func (e *Engine) ApplyOutputHooks(ctx context.Context, output string, assembled *AssembledContext) (string, error) {
	for _, hook := range e.OutputHooks {
		modified, err := hook.AfterGeneration(ctx, output, assembled)
		if err != nil {
			e.Logger.Error("output hook failed",
				"hook", hook.Name(),
				"error", err,
			)
			return output, err
		}
		output = modified
	}
	return output, nil
}

// Note on concurrency: An Engine's exported fields may be mutated concurrently.
// The caller should not modify Tokenizer, Deduplicator, Renderer, Logger,
// PostAssemblyHooks, or OutputHooks while a call to Assemble is in-flight.
// Assemble itself is safe to call from multiple goroutines provided the above
// fields are not written concurrently.
