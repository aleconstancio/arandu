package permission

import (
	"testing"
)

func TestInMemoryService(t *testing.T) {
	t.Run("disabled mode approves all", func(t *testing.T) {
		svc := NewInMemoryService(ModeDisabled, nil)
		if !svc.Request(nil, Request{ToolName: "bash", Action: "execute"}) {
			t.Fatal("expected approval in disabled mode")
		}
	})

	t.Run("auto approve read only", func(t *testing.T) {
		svc := NewInMemoryService(ModeAutoApproveReadOnly, nil)
		if !svc.Request(nil, Request{ToolName: "view", ReadOnly: true}) {
			t.Fatal("expected approval for read-only tool")
		}
	})

	t.Run("deny non-read in auto approve read only", func(t *testing.T) {
		approver := func(req Request) bool { return false }
		svc := NewInMemoryService(ModeAutoApproveReadOnly, approver)
		if svc.Request(nil, Request{ToolName: "bash", ReadOnly: false}) {
			t.Fatal("expected denial for non-read tool")
		}
	})

	t.Run("auto approve session", func(t *testing.T) {
		svc := NewInMemoryService(ModeAutoApproveSession, nil)
		svc.GrantSession("sess-123")
		if !svc.IsSessionAutoApproved("sess-123") {
			t.Fatal("expected session to be auto-approved")
		}
		if svc.IsSessionAutoApproved("sess-other") {
			t.Fatal("expected other session to not be auto-approved")
		}
	})

	t.Run("custom approver", func(t *testing.T) {
		called := false
		approver := func(req Request) bool {
			called = true
			return true
		}
		svc := NewInMemoryService(ModeAlwaysAsk, approver)
		if !svc.Request(nil, Request{ToolName: "bash"}) {
			t.Fatal("expected approval from custom approver")
		}
		if !called {
			t.Fatal("expected approver to be called")
		}
	})
}
