package compact

import (
	"context"
	"fmt"
	"strings"
	"testing"

	"github.com/aleconstancio/arandu/v2/behavior/session"
	"github.com/aleconstancio/arandu/v2/domain"
)

// mockLLMClient returns predefined completions.
type mockLLMClient struct {
	completion domain.Completion
	err        error
	calls      int
}

func (m *mockLLMClient) Complete(_ context.Context, _ []domain.Message, _ []string, _ domain.RequestOptions) (domain.Completion, error) {
	m.calls++
	return m.completion, m.err
}

func (m *mockLLMClient) CompleteStream(_ context.Context, _ []domain.Message, _ []string, _ domain.RequestOptions) (<-chan domain.StreamChunk, error) {
	return nil, nil
}

func TestShouldCompact(t *testing.T) {
	store := session.NewMemoryStore()
	llm := &mockLLMClient{}
	compactor := NewCompactor(llm, store)

	// Create a session with small content (well under threshold)
	sesh, err := store.Create(context.Background(), "default")
	if err != nil {
		t.Fatal(err)
	}
	turn := session.Turn{
		ID:      "turn-1",
		Role:    "user",
		Content: "Hello, short message",
	}
	if err := store.AddTurn(context.Background(), "default", sesh.ID, turn, 0); err != nil {
		t.Fatal(err)
	}

	should, err := compactor.ShouldCompact(context.Background(), sesh.ID)
	if err != nil {
		t.Fatalf("ShouldCompact() error = %v", err)
	}
	if should {
		t.Error("ShouldCompact() = true for small session, want false")
	}
}

func TestShouldCompact_LargeSession(t *testing.T) {
	store := session.NewMemoryStore()
	llm := &mockLLMClient{}

	// Use a small context window so we can easily exceed it
	compactor := NewCompactor(llm, store,
		WithMaxContextWindow(1000),
		WithThreshold(0.9),
	)

	sesh, err := store.Create(context.Background(), "default")
	if err != nil {
		t.Fatal(err)
	}

	// 500 chars * 20 turns = 10000 chars => ~2500 tokens, well above 900 threshold
	for i := 0; i < 20; i++ {
		turn := session.Turn{
			ID:      fmt.Sprintf("turn-%d", i),
			Role:    "user",
			Content: strings.Repeat("x", 500),
		}
		if err := store.AddTurn(context.Background(), "default", sesh.ID, turn, 0); err != nil {
			t.Fatal(err)
		}
	}

	should, err := compactor.ShouldCompact(context.Background(), sesh.ID)
	if err != nil {
		t.Fatalf("ShouldCompact() error = %v", err)
	}
	if !should {
		t.Error("ShouldCompact() = false for large session, want true")
	}
}

func TestCompact(t *testing.T) {
	store := session.NewMemoryStore()
	llm := &mockLLMClient{
		completion: domain.Completion{
			Text: "Summary: Discussed testing patterns and compaction.",
		},
	}
	compactor := NewCompactor(llm, store)

	sesh, err := store.Create(context.Background(), "default")
	if err != nil {
		t.Fatal(err)
	}

	// Add a few turns
	for i := 0; i < 4; i++ {
		role := "user"
		if i%2 == 1 {
			role = "assistant"
		}
		turn := session.Turn{
			ID:      fmt.Sprintf("turn-%d", i),
			Role:    role,
			Content: fmt.Sprintf("Message %d content here", i),
		}
		if err := store.AddTurn(context.Background(), "default", sesh.ID, turn, 0); err != nil {
			t.Fatal(err)
		}
	}

	if err := compactor.Compact(context.Background(), sesh.ID); err != nil {
		t.Fatalf("Compact() error = %v", err)
	}

	if llm.calls != 1 {
		t.Errorf("LLM calls = %d, want 1", llm.calls)
	}

	// After compaction with maxTurns=1, only the summary turn remains
	updated, err := store.Get(context.Background(), "default", sesh.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(updated.Turns) != 1 {
		t.Fatalf("turns after compact = %d, want 1", len(updated.Turns))
	}
	summaryTurn := updated.Turns[0]
	if !strings.Contains(summaryTurn.Content, "[Conversation Summary]") {
		t.Errorf("summary turn content missing marker: %s", summaryTurn.Content)
	}
	if !strings.Contains(summaryTurn.Content, "Summary: Discussed testing patterns") {
		t.Errorf("summary turn content missing summary text: %s", summaryTurn.Content)
	}
	if summaryTurn.Role != "assistant" {
		t.Errorf("summary turn role = %q, want %q", summaryTurn.Role, "assistant")
	}
}

func TestCompact_EmptySession(t *testing.T) {
	store := session.NewMemoryStore()
	llm := &mockLLMClient{}
	compactor := NewCompactor(llm, store)

	sesh, err := store.Create(context.Background(), "default")
	if err != nil {
		t.Fatal(err)
	}

	if err := compactor.Compact(context.Background(), sesh.ID); err != nil {
		t.Fatalf("Compact() error = %v", err)
	}

	if llm.calls != 0 {
		t.Errorf("LLM calls = %d for empty session, want 0", llm.calls)
	}
}
