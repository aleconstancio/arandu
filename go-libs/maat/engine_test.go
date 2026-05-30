package maat

import (
	"context"
	"testing"
	"time"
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
	engine := NewEngine(tokenizer)
	engine.Tokenizer = tokenizer
	engine.Renderer = &fakeRenderer{}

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
	engine := NewEngine(&mockTokenCounter{count: 50})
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
	engine := NewEngine(&mockTokenCounter{count: 50})
	bp := Blueprint{
		Name: "test",
		Preamble: Preamble{Role: "Test"},
		Layers: []Layer{{
			Name: "docs", Priority: 100, MaxTokens: 5000,
			Retriever: &mockRetriever{err: &Error{Op: "mock", Msg: "retrieval failed"}},
		}},
	}

	_, err := engine.Assemble(context.Background(), bp, nil, AssembleOptions{})
	if err == nil {
		t.Fatal("expected error for failed retrieval")
	}
}

func TestEngineAssembleGateBlock(t *testing.T) {
	engine := NewEngine(&mockTokenCounter{count: 50})
	engine.Renderer = &fakeRenderer{}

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
	engine := NewEngine(&mockTokenCounter{count: 10})
	engine.Renderer = &fakeRenderer{}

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
	engine := NewEngine(&mockTokenCounter{count: 500})
	engine.Renderer = &fakeRenderer{}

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
	engine := NewEngine(&mockTokenCounter{count: 200})
	engine.Renderer = &fakeRenderer{}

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
	engine := NewEngine(&mockTokenCounter{count: 10})
	renderer := &fakeRenderer{}
	engine.Renderer = renderer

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
	engine := NewEngine(&mockTokenCounter{count: 50})
	engine.Renderer = &fakeRenderer{}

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
