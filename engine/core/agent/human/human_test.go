package human

import (
	"context"
	"testing"
	"time"
)

func TestApprovalGateApprove(t *testing.T) {
	gate := NewApprovalGate(5 * time.Second)
	req := &ApprovalRequest{ID: "req-1", AgentName: "test", Prompt: "approve?"}

	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()

	go func() {
		time.Sleep(50 * time.Millisecond)
		gate.Approve("req-1", ApprovalResponse{Status: HITLApproved, Reviewer: "admin"})
	}()

	resp, err := gate.RequestApproval(ctx, req)
	if err != nil {
		t.Fatal(err)
	}
	if resp.Status != HITLApproved {
		t.Errorf("expected approved, got %s", resp.Status)
	}
}

func TestApprovalGateTimeout(t *testing.T) {
	gate := NewApprovalGate(50 * time.Millisecond)
	req := &ApprovalRequest{ID: "req-2", AgentName: "test", Prompt: "approve?"}
	_, err := gate.RequestApproval(context.Background(), req)
	if err == nil {
		t.Error("expected timeout error")
	}
}
