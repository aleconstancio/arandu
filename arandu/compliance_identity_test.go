package arandu

import (
	"context"
	"strings"
	"testing"
)

// TestServerWireCompliance_RedactsIdentityDocuments proves that the supported
// "lgpd" profile redacts CPF and CNPJ, not only email. Before the fix, CPF
// existed only in the product profile the engine no longer accepts, so a host
// using WithCompliance("lgpd") had no CPF redaction path at all.
func TestServerWireCompliance_RedactsIdentityDocuments(t *testing.T) {
	const (
		cpf   = "123.456.789-09"
		cnpj  = "12.345.678/0001-90"
		email = "joao.silva@example.com"
	)

	s := NewServer(
		WithOpenRouter("test-key"),
		WithCompliance("lgpd"),
	)
	if err := s.wire(); err != nil {
		t.Fatalf("wire() error: %v", err)
	}

	llm := &captureLLM{reply: "ok"}
	installCaptureLLM(s, llm)

	if _, err := s.Chat(context.Background(), ChatRequest{
		Message: "Meus dados: CPF " + cpf + ", CNPJ " + cnpj + ", email " + email,
	}); err != nil {
		t.Fatalf("Chat() error: %v", err)
	}

	messages := llm.requests()
	if len(messages) == 0 {
		t.Fatal("expected the pipeline to call the LLM")
	}

	var joined strings.Builder
	for _, msg := range messages {
		text, ok := msg.Content.(string)
		if !ok {
			continue
		}
		joined.WriteString(text)
		joined.WriteString("\n")
		for _, pii := range []string{cpf, cnpj, email} {
			if strings.Contains(text, pii) {
				t.Fatalf("LGPD profile leaked %q into the generator context: %q", pii, text)
			}
		}
	}

	for _, token := range []string{"{{PII_CPF_", "{{PII_CNPJ_", "{{PII_EMAIL_"} {
		if !strings.Contains(joined.String(), token) {
			t.Errorf("expected %s token in the generator context, got: %q", token, joined.String())
		}
	}
}
