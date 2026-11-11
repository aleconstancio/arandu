package prompt

import (
	"context"
	"strings"
	"testing"

	extcompliance "github.com/urupedev/arandu/v2/extensions/compliance"
)

// TestEngineAssembleRedactsPII proves that an engine built with WithAnonymizer
// redacts PII from retrieved context before it reaches the rendered prompt.
func TestEngineAssembleRedactsPII(t *testing.T) {
	const (
		email = "joao.silva@example.com"
		cpf   = "123.456.789-01"
	)

	engine := NewEngine(
		WithTokenizer(&mockTokenCounter{count: 50}),
		WithAnonymizer(extcompliance.NewAnonymizer(extcompliance.VicoProfile())),
	)

	bp := Blueprint{
		Name:     "pii-redaction",
		Preamble: Preamble{Role: "Assistant"},
		Layers: []Layer{{
			Name:      "documents",
			Priority:  100,
			MaxTokens: 5000,
			Retriever: &mockRetriever{items: []ContextItem{
				{ID: "doc-1", Content: "Contato: " + email + " CPF " + cpf, Relevance: 1.0},
			}},
		}},
	}

	assembled, err := engine.Assemble(context.Background(), bp, nil, AssembleOptions{
		ModelContextWindow: 10000,
		ResponseReserve:    2000,
	})
	if err != nil {
		t.Fatalf("Assemble() error: %v", err)
	}

	for _, pii := range []string{email, cpf} {
		if strings.Contains(assembled.Prompt, pii) {
			t.Errorf("prompt leaked %q: %s", pii, assembled.Prompt)
		}
	}
	if !strings.Contains(assembled.Prompt, "{{PII_EMAIL_") {
		t.Errorf("expected email token in prompt, got: %s", assembled.Prompt)
	}
	if !strings.Contains(assembled.Prompt, "{{PII_CPF_") {
		t.Errorf("expected CPF token in prompt, got: %s", assembled.Prompt)
	}
}
