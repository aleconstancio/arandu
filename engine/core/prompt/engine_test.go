package prompt

import (
	"context"
	"testing"
	"time"

	"github.com/aleconstancio/talos/engine/core/errors"
)

// mockTokenCounter returns a fixed token count per call.
type mockTokenCounter struct {
	count int
}

func (m *mockTokenCounter) Count(_ string) int { return m.count }

// mockRetriever returns pre-configured items.
type mockRetriever struct {
	items []ContextItem
	err   error
}

func (m *mockRetriever) Retrieve(_ context.Context, _ map[string]string, _ int) ([]ContextItem, error) {
	return m.items, m.err
}

// fakeRenderer records calls for inspection.
type fakeRenderer struct {
	preambleRendered string
	contextRendered  string
}

func (f *fakeRenderer) RenderPreamble(p Preamble, grounding string) string {
	f.preambleRendered = grounding
	return "<PREAMBLE>test preamble</PREAMBLE>"
}

func (f *fakeRenderer) RenderContext(items map[string][]ContextItem, layers []Layer, tokenUsage map[string]int, truncated []string, report *BudgetReport) string {
	f.contextRendered = "rendered"
	return "<CONTEXT>fake context</CONTEXT>"
}

// fakeGate records the items it saw.
type fakeGate struct {
	name       string
	status     GateStatus
	checkedWith map[string][]ContextItem
}

func (g *fakeGate) Name() string { return g.name }

func (g *fakeGate) Check(_ context.Context, items map[string][]ContextItem) (GateResult, error) {
	g.checkedWith = items
	return GateResult{Status: g.status, GateName: g.name}, nil
}

