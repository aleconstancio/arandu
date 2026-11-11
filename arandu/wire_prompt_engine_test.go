package arandu

import (
	"context"
	"strings"
	"testing"

	"github.com/urupedev/arandu/v2/engine/core/prompt"
)

// TestServerChat_WithPromptEngineCompletesTurn proves that a host-supplied
// prompt engine reaches a working turn. Before the fix, wire() built a
// PromptAssembler with a zero-value Blueprint, so every Chat failed at runtime
// with "prompt: blueprint name must not be empty".
func TestServerChat_WithPromptEngineCompletesTurn(t *testing.T) {
	s := NewServer(
		WithOpenRouter("test-key"),
		WithPromptEngine(prompt.NewEngine()),
	)
	if err := s.wire(); err != nil {
		t.Fatalf("wire() error: %v", err)
	}

	llm := &captureLLM{reply: "ok"}
	installCaptureLLM(s, llm)

	resp, err := s.Chat(context.Background(), ChatRequest{
		Message: "Qual é a capital do Brasil?",
	})
	if err != nil {
		t.Fatalf("Chat() with a host-supplied prompt engine failed: %v", err)
	}
	if resp.Reply != "ok" {
		t.Errorf("Chat() reply = %q, want %q", resp.Reply, "ok")
	}

	var userPrompt string
	for _, msg := range llm.requests() {
		if msg.Role != "user" {
			continue
		}
		if text, ok := msg.Content.(string); ok {
			userPrompt = text
		}
	}
	if !strings.Contains(userPrompt, "capital do Brasil") {
		t.Errorf("prompt engine dropped the user message; got %q", userPrompt)
	}
}
