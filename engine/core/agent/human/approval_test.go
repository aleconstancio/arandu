package human

import (
	"context"
	"testing"
	"time"
)

func TestApprovalGate_MemoryLeak(t *testing.T) {
	gate := NewApprovalGate(50 * time.Millisecond)

	for i := 0; i < 100; i++ {
		go func() {
			ctx, cancel := context.WithTimeout(context.Background(), 10*time.Millisecond)
			defer cancel()
			req := &ApprovalRequest{
				ID:        "req-leak",
				AgentName: "test",
				Prompt:    "request",
			}
			gate.RequestApproval(ctx, req)
		}()
	}

	// Poll until all requests expire and get cleaned up
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		pending := gate.GetPending()
		if len(pending) == 0 {
			return
		}
		time.Sleep(20 * time.Millisecond)
	}
	t.Errorf("expected 0 pending requests, got: %d", len(gate.GetPending()))
}
