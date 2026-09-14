package orchestrate

import (
	"context"
	"fmt"
	"testing"
	"time"
)

func TestSendReceive(t *testing.T) {
	mb := NewMailbox(10)
	mb.Register("alice")
	mb.Register("bob")

	msg := &Message{
		ID:        "1",
		From:      "alice",
		To:        "bob",
		Type:      MessageTask,
		Payload:   "do something",
		CreatedAt: time.Now(),
	}

	if err := mb.Send(msg); err != nil {
		t.Fatalf("Send: %v", err)
	}

	got, err := mb.Receive(context.Background(), "bob")
	if err != nil {
		t.Fatalf("Receive: %v", err)
	}
	if got.ID != "1" {
		t.Errorf("got ID %q, want %q", got.ID, "1")
	}
	if got.Payload != "do something" {
		t.Errorf("got Payload %q, want %q", got.Payload, "do something")
	}
}

func TestSendToUnregistered(t *testing.T) {
	mb := NewMailbox(10)
	msg := &Message{To: "nobody"}
	if err := mb.Send(msg); err == nil {
		t.Fatal("expected error sending to unregistered agent")
	}
}

func TestReceiveUnregistered(t *testing.T) {
	mb := NewMailbox(10)
	_, err := mb.Receive(context.Background(), "ghost")
	if err == nil {
		t.Fatal("expected error receiving from unregistered agent")
	}
}

func TestReceiveContextCancelled(t *testing.T) {
	mb := NewMailbox(10)
	mb.Register("idle")

	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()

	_, err := mb.Receive(ctx, "idle")
	if err != context.DeadlineExceeded {
		t.Fatalf("got err %v, want DeadlineExceeded", err)
	}
}

func TestBroadcast(t *testing.T) {
	mb := NewMailbox(10)
	mb.Register("a")
	mb.Register("b")
	mb.Register("c")

	msg := &Message{
		ID:        "bcast",
		From:      "a",
		Type:      MessageBroadcast,
		Payload:   "hello all",
		CreatedAt: time.Now(),
	}
	mb.Broadcast(msg)

	for _, name := range []string{"b", "c"} {
		got, err := mb.Receive(context.Background(), name)
		if err != nil {
			t.Fatalf("Receive(%s): %v", name, err)
		}
		if got.ID != "bcast" {
			t.Errorf("agent %s got ID %q, want %q", name, got.ID, "bcast")
		}
	}
}

func TestMailbox_BufferSize(t *testing.T) {
	mb := NewMailbox(10)
	mb.Register("test")

	sent := 0
	for i := 0; i < 15; i++ {
		err := mb.Send(&Message{ID: fmt.Sprintf("msg_%d", i), To: "test"})
		if err == nil {
			sent++
		}
	}

	if sent != 10 {
		t.Errorf("expected 10 messages sent, got: %d", sent)
	}

	extra := mb.Send(&Message{ID: "overflow", To: "test"})
	if extra == nil {
		t.Error("expected error sending to full mailbox")
	}
}

func TestBroadcastSkipsSender(t *testing.T) {
	mb := NewMailbox(10)
	mb.Register("a")
	mb.Register("b")

	msg := &Message{From: "a", Type: MessageBroadcast}
	mb.Broadcast(msg)

	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()
	_, err := mb.Receive(ctx, "a")
	if err == nil {
		t.Fatal("sender should not receive its own broadcast")
	}
}
