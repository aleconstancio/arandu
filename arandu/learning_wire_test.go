package arandu

import (
	"context"
	"strings"
	"testing"
)

// TestServerWire_WithLearningRefusesLoudly proves that WithLearning fails at
// wire time instead of logging "learning system enabled" while storing nothing.
//
// The pipeline has no stage that populates LearningResult.StanceUpdates,
// PersonaAdjust or LearningSummary, so DefaultLearningExecutor.Execute receives
// zero observations on every turn. If this test starts failing because wire()
// succeeds, the generator has learned to emit learnable output: replace the
// refusal with real dispatch and add the behavioural test that waits for a
// store signal after a Chat turn.
func TestServerWire_WithLearningRefusesLoudly(t *testing.T) {
	s := NewServer(
		WithOpenRouter("test-key"),
		WithLearning(),
	)

	err := s.wire()
	if err == nil {
		t.Fatal("wire() accepted WithLearning, but the pipeline produces zero observations per turn; " +
			"either emit learnable output and dispatch it, or keep the refusal")
	}

	for _, want := range []string{"WithLearning", "zero observations", "StanceUpdates"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("wire() error does not name the limitation (%q missing): %v", want, err)
		}
	}
}

// TestServerChat_WithLearningSurfacesRefusal proves the failure reaches a host
// that uses Chat as a library, not only one that calls wire() directly.
func TestServerChat_WithLearningSurfacesRefusal(t *testing.T) {
	s := NewServer(
		WithOpenRouter("test-key"),
		WithLearning(),
	)

	if _, err := s.Chat(context.Background(), ChatRequest{Message: "olá"}); err == nil {
		t.Fatal("Chat() accepted WithLearning; the option must fail loudly rather than run nothing")
	} else if !strings.Contains(err.Error(), "zero observations") {
		t.Errorf("Chat() error does not explain the limitation: %v", err)
	}
}
