package acp

import (
	"context"
	"testing"
	"time"
)

func TestACPService(t *testing.T) {
	handler := func(ctx context.Context, msg *Message) *Message {
		// Simulate slow work
		select {
		case <-time.After(200 * time.Millisecond):
		case <-ctx.Done():
			return nil
		}
		return &Message{
			JSONRPC: "2.0",
			ID:      msg.ID,
			Result:  "ok",
		}
	}

	svc := NewService(handler)
	ctx := context.Background()

	t.Run("create session", func(t *testing.T) {
		sess, err := svc.NewSession(ctx, "/tmp/project")
		if err != nil {
			t.Fatal(err)
		}
		if sess.CWD != "/tmp/project" {
			t.Fatalf("expected /tmp/project, got %s", sess.CWD)
		}
	})

	t.Run("list sessions", func(t *testing.T) {
		sessions, err := svc.ListSessions(ctx)
		if err != nil {
			t.Fatal(err)
		}
		if len(sessions) == 0 {
			t.Fatal("expected at least 1 session")
		}
	})

	t.Run("prompt", func(t *testing.T) {
		sess, _ := svc.NewSession(ctx, "/tmp")
		ch, err := svc.Prompt(ctx, sess.ID, "hello")
		if err != nil {
			t.Fatal(err)
		}
		event := <-ch
		if event.Type != "response" {
			t.Fatalf("expected response, got %s", event.Type)
		}
	})

	t.Run("cancel", func(t *testing.T) {
		sess, _ := svc.NewSession(ctx, "/tmp")
		// Start a slow prompt in background
		go svc.Prompt(ctx, sess.ID, "slow")
		// Wait briefly for the goroutine to register the cancel function
		time.Sleep(50 * time.Millisecond)
		err := svc.Cancel(ctx, sess.ID)
		if err != nil {
			t.Fatal(err)
		}
	})

	t.Run("close session", func(t *testing.T) {
		sess, _ := svc.NewSession(ctx, "/tmp")
		err := svc.CloseSession(ctx, sess.ID)
		if err != nil {
			t.Fatal(err)
		}
		sessions, _ := svc.ListSessions(ctx)
		for _, s := range sessions {
			if s.ID == sess.ID {
				t.Fatal("session should be closed")
			}
		}
	})

	t.Run("handle message", func(t *testing.T) {
		data := []byte(`{"jsonrpc":"2.0","id":1,"method":"prompt","params":{"message":"hi"}}`)
		resp := svc.HandleMessage(ctx, data)
		if resp == nil {
			t.Fatal("expected response")
		}
	})
}
