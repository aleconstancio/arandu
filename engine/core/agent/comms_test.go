package agent

import (
	"context"
	"sync"
	"testing"
	"time"
)

func TestInMemoryComms_SendReceive(t *testing.T) {
	comms := NewInMemoryComms()
	ctx := context.Background()

	// Subscribe to channel
	ch, err := comms.Subscribe(ctx, "agent1")
	if err != nil {
		t.Fatalf("unexpected error subscribing: %v", err)
	}

	// Send message
	err = comms.Send(ctx, AgentMessage{
		From:    "agent2",
		To:      "agent1",
		Type:    "test",
		Payload: map[string]any{"content": "hello"},
	})
	if err != nil {
		t.Fatalf("unexpected error sending: %v", err)
	}

	// Receive message
	select {
	case msg := <-ch:
		if msg.Payload["content"] != "hello" {
			t.Errorf("expected 'hello', got: %v", msg.Payload["content"])
		}
	case <-time.After(time.Second):
		t.Error("timeout waiting for message")
	}
}

func TestInMemoryComms_Broadcast(t *testing.T) {
	comms := NewInMemoryComms()
	ctx := context.Background()

	// Subscribe multiple clients
	ch1, _ := comms.Subscribe(ctx, "agent1")
	ch2, _ := comms.Subscribe(ctx, "agent2")

	// Broadcast message from agent3 (not subscribed)
	err := comms.Broadcast(ctx, AgentMessage{
		From:    "agent3",
		To:      "*",
		Type:    "test",
		Payload: map[string]any{"content": "broadcast"},
	})
	if err != nil {
		t.Fatalf("unexpected error broadcasting: %v", err)
	}

	// Both should receive
	select {
	case <-ch1:
	case <-time.After(time.Second):
		t.Error("timeout waiting for ch1")
	}

	select {
	case <-ch2:
	case <-time.After(time.Second):
		t.Error("timeout waiting for ch2")
	}
}

func TestInMemoryComms_ConcurrentAccess(t *testing.T) {
	comms := NewInMemoryComms()
	ctx := context.Background()
	var wg sync.WaitGroup

	// Concurrent subscribes
	for i := 0; i < 100; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			_, err := comms.Subscribe(ctx, "agent1")
			if err != nil {
				t.Errorf("unexpected error subscribing: %v", err)
			}
		}(i)
	}

	wg.Wait()

	// Concurrent sends
	for i := 0; i < 100; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			err := comms.Send(ctx, AgentMessage{
				From:    "agent2",
				To:      "agent1",
				Type:    "test",
				Payload: map[string]any{"content": "msg"},
			})
			// No error expected - agent1 is subscribed
			if err != nil {
				t.Errorf("unexpected error sending: %v", err)
			}
		}(i)
	}

	wg.Wait()
}

func TestInMemoryComms_ChannelFull(t *testing.T) {
	comms := NewInMemoryComms()
	ctx := context.Background()

	// Subscribe
	ch, err := comms.Subscribe(ctx, "agent1")
	if err != nil {
		t.Fatalf("unexpected error subscribing: %v", err)
	}

	// Send many messages to fill buffer (buffer size is 64)
	for i := 0; i < 100; i++ {
		// Send should not block even if channel is full
		err := comms.Send(ctx, AgentMessage{
			From:    "agent2",
			To:      "agent1",
			Type:    "test",
			Payload: map[string]any{"content": "msg"},
		})
		if err != nil {
			t.Errorf("unexpected error sending: %v", err)
		}
	}

	// Should still receive at least one message
	select {
	case <-ch:
	case <-time.After(time.Second):
		t.Error("timeout waiting for message")
	}
}

func TestInMemoryComms_Unsubscribe(t *testing.T) {
	comms := NewInMemoryComms()
	ctx := context.Background()

	// Subscribe
	_, err := comms.Subscribe(ctx, "agent1")
	if err != nil {
		t.Fatalf("unexpected error subscribing: %v", err)
	}

	// Unsubscribe
	err = comms.Unsubscribe(ctx, "agent1")
	if err != nil {
		t.Fatalf("unexpected error unsubscribing: %v", err)
	}

	// Sending should fail since agent1 is no longer subscribed
	err = comms.Send(ctx, AgentMessage{
		From:    "agent2",
		To:      "agent1",
		Type:    "test",
		Payload: map[string]any{"content": "msg"},
	})
	if err == nil {
		t.Error("expected error sending to unsubscribed agent")
	}
}

func TestInMemoryComms_BroadcastSkipsSender(t *testing.T) {
	comms := NewInMemoryComms()
	ctx := context.Background()

	// Subscribe same agent to both channels
	ch1, _ := comms.Subscribe(ctx, "agent1")
	_, _ = comms.Subscribe(ctx, "agent1")

	// Broadcast from agent1 - should skip itself
	err := comms.Broadcast(ctx, AgentMessage{
		From:    "agent1",
		To:      "*",
		Type:    "test",
		Payload: map[string]any{"content": "self"},
	})
	if err != nil {
		t.Fatalf("unexpected error broadcasting: %v", err)
	}

	// Should not receive since it's the sender
	select {
	case <-ch1:
		t.Error("expected no message since sender is skipped")
	case <-time.After(50 * time.Millisecond):
		// Expected - no message received
	}
}

func TestInMemoryComms_SendToUnsubscribedAgent(t *testing.T) {
	comms := NewInMemoryComms()
	ctx := context.Background()

	// Send to agent that doesn't exist
	err := comms.Send(ctx, AgentMessage{
		From:    "agent1",
		To:      "nonexistent",
		Type:    "test",
		Payload: map[string]any{"content": "msg"},
	})
	if err == nil {
		t.Error("expected error sending to nonexistent agent")
	}
}

func TestInMemoryComms_UnsubscribeNonexistent(t *testing.T) {
	comms := NewInMemoryComms()
	ctx := context.Background()

	// Unsubscribe agent that was never subscribed - should not error
	err := comms.Unsubscribe(ctx, "nonexistent")
	if err != nil {
		t.Errorf("unexpected error unsubscribing nonexistent agent: %v", err)
	}
}

func TestInMemoryComms_MultipleSubscribersSameAgent(t *testing.T) {
	comms := NewInMemoryComms()
	ctx := context.Background()

	// Subscribe same agent multiple times
	ch1, _ := comms.Subscribe(ctx, "agent1")
	ch2, _ := comms.Subscribe(ctx, "agent1")

	// Send message - both channels should receive
	err := comms.Send(ctx, AgentMessage{
		From:    "agent2",
		To:      "agent1",
		Type:    "test",
		Payload: map[string]any{"content": "msg"},
	})
	if err != nil {
		t.Fatalf("unexpected error sending: %v", err)
	}

	// Both should receive
	select {
	case <-ch1:
	case <-time.After(time.Second):
		t.Error("timeout waiting for ch1")
	}

	select {
	case <-ch2:
	case <-time.After(time.Second):
		t.Error("timeout waiting for ch2")
	}
}