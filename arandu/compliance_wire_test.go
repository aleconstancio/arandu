package arandu

import (
	"context"
	"strings"
	"testing"

	"github.com/urupedev/arandu/v2/engine/core/agent"
	"github.com/urupedev/arandu/v2/engine/core/prompt"
	extcompliance "github.com/urupedev/arandu/v2/extensions/compliance"
)

// TestServerWireCompliance_RedactsAssembledPrompt proves that WithCompliance
// actually redacts the prompt assembled by the context assembler the agent
// pipeline uses. Before the fix, wire() built the anonymizer and logged
// "compliance enabled" without installing it anywhere.
func TestServerWireCompliance_RedactsAssembledPrompt(t *testing.T) {
	const email = "joao.silva@example.com"

	s := NewServer(
		WithOpenRouter("test-key"),
		WithCompliance("lgpd"),
	)
	if err := s.wire(); err != nil {
		t.Fatalf("wire() error: %v", err)
	}

	assembled, err := s.agent.ContextAssembler.Assemble(context.Background(), &agent.PipelineInput{
		Content: "Meu email de contato e " + email,
	})
	if err != nil {
		t.Fatalf("Assemble() error: %v", err)
	}

	for _, text := range []string{assembled.Preamble, assembled.Prompt} {
		if strings.Contains(text, email) {
			t.Fatalf("compliance was accepted but PII leaked into assembled context: %q", text)
		}
	}
	if !strings.Contains(assembled.Prompt, "{{PII_EMAIL_") {
		t.Errorf("expected email token in assembled prompt, got: %q", assembled.Prompt)
	}
}

// TestServerWireCompliance_RejectsUnguardedPromptEngine proves that a
// host-supplied prompt engine without an anonymizer is a loud wire-time error,
// not a silent no-op.
func TestServerWireCompliance_RejectsUnguardedPromptEngine(t *testing.T) {
	s := NewServer(
		WithOpenRouter("test-key"),
		WithPromptEngine(prompt.NewEngine()),
		WithCompliance("lgpd"),
	)

	err := s.wire()
	if err == nil {
		t.Fatal("wire() accepted WithCompliance with an unguarded WithPromptEngine; compliance silently no-ops")
	}
	if !strings.Contains(err.Error(), "anonymizer") {
		t.Errorf("expected error to mention the missing anonymizer, got: %v", err)
	}
}

// TestServerWireCompliance_AcceptsGuardedPromptEngine proves that a
// host-supplied engine that already carries an anonymizer is accepted and
// remains the pipeline's engine.
func TestServerWireCompliance_AcceptsGuardedPromptEngine(t *testing.T) {
	engine := prompt.NewEngine(
		prompt.WithAnonymizer(extcompliance.NewAnonymizer(extcompliance.LGPDProfile())),
	)

	s := NewServer(
		WithOpenRouter("test-key"),
		WithPromptEngine(engine),
		WithCompliance("lgpd"),
	)
	if err := s.wire(); err != nil {
		t.Fatalf("wire() rejected a guarded prompt engine: %v", err)
	}
	if s.PromptEngine() != engine {
		t.Error("expected the host-supplied engine to remain the pipeline engine")
	}
	if engine.Anonymizer() == nil {
		t.Error("expected the engine to carry an anonymizer")
	}
}
