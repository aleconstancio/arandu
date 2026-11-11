package arandu

import (
	"context"
	"strings"
	"testing"

	"github.com/urupedev/arandu/v2/domain"
	"github.com/urupedev/arandu/v2/engine/core/prompt"
)

// stubMemoryProvider always recalls the same unit. It isolates the wiring
// test from the in-memory provider's substring matching.
type stubMemoryProvider struct{ unit domain.MemoryUnit }

func (s *stubMemoryProvider) Store(context.Context, domain.MemoryUnit) error { return nil }

func (s *stubMemoryProvider) Recall(context.Context, string, domain.RecallOptions) ([]domain.MemoryUnit, error) {
	return []domain.MemoryUnit{s.unit}, nil
}

func (s *stubMemoryProvider) GetByTier(context.Context, domain.MemoryTier, domain.RecallOptions) ([]domain.MemoryUnit, error) {
	return []domain.MemoryUnit{s.unit}, nil
}

func (s *stubMemoryProvider) DeleteByID(context.Context, string) error { return nil }

func (s *stubMemoryProvider) Forget(context.Context, float64) (int, error) { return 0, nil }

func (s *stubMemoryProvider) Count(context.Context) (int64, error) { return 1, nil }

// TestServerChat_WithMemoryStoreReachesPrompt proves that WithMemoryStore is
// wired, not merely accepted: the configured provider is reachable through
// MemoryProvider() and recalled units reach the generator through a
// prompt.MemoryRetriever attached to the assembler's blueprint.
//
// Both assembler paths are covered because both are reachable by a host: the
// default one and the one created by WithPromptEngine.
func TestServerChat_WithMemoryStoreReachesPrompt(t *testing.T) {
	const recalled = "O usuário prefere respostas em português europeu."

	cases := []struct {
		name string
		opts []Option
	}{
		{name: "default assembler"},
		{name: "host prompt engine", opts: []Option{WithPromptEngine(prompt.NewEngine())}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			store := &stubMemoryProvider{unit: domain.MemoryUnit{
				ID:        "mem-1",
				Tier:      domain.TierSemantic,
				Kind:      domain.KindTopicSummary,
				MainTopic: "idioma",
				Content:   recalled,
				Salience:  0.9,
			}}

			opts := append([]Option{
				WithOpenRouter("test-key"),
				WithMemoryStore(store),
			}, tc.opts...)
			s := NewServer(opts...)
			if err := s.wire(); err != nil {
				t.Fatalf("wire() error: %v", err)
			}
			if s.MemoryProvider() != store {
				t.Fatal("MemoryProvider() did not return the provider configured with WithMemoryStore")
			}

			llm := &captureLLM{reply: "ok"}
			installCaptureLLM(s, llm)

			if _, err := s.Chat(context.Background(), ChatRequest{
				Message: "Qual idioma devo usar?",
			}); err != nil {
				t.Fatalf("Chat() error: %v", err)
			}

			for _, msg := range llm.requests() {
				text, ok := msg.Content.(string)
				if ok && strings.Contains(text, "português europeu") {
					return
				}
			}
			t.Fatalf("recalled memory never reached the generator; requests: %v", llm.requests())
		})
	}
}

// TestServerChat_WithMemoryStoreAndComplianceRedacts guards the façade-owned
// engine path: wiring memory must not bypass the LGPD anonymizer.
func TestServerChat_WithMemoryStoreAndComplianceRedacts(t *testing.T) {
	const cpf = "123.456.789-09"

	store := &stubMemoryProvider{unit: domain.MemoryUnit{
		ID:      "mem-1",
		Tier:    domain.TierSemantic,
		Kind:    domain.KindTopicSummary,
		Content: "dados antigos",
	}}
	s := NewServer(
		WithOpenRouter("test-key"),
		WithMemoryStore(store),
		WithCompliance("lgpd"),
	)
	if err := s.wire(); err != nil {
		t.Fatalf("wire() error: %v", err)
	}

	llm := &captureLLM{reply: "ok"}
	installCaptureLLM(s, llm)

	if _, err := s.Chat(context.Background(), ChatRequest{
		Message: "meu CPF é " + cpf,
	}); err != nil {
		t.Fatalf("Chat() error: %v", err)
	}

	for _, msg := range llm.requests() {
		if text, ok := msg.Content.(string); ok && strings.Contains(text, cpf) {
			t.Fatalf("memory path bypassed the LGPD anonymizer: %q", text)
		}
	}
}
