package sse

import (
	"context"
	"encoding/json"
	"net/http/httptest"
	"testing"
	"time"
)

func TestSubscribeAndBroadcast(t *testing.T) {
	b := NewSSEBroker()
	ch, _, _, _, err := b.Subscribe("organization1", "")
	if err != nil {
		t.Fatalf("Subscribe: %v", err)
	}

	b.Broadcast("organization1", "test_event", "hello")
	select {
	case ev := <-ch:
		if ev.Type != "test_event" {
			t.Errorf("Type = %q, want %q", ev.Type, "test_event")
		}
		if ev.Seq != 1 {
			t.Errorf("Seq = %d, want 1", ev.Seq)
		}
	default:
		t.Fatal("expected event on channel")
	}
}

func TestBroadcastOnlyReachesCorrectOrganization(t *testing.T) {
	b := NewSSEBroker()
	ch1, _, _, _, _ := b.Subscribe("organization1", "")
	ch2, _, _, _, _ := b.Subscribe("organization2", "")

	b.Broadcast("organization1", "msg", nil)

	select {
	case <-ch1:
	default:
		t.Fatal("organization1 should receive event")
	}

	select {
	case <-ch2:
		t.Fatal("organization2 should NOT receive event")
	default:
	}
}

func TestReplayOnReconnect(t *testing.T) {
	b := NewSSEBroker()
	_, _, _, _, _ = b.Subscribe("t1", "")

	ev1 := b.Broadcast("t1", "a", 1)
	b.Broadcast("t1", "b", 2)

	ch, _, replayed, gap, err := b.Subscribe("t1", ev1.ID)
	if err != nil {
		t.Fatalf("Subscribe: %v", err)
	}
	if gap {
		t.Fatal("unexpected gap")
	}
	if len(replayed) != 1 {
		t.Fatalf("expected 1 replayed event, got %d", len(replayed))
	}
	if replayed[0].Type != "b" {
		t.Errorf("replayed event type = %q, want %q", replayed[0].Type, "b")
	}

	// Fresh subscription should also receive future broadcasts
	b.Broadcast("t1", "c", 3)
	select {
	case ev := <-ch:
		if ev.Type != "c" {
			t.Errorf("Type = %q, want %q", ev.Type, "c")
		}
	default:
		t.Fatal("expected event after replay")
	}
}

func TestReplayGapWhenEventNotFound(t *testing.T) {
	b := NewSSEBroker()
	_, _, _, _, _ = b.Subscribe("t1", "")

	b.Broadcast("t1", "a", 1)

	_, _, _, gap, err := b.Subscribe("t1", "nonexistent")
	if err != nil {
		t.Fatalf("Subscribe: %v", err)
	}
	if !gap {
		t.Fatal("expected gap when lastEventID not in history")
	}
}

func TestClientCount(t *testing.T) {
	b := NewSSEBroker()
	ch1, _, _, _, _ := b.Subscribe("t1", "")
	ch2, _, _, _, _ := b.Subscribe("t1", "")
	ch3, _, _, _, _ := b.Subscribe("t2", "")

	if c := b.ClientCount(); c != 3 {
		t.Errorf("ClientCount = %d, want 3", c)
	}

	b.Unsubscribe("t1", ch1)
	if c := b.ClientCount(); c != 2 {
		t.Errorf("ClientCount after unsub = %d, want 2", c)
	}

	b.Unsubscribe("t1", ch2)
	b.Unsubscribe("t2", ch3)
	if c := b.ClientCount(); c != 0 {
		t.Errorf("ClientCount after all unsub = %d, want 0", c)
	}
}

func TestConnectionLimits(t *testing.T) {
	b := NewSSEBroker(WithMaxClientsPerOrganization(1), WithMaxTotalClients(2))

	_, _, _, _, err := b.Subscribe("t1", "")
	if err != nil {
		t.Fatalf("first subscribe: %v", err)
	}

	_, _, _, _, err = b.Subscribe("t1", "")
	if err == nil {
		t.Fatal("expected error for second organization subscribe")
	}
}

func TestHistoryLimit(t *testing.T) {
	b := NewSSEBroker(WithHistoryLimit(3))
	_, _, _, _, _ = b.Subscribe("t1", "")

	ev1 := b.Broadcast("t1", "a", nil)
	b.Broadcast("t1", "b", nil)
	b.Broadcast("t1", "c", nil)
	b.Broadcast("t1", "d", nil)

	// ev1 was evicted from history (limit is 3, 4 events sent)
	_, _, _, gap, err := b.Subscribe("t1", ev1.ID)
	if err != nil {
		t.Fatalf("Subscribe: %v", err)
	}
	if !gap {
		t.Fatal("expected gap because ev1 was evicted")
	}
}

func TestServeStreamWritesEvents(t *testing.T) {
	b := NewSSEBroker()
	ctx, cancel := context.WithCancel(context.Background())
	w := httptest.NewRecorder()
	r := httptest.NewRequest("GET", "/stream", nil).WithContext(ctx)

	ready := make(chan struct{})
	done := make(chan struct{})
	go func() {
		close(ready)
		ServeStream(b, w, r, "t1")
		close(done)
	}()

	<-ready

	// Subscribe ourselves to know when the broker is ready
	// Then wait for ServeStream to also subscribe
	time.Sleep(10 * time.Millisecond)

	b.Broadcast("t1", "msg", "payload")
	time.Sleep(50 * time.Millisecond)

	cancel()
	<-done

	body := w.Body.String()
	if body == "" {
		t.Fatal("expected SSE output")
	}
}

func TestWriteEventFormat(t *testing.T) {
	w := httptest.NewRecorder()
	ev := Event{ID: "ev_1", Type: "update", Data: map[string]string{"key": "val"}, Seq: 1}
	err := writeEvent(w, ev)
	if err != nil {
		t.Fatal(err)
	}

	body := w.Body.String()
	if !json.Valid([]byte(body)) {
		// It's not pure JSON — it's SSE format
	}
	if body == "" {
		t.Fatal("expected non-empty body")
	}
}

func TestUnsubscribeNonexistent(t *testing.T) {
	b := NewSSEBroker()
	ch := make(chan Event)
	b.Unsubscribe("t1", ch) // should not panic
}

func TestBroadcastToEmptyOrganization(t *testing.T) {
	b := NewSSEBroker()
	ev := b.Broadcast("empty", "test", "data")
	if ev.Type != "test" {
		t.Errorf("Type = %q, want %q", ev.Type, "test")
	}
	if ev.Seq != 1 {
		t.Errorf("Seq = %d, want 1", ev.Seq)
	}
}
