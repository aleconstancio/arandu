package maat

import (
	"context"
	"fmt"
	"log/slog"
	"sort"
	"time"

	"github.com/google/uuid"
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
// retrieve → deduplicate → allocate → gate → render.
func (e *Engine) Assemble(
	ctx context.Context,
	bp Blueprint,
	params map[string]string,
	opts AssembleOptions,
) (*AssembledContext, error) {
	startTime := time.Now()
	opts = opts.withDefaults()

	select { case <-ctx.Done(): return nil, &Error{Op: "Assemble", Msg: "context cancelled", Err: ctx.Err()}; default: }

	if err := bp.Validate(); err != nil {
		e.Logger.Error("blueprint validation failed", "error", err, "blueprint", bp.Name)
		return nil, err
	}

	auditID := uuid.New().String()

	e.Logger.Info("starting context assembly pipeline",
		"blueprint", bp.Name,
		"audit_id", auditID,
		"params", params,
	)

	window := ContextWindow{
		ModelLimit:      opts.ModelContextWindow,
		ResponseReserve: opts.ResponseReserve,
		ExternalTokens:  opts.ExternalTokens,
	}

	// 1. Measure preamble tokens.
	groundingInstr := renderGroundingInstructions(bp.Grounding, bp.Layers)
	renderer := e.selectRenderer(bp)
	preambleText := renderer.RenderPreamble(bp.Preamble, groundingInstr)
	preambleTokens := e.Tokenizer.Count(preambleText)
	window = window.WithPreamble(preambleTokens)

	assemblyBudget := window.AssemblyBudget()

	// 2. Retrieve items for each layer.
	retrieved := make(map[string][]ContextItem, len(bp.Layers))
	for _, layer := range bp.Layers {
		if layer.Retriever == nil {
			retrieved[layer.Name] = nil
			continue
		}

		e.Logger.Debug("retrieving context items for layer",
			"layer", layer.Name,
			"audit_id", auditID,
		)

		// Per-retriever timeout (30 seconds)
		retrieveCtx, retrieveCancel := context.WithTimeout(ctx, 30*time.Second)
		items, err := layer.Retriever.Retrieve(retrieveCtx, params, layer.MaxTokens)
		retrieveCancel()

		if err != nil {
			if retrieveCtx.Err() == context.DeadlineExceeded {
				e.Logger.Warn("retriever timed out, using empty layer",
					"layer", layer.Name,
					"audit_id", auditID,
					"timeout", "30s",
				)
				retrieved[layer.Name] = nil
				continue
			}
			e.Logger.Error("retrieval failed for layer",
				"error", err,
				"layer", layer.Name,
				"audit_id", auditID,
			)
			return nil, &Error{Op: "Assemble", Msg: fmt.Sprintf("retrieve layer %q", layer.Name), Err: err}
		}

		e.Logger.Info("retrieved layer items successfully",
			"layer", layer.Name,
			"audit_id", auditID,
			"item_count", len(items),
		)

		// Measure tokens for each item.
		measured := make([]ContextItem, len(items))
		for i, item := range items {
			if item.TokenCount == 0 {
				item.TokenCount = e.Tokenizer.Count(item.Content)
			}
			measured[i] = item
		}
		retrieved[layer.Name] = measured
	}

	// 3. Deduplicate across layers (priority-sorted).
	select { case <-ctx.Done(): return nil, &Error{Op: "Assemble", Msg: "context cancelled during retrieval"}; default: }
	sortedLayers := make([]Layer, len(bp.Layers))
	copy(sortedLayers, bp.Layers)
	sort.Slice(sortedLayers, func(i, j int) bool {
		return sortedLayers[i].Priority > sortedLayers[j].Priority
	})
	deduped := e.Deduplicator.Deduplicate(sortedLayers, retrieved)

	// 4. Allocate token budgets.
	allocResult := Allocate(assemblyBudget, bp.Layers, deduped)

	if len(allocResult.Truncated) > 0 {
		e.Logger.Warn("some layers were truncated due to token budget limits",
			"audit_id", auditID,
			"truncated_layers", allocResult.Truncated,
		)
	}

	// 5. Run gates (fail closed).
	var gateResults []GateResult
	blocked := false
	for _, gate := range bp.Gates {
		result, err := gate.Check(ctx, allocResult.Items)

		if err != nil {
			e.Logger.Error("gate execution failed",
				"error", err,
				"gate", gate.Name(),
				"audit_id", auditID,
			)
			return nil, &Error{Op: "Assemble", Msg: fmt.Sprintf("gate %q", gate.Name()), Err: err}
		}

		e.Logger.Info("gate check completed",
			"gate", gate.Name(),
			"status", string(result.Status),
			"audit_id", auditID,
		)

		gateResults = append(gateResults, result)
		if result.Status == GateBlock {
			blocked = true
			e.Logger.Warn("gate blocked context assembly",
				"gate", gate.Name(),
				"reason", result.Reason,
				"audit_id", auditID,
			)
		}
	}

	// 6. Render final prompt.
	// Sort layers: knowledge first, then by priority descending.
	renderLayers := make([]Layer, len(bp.Layers))
	copy(renderLayers, bp.Layers)
	sort.Slice(renderLayers, func(i, j int) bool {
		if renderLayers[i].IsKnowledge != renderLayers[j].IsKnowledge {
			return renderLayers[i].IsKnowledge
		}
		return renderLayers[i].Priority > renderLayers[j].Priority
	})

	usedTokens := 0
	for _, v := range allocResult.TokenUsage {
		usedTokens += v
	}
	report := BudgetReport{
		Total:     assemblyBudget,
		Used:      usedTokens,
		Remaining: assemblyBudget - usedTokens,
	}

	prompt := renderer.RenderContext(
		allocResult.Items, renderLayers, allocResult.TokenUsage, allocResult.Truncated, &report,
	)

	duration := time.Since(startTime)
	e.Logger.Info("context assembly completed successfully",
		"blueprint", bp.Name,
		"audit_id", auditID,
		"duration", duration,
		"total_budget", report.Total,
		"used_budget", report.Used,
	)

	assembled := &AssembledContext{
		Preamble:       preambleText,
		Prompt:         prompt,
		TokenUsage:     allocResult.TokenUsage,
		Truncated:      allocResult.Truncated,
		BudgetReport:   report,
		GateResults:    gateResults,
		Blocked:        blocked,
		AuditID:        auditID,
		AssembledAt:    time.Now(),
		AllocatedItems: allocResult.Items,
	}

	// 7. Run post-assembly hooks
	for _, hook := range e.PostAssemblyHooks {
		if err := hook.AfterAssembly(ctx, assembled); err != nil {
			e.Logger.Error("post-assembly hook failed",
				"hook", hook.Name(),
				"error", err,
				"audit_id", auditID,
			)
			// Hooks are non-blocking, log and continue
		}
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
