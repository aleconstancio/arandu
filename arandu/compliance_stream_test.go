package arandu

import (
	"context"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/urupedev/arandu/v2/behavior/session"
	"github.com/urupedev/arandu/v2/domain"
	"github.com/urupedev/arandu/v2/engine/core/gateway"
)

// recordingLLM captures the messages the gateway sends to the provider.
type recordingLLM struct {
	mu       sync.Mutex
	requests [][]domain.Message
}

func (r *recordingLLM) Complete(_ context.Context, _ []domain.Message, _ []string, _ domain.RequestOptions) (domain.Completion, error) {
	return domain.Completion{}, nil
}

func (r *recordingLLM) CompleteStream(_ context.Context, messages []domain.Message, _ []string, _ domain.RequestOptions) (<-chan domain.StreamChunk, error) {
	r.mu.Lock()
	r.requests = append(r.requests, append([]domain.Message(nil), messages...))
	r.mu.Unlock()

	ch := make(chan domain.StreamChunk, 1)
	ch <- domain.StreamChunk{Delta: "ok", FinishReason: "stop"}
	close(ch)
	return ch, nil
}

func (r *recordingLLM) firstRequest() []domain.Message {
	r.mu.Lock()
	defer r.mu.Unlock()
	if len(r.requests) == 0 {
		return nil
	}
	return r.requests[0]
}

// TestStreamAgentResponseRedactsPII proves that the streaming path, which
// bypasses the agent pipeline, also redacts the outbound prompt and history.
func TestStreamAgentResponseRedactsPII(t *testing.T) {
	const email = "joao.silva@example.com"

	llm := &recordingLLM{}
	s := NewServer(
		WithOpenRouter("test-key"),
		WithCompliance("lgpd"),
	)
	if err := s.wire(); err != nil {
		t.Fatalf("wire() error: %v", err)
	}
	s.gw = gateway.NewGateway(llm)

	ctx := context.Background()
	sesh, err := s.SessionStore().Create(ctx, DefaultOrganizationID)
	if err != nil {
		t.Fatalf("create session: %v", err)
	}
	sesh.Turns = []session.Turn{
		{Role: "user", Content: "email anterior: " + email},
		{Role: "assistant", Content: "anotado"},
	}

	rec := httptest.NewRecorder()
	s.streamAgentResponse(ctx, rec, rec, sesh.ID, DefaultOrganizationID, "novo email: "+email, sesh)

	messages := llm.firstRequest()
	if len(messages) == 0 {
		t.Fatal("expected the gateway to call the LLM")
	}

	foundToken := false
	for _, msg := range messages {
		text, ok := msg.Content.(string)
		if !ok {
			continue
		}
		if strings.Contains(text, email) {
			t.Fatalf("streaming request leaked PII: %q", text)
		}
		if strings.Contains(text, "{{PII_EMAIL_") {
			foundToken = true
		}
	}
	if !foundToken {
		t.Error("expected redaction tokens in the LLM request")
	}
}
