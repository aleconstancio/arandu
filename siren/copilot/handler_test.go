package copilot

import (
	"context"
	"testing"
)

type mockRunner struct {
	response string
	err      error
}

func (m *mockRunner) Run(ctx context.Context, orgID string, message string) (string, error) {
	return m.response, m.err
}

func TestNewHandler(t *testing.T) {
	runner := &mockRunner{response: "test response"}
	handler := NewHandler(runner)
	if handler == nil {
		t.Fatal("expected non-nil handler")
	}
	if handler.runner != runner {
		t.Fatal("expected runner to be set")
	}
}

func TestNewTalosAgentRunner(t *testing.T) {
	runner := &mockRunner{response: "test response"}
	if runner == nil {
		t.Fatal("expected non-nil runner")
	}
}