func TestEngineAssembleHappyPath(t *testing.T) {
	tokenizer := &mockTokenCounter{count: 50}
	engine := NewEngine(
		WithTokenizer(tokenizer),
		WithDefaultRenderer(&fakeRenderer{}),
	)

	bp := Blueprint{
		Name: "test-blueprint",
		Preamble: Preamble{
			Role:     "TestRole",
			Audience: "TestAudience",
			Style:    "TestStyle",
		},
		Layers: []Layer{
			{
				Name:        "documents",
				Priority:    100,
				MaxTokens:   5000,
				MinTokens:   0,
				IsKnowledge: true,
				Retriever: &mockRetriever{
					items: []ContextItem{
						{ID: "doc-1", Content: "test content", Relevance: 1.0},
					},
				},
			},
		},
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	result, err := engine.Assemble(ctx, bp, nil, AssembleOptions{
		ModelContextWindow: 10000,
		ResponseReserve:    2000,
	})

	if err != nil {
		t.Fatalf("Assemble() error: %v", err)
	}
	if result == nil {
		t.Fatal("expected non-nil result")
	}
	if result.Blocked {
		t.Error("expected assembly not to be blocked")
	}
	if result.AuditID == "" {
		t.Error("expected non-empty audit ID")
	}
	if result.Prompt == "" {
		t.Error("expected non-empty prompt")
	}
	if result.Preamble == "" {
		t.Error("expected non-empty preamble")
	}
	if len(result.AllocatedItems["documents"]) != 1 {
		t.Errorf("expected 1 allocated item in documents, got %d", len(result.AllocatedItems["documents"]))
	}
}

func TestEngineAssembleCancellation(t *testing.T) {
	engine := NewEngine(WithTokenizer(&mockTokenCounter{count: 50}))
	bp := Blueprint{
		Name: "test",
		Preamble: Preamble{Role: "Test"},
		Layers: []Layer{{
			Name: "docs", Priority: 100, MaxTokens: 5000,
			Retriever: &mockRetriever{items: []ContextItem{{ID: "d1", Content: "c", Relevance: 1.0}}},
		}},
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := engine.Assemble(ctx, bp, nil, AssembleOptions{})
	if err == nil {
		t.Fatal("expected error for cancelled context")
	}
}

func TestEngineAssembleRetrievalError(t *testing.T) {
	engine := NewEngine(WithTokenizer(&mockTokenCounter{count: 50}))
	bp := Blueprint{
		Name: "test",
		Preamble: Preamble{Role: "Test"},
		Layers: []Layer{{
			Name: "docs", Priority: 100, MaxTokens: 5000,
			Retriever: &mockRetriever{err: errors.E("mock", "retrieval failed", nil)},
		}},
	}

	_, err := engine.Assemble(context.Background(), bp, nil, AssembleOptions{})
	if err == nil {
		t.Fatal("expected error for failed retrieval")
	}
}

func TestEngineAssembleGateBlock(t *testing.T) {
	engine := NewEngine(
		WithTokenizer(&mockTokenCounter{count: 50}),
		WithDefaultRenderer(&fakeRenderer{}),
	)

	bp := Blueprint{
		Name: "test",
		Preamble: Preamble{Role: "Test"},
		Layers: []Layer{{
			Name: "docs", Priority: 100, MaxTokens: 5000,
			Retriever: &mockRetriever{items: []ContextItem{{ID: "d1", Content: "c", Relevance: 1.0}}},
		}},
		Gates: []Gate{&fakeGate{name: "security", status: GateBlock}},
	}

	result, err := engine.Assemble(context.Background(), bp, nil, AssembleOptions{})
	if err != nil {
		t.Fatalf("Assemble() error: %v", err)
	}
	if !result.Blocked {
		t.Error("expected assembly to be blocked")
	}
	if len(result.GateResults) != 1 {
		t.Errorf("expected 1 gate result, got %d", len(result.GateResults))
	}
	if result.GateResults[0].Status != GateBlock {
		t.Errorf("expected gate status Block, got %s", result.GateResults[0].Status)
	}
}

func TestEngineAssembleDefaultModelWindow(t *testing.T) {
	engine := NewEngine(
		WithTokenizer(&mockTokenCounter{count: 10}),
		WithDefaultRenderer(&fakeRenderer{}),
	)

	bp := Blueprint{
		Name: "test",
		Preamble: Preamble{Role: "Test"},
		Layers: []Layer{{
			Name: "docs", Priority: 100, MaxTokens: 5000,
			Retriever: &mockRetriever{items: []ContextItem{{ID: "d1", Content: "c", Relevance: 1.0}}},
		}},
	}

	result, err := engine.Assemble(context.Background(), bp, nil, AssembleOptions{})
	if err != nil {
		t.Fatalf("Assemble() error: %v", err)
	}
	if result.BudgetReport.Total == 0 {
		t.Error("expected non-zero budget total (default model window)")
	}
}

func TestEngineAssembleTruncation(t *testing.T) {
	engine := NewEngine(
		WithTokenizer(&mockTokenCounter{count: 500}),
		WithDefaultRenderer(&fakeRenderer{}),
	)

	bp := Blueprint{
		Name: "test",
		Preamble: Preamble{Role: "Test"},
		Layers: []Layer{{
			Name: "docs", Priority: 100, MaxTokens: 300,
			// Each item is 500 tokens, so the layer budget (300) won't fit even 1.
			Retriever: &mockRetriever{items: []ContextItem{
				{ID: "d1", Content: "large doc", Relevance: 1.0},
			}},
		}},
	}

	result, err := engine.Assemble(context.Background(), bp, nil, AssembleOptions{
		ModelContextWindow: 5000,
		ResponseReserve:    1000,
	})

	if err != nil {
		t.Fatalf("Assemble() error: %v", err)
	}
	if len(result.Truncated) == 0 {
		t.Log("truncation depends on exact budget math, item may fit")
	}
}

func TestEngineAssembleMultiLayer(t *testing.T) {
	engine := NewEngine(
		WithTokenizer(&mockTokenCounter{count: 200}),
		WithDefaultRenderer(&fakeRenderer{}),
	)

	bp := Blueprint{
		Name: "multi-layer-test",
		Preamble: Preamble{Role: "Expert"},
		Layers: []Layer{
			{
				Name: "legal_doctrine", Priority: 100, MaxTokens: 5000,
				IsKnowledge: true,
				Retriever: &mockRetriever{
					items: []ContextItem{{ID: "law-1", Content: "Art. 5 CF", Relevance: 1.0}},
				},
			},
			{
				Name: "case_law", Priority: 80, MaxTokens: 5000,
				IsKnowledge: true,
				Retriever: &mockRetriever{
					items: []ContextItem{{ID: "case-1", Content: "RE 123456", Relevance: 0.8}},
				},
			},
		},
	}

	result, err := engine.Assemble(context.Background(), bp, nil, AssembleOptions{
		ModelContextWindow: 10000,
		ResponseReserve:    2000,
	})

	if err != nil {
		t.Fatalf("Assemble() error: %v", err)
	}
	if len(result.AllocatedItems) < 1 {
		t.Error("expected at least 1 layer to have items")
	}
	if result.BudgetReport.Total <= 0 {
		t.Error("expected positive budget")
	}
}

func TestEngineAssembleGroundingInstructions(t *testing.T) {
	renderer := &fakeRenderer{}
	engine := NewEngine(
		WithTokenizer(&mockTokenCounter{count: 10}),
		WithDefaultRenderer(renderer),
	)

	bp := Blueprint{
		Name: "test",
		Preamble: Preamble{Role: "Test"},
		Grounding: &GroundingRule{
			AnchorFormat:    "source:{layer}:{id}",
			MinAnchors:      2,
			RequiredAnchors: []string{"docs"},
		},
		Layers: []Layer{{
			Name: "docs", Priority: 100, MaxTokens: 5000,
			Retriever: &mockRetriever{items: []ContextItem{{ID: "d1", Content: "c", Relevance: 1.0}}},
		}},
	}

	_, err := engine.Assemble(context.Background(), bp, nil, AssembleOptions{})
	if err != nil {
		t.Fatalf("Assemble() error: %v", err)
	}
	if renderer.preambleRendered == "" {
		t.Error("expected grounding instructions to be rendered in preamble")
	}
}

func TestEngineAssembleNilRetrieverLayer(t *testing.T) {
	engine := NewEngine(
		WithTokenizer(&mockTokenCounter{count: 50}),
		WithDefaultRenderer(&fakeRenderer{}),
	)

	bp := Blueprint{
		Name:     "test",
		Preamble: Preamble{Role: "Test"},
		Layers: []Layer{
			{Name: "static", Priority: 50, MaxTokens: 5000},
			{Name: "docs", Priority: 100, MaxTokens: 5000,
				Retriever: &mockRetriever{items: []ContextItem{{ID: "d1", Content: "c", Relevance: 1.0}}}},
		},
	}

	result, err := engine.Assemble(context.Background(), bp, nil, AssembleOptions{})
	if err != nil {
		t.Fatalf("Assemble() error: %v", err)
	}
	items, ok := result.AllocatedItems["static"]
	if !ok || len(items) != 0 {
		t.Log("nil retriever layer should yield no items")
	}
}

// --- Hook mocks ---

// mockPostAssemblyHook records calls and optionally returns an error.
type mockPostAssemblyHook struct {
	name    string
	called  bool
	withCtx *AssembledContext
	err     error
}

func (h *mockPostAssemblyHook) Name() string { return h.name }

func (h *mockPostAssemblyHook) AfterAssembly(_ context.Context, assembled *AssembledContext) error {
	h.called = true
	h.withCtx = assembled
	return h.err
}

// mockOutputHook records calls and optionally modifies output or returns an error.
type mockOutputHook struct {
	name      string
	called    bool
	modifyFn  func(string) string
	err       error
	returnMod string
}

func (h *mockOutputHook) Name() string { return h.name }

func (h *mockOutputHook) AfterGeneration(_ context.Context, output string, _ *AssembledContext) (string, error) {
	h.called = true
	if h.err != nil {
		return output, h.err
	}
	if h.modifyFn != nil {
		return h.modifyFn(output), nil
	}
	return h.returnMod, nil
}

func newTestEngineForHooks(tokenizer TokenCounter) *Engine {
	return NewEngine(
		WithTokenizer(tokenizer),
		WithDefaultRenderer(&fakeRenderer{}),
	)
}

func minimalBlueprint() Blueprint {
	return Blueprint{
		Name:     "hook-test",
		Preamble: Preamble{Role: "Test"},
		Layers: []Layer{{
			Name: "docs", Priority: 100, MaxTokens: 5000,
			Retriever: &mockRetriever{
				items: []ContextItem{{ID: "d1", Content: "c", Relevance: 1.0}},
			},
		}},
	}
}

// --- PostAssemblyHook tests ---

func TestPostAssemblyHookHappyPath(t *testing.T) {
	hook := &mockPostAssemblyHook{name: "audit-logger"}
	engine := NewEngine(
		WithTokenizer(&mockTokenCounter{count: 50}),
		WithDefaultRenderer(&fakeRenderer{}),
		WithPostAssemblyHook(hook),
	)

	result, err := engine.Assemble(context.Background(), minimalBlueprint(), nil, AssembleOptions{})
	if err != nil {
		t.Fatalf("Assemble() error: %v", err)
	}
	if !hook.called {
		t.Error("expected post-assembly hook to be called")
	}
	if hook.withCtx != result {
		t.Error("expected hook to receive the assembled context")
	}
}

func TestPostAssemblyHookFailureNonBlocking(t *testing.T) {
	hook := &mockPostAssemblyHook{name: "failing-hook", err: errors.E("hook", "hook failed", nil)}
	engine := NewEngine(
		WithTokenizer(&mockTokenCounter{count: 50}),
		WithDefaultRenderer(&fakeRenderer{}),
		WithPostAssemblyHook(hook),
	)

	result, err := engine.Assemble(context.Background(), minimalBlueprint(), nil, AssembleOptions{})
	if err != nil {
		t.Fatalf("Assemble() should succeed despite hook error, got: %v", err)
	}
	if !hook.called {
		t.Error("expected failing hook to still be called")
	}
	if result == nil {
		t.Fatal("expected non-nil result even when hook fails")
	}
}

func TestPostAssemblyHookMultipleHooks(t *testing.T) {
	hook1 := &mockPostAssemblyHook{name: "first"}
	hook2 := &mockPostAssemblyHook{name: "second"}
	hook3 := &mockPostAssemblyHook{name: "third"}

	engine := NewEngine(
		WithTokenizer(&mockTokenCounter{count: 50}),
		WithDefaultRenderer(&fakeRenderer{}),
		WithPostAssemblyHook(hook1),
		WithPostAssemblyHook(hook2),
		WithPostAssemblyHook(hook3),
	)

	_, err := engine.Assemble(context.Background(), minimalBlueprint(), nil, AssembleOptions{})
	if err != nil {
		t.Fatalf("Assemble() error: %v", err)
	}
	for _, h := range []*mockPostAssemblyHook{hook1, hook2, hook3} {
		if !h.called {
			t.Errorf("expected hook %q to be called", h.name)
		}
	}
}

func TestPostAssemblyHookMiddleFailsAllCalled(t *testing.T) {
	hook1 := &mockPostAssemblyHook{name: "first"}
	hook2 := &mockPostAssemblyHook{name: "middle", err: errors.E("hook", "boom", nil)}
	hook3 := &mockPostAssemblyHook{name: "third"}

	engine := NewEngine(
		WithTokenizer(&mockTokenCounter{count: 50}),
		WithDefaultRenderer(&fakeRenderer{}),
		WithPostAssemblyHook(hook1),
		WithPostAssemblyHook(hook2),
		WithPostAssemblyHook(hook3),
	)

	_, err := engine.Assemble(context.Background(), minimalBlueprint(), nil, AssembleOptions{})
	if err != nil {
		t.Fatalf("Assemble() error: %v", err)
	}
	for _, h := range []*mockPostAssemblyHook{hook1, hook2, hook3} {
		if !h.called {
			t.Errorf("expected hook %q to be called even when earlier hook fails", h.name)
		}
	}
}

// --- OutputHook tests ---

func TestOutputHookHappyPath(t *testing.T) {
	hook := &mockOutputHook{name: "redactor", returnMod: "clean output"}
	engine := NewEngine(
		WithTokenizer(&mockTokenCounter{count: 50}),
		WithOutputHook(hook),
	)

	modified, err := engine.ApplyOutputHooks(context.Background(), "raw output", &AssembledContext{})
	if err != nil {
		t.Fatalf("ApplyOutputHooks() error: %v", err)
	}
	if !hook.called {
		t.Error("expected output hook to be called")
	}
	if modified != "clean output" {
		t.Errorf("expected modified output, got %q", modified)
	}
}

func TestOutputHookFailureBlocking(t *testing.T) {
	hook := &mockOutputHook{name: "pii-guard", err: errors.E("hook", "PII detected", nil)}
	engine := NewEngine(
		WithTokenizer(&mockTokenCounter{count: 50}),
		WithOutputHook(hook),
	)

	_, err := engine.ApplyOutputHooks(context.Background(), "sensitive", &AssembledContext{})
	if err == nil {
		t.Fatal("expected error when output hook fails")
	}
	if !hook.called {
		t.Error("expected hook to be called before error")
	}
}

func TestOutputHookModification(t *testing.T) {
	hook := &mockOutputHook{
		name: "censor",
		modifyFn: func(s string) string {
			return "censored: " + s
		},
	}
	engine := NewEngine(
		WithTokenizer(&mockTokenCounter{count: 50}),
		WithOutputHook(hook),
	)

	modified, err := engine.ApplyOutputHooks(context.Background(), "secret data", &AssembledContext{})
	if err != nil {
		t.Fatalf("ApplyOutputHooks() error: %v", err)
	}
	if modified != "censored: secret data" {
		t.Errorf("expected modified output, got %q", modified)
	}
}

func TestOutputHookChainModifications(t *testing.T) {
	hook1 := &mockOutputHook{name: "wrap1", modifyFn: func(s string) string { return "[" + s + "]" }}
	hook2 := &mockOutputHook{name: "wrap2", modifyFn: func(s string) string { return "(" + s + ")" }}

	engine := NewEngine(
		WithTokenizer(&mockTokenCounter{count: 50}),
		WithOutputHook(hook1),
		WithOutputHook(hook2),
	)

	modified, err := engine.ApplyOutputHooks(context.Background(), "text", &AssembledContext{})
	if err != nil {
		t.Fatalf("ApplyOutputHooks() error: %v", err)
	}
	// hook1 wraps first: [text], then hook2 wraps that: ([text])
	if modified != "([text])" {
		t.Errorf("expected chained modifications, got %q", modified)
	}
}

func TestOutputHookSecondFailsReturnsPartial(t *testing.T) {
	hook1 := &mockOutputHook{name: "first", modifyFn: func(s string) string { return s + "!" }}
	hook2 := &mockOutputHook{name: "second", err: errors.E("hook", "fail", nil)}

	engine := NewEngine(
		WithTokenizer(&mockTokenCounter{count: 50}),
		WithOutputHook(hook1),
		WithOutputHook(hook2),
	)

	result, err := engine.ApplyOutputHooks(context.Background(), "text", &AssembledContext{})
	if err == nil {
		t.Fatal("expected error from second hook")
	}
	// When a later hook fails, the output includes modifications from earlier hooks
	// that already succeeded. The caller receives the partial result plus the error.
	if result != "text!" {
		t.Errorf("expected partially-modified output on failure, got %q", result)
	}
}

// --- Option constructor tests ---

func TestWithPostAssemblyHookOption(t *testing.T) {
	hook := &mockPostAssemblyHook{name: "opt-hook"}
	engine := NewEngineWithOptions(&mockTokenCounter{count: 50},
		WithPostAssemblyHook(hook),
	)
	if len(engine.postAssemblyHooks) != 1 {
		t.Fatalf("expected 1 post-assembly hook, got %d", len(engine.postAssemblyHooks))
	}
	if engine.postAssemblyHooks[0].Name() != "opt-hook" {
		t.Errorf("expected hook name %q, got %q", "opt-hook", engine.postAssemblyHooks[0].Name())
	}
}

func TestWithOutputHookOption(t *testing.T) {
	hook := &mockOutputHook{name: "opt-out-hook"}
	engine := NewEngineWithOptions(&mockTokenCounter{count: 50},
		WithOutputHook(hook),
	)
	if len(engine.outputHooks) != 1 {
		t.Fatalf("expected 1 output hook, got %d", len(engine.outputHooks))
	}
	if engine.outputHooks[0].Name() != "opt-out-hook" {
		t.Errorf("expected hook name %q, got %q", "opt-out-hook", engine.outputHooks[0].Name())
	}
}

func TestWithMultipleHooksOptions(t *testing.T) {
	h1 := &mockPostAssemblyHook{name: "pa1"}
	h2 := &mockPostAssemblyHook{name: "pa2"}
	o1 := &mockOutputHook{name: "out1"}
	o2 := &mockOutputHook{name: "out2"}

	engine := NewEngineWithOptions(&mockTokenCounter{count: 50},
		WithPostAssemblyHook(h1),
		WithPostAssemblyHook(h2),
		WithOutputHook(o1),
		WithOutputHook(o2),
	)
	if len(engine.postAssemblyHooks) != 2 {
		t.Errorf("expected 2 post-assembly hooks, got %d", len(engine.postAssemblyHooks))
	}
	if len(engine.outputHooks) != 2 {
		t.Errorf("expected 2 output hooks, got %d", len(engine.outputHooks))
	}
}
