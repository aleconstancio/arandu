package comms

import (
	"context"
	"fmt"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewInMemoryComms(t *testing.T) {
	c := NewInMemoryComms()
	require.NotNil(t, c)
	assert.NotNil(t, c.subscribers)
	assert.Empty(t, c.subscribers)
}

func TestSubscribeUnsubscribe(t *testing.T) {
	c := NewInMemoryComms()
	ctx := context.Background()

	t.Run("subscribe creates channel", func(t *testing.T) {
		ch, err := c.Subscribe(ctx, "agent-1")
		require.NoError(t, err)
		require.NotNil(t, ch)
		assert.Len(t, c.subscribers, 1)
	})

	t.Run("duplicate subscribe fails", func(t *testing.T) {
		_, err := c.Subscribe(ctx, "agent-1")
		require.Error(t, err)
		assert.Contains(t, err.Error(), "already subscribed")
	})

	t.Run("unsubscribe removes channel", func(t *testing.T) {
		err := c.Unsubscribe(ctx, "agent-1")
		require.NoError(t, err)
		assert.Empty(t, c.subscribers)
	})

	t.Run("unsubscribe non-existent agent fails", func(t *testing.T) {
		err := c.Unsubscribe(ctx, "agent-nonexistent")
		require.Error(t, err)
		assert.Contains(t, err.Error(), "not subscribed")
	})
}

func TestSendReceive(t *testing.T) {
	c := NewInMemoryComms()
	ctx := context.Background()

	ch, err := c.Subscribe(ctx, "receiver")
	require.NoError(t, err)

	msg := AgentMessage{
		From:      "sender",
		To:        "receiver",
		Type:      "ping",
		Payload:   map[string]any{"key": "value"},
		Timestamp: time.Now(),
		ID:        "msg-1",
	}

	err = c.Send(ctx, msg)
	require.NoError(t, err)

	received := <-ch
	assert.Equal(t, msg.From, received.From)
	assert.Equal(t, msg.To, received.To)
	assert.Equal(t, msg.Type, received.Type)
	assert.Equal(t, msg.Payload, received.Payload)
	assert.Equal(t, msg.ID, received.ID)
}

func TestSendToUnsubscribedAgent(t *testing.T) {
	c := NewInMemoryComms()
	ctx := context.Background()

	msg := AgentMessage{
		From: "sender",
		To:   "nonexistent",
		Type: "ping",
	}

	err := c.Send(ctx, msg)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "not subscribed")
}

func TestBroadcast(t *testing.T) {
	c := NewInMemoryComms()
	ctx := context.Background()

	ch1, err := c.Subscribe(ctx, "agent-1")
	require.NoError(t, err)

	ch2, err := c.Subscribe(ctx, "agent-2")
	require.NoError(t, err)

	msg := AgentMessage{
		From:    "agent-1",
		Type:    "broadcast",
		Payload: map[string]any{"data": 42},
	}

	err = c.Broadcast(ctx, msg)
	require.NoError(t, err)

	// agent-2 should receive the message
	received := <-ch2
	assert.Equal(t, "broadcast", received.Type)
	assert.Equal(t, 42, received.Payload["data"])

	// agent-1 (sender) should NOT receive its own broadcast
	select {
	case <-ch1:
		t.Fatal("sender should not receive own broadcast")
	case <-time.After(50 * time.Millisecond):
		// expected
	}
}

func TestBroadcastToMultipleSubscribers(t *testing.T) {
	c := NewInMemoryComms()
	ctx := context.Background()

	const numSubscribers = 5
	channels := make([]<-chan AgentMessage, numSubscribers)

	for i := 0; i < numSubscribers; i++ {
		ch, err := c.Subscribe(ctx, "agent-"+string(rune('A'+i)))
		require.NoError(t, err)
		channels[i] = ch
	}

	msg := AgentMessage{
		From:    "broadcaster",
		Type:    "alert",
		Payload: map[string]any{"level": "high"},
	}

	err := c.Broadcast(ctx, msg)
	require.NoError(t, err)

	for i, ch := range channels {
		received := <-ch
		assert.Equal(t, "alert", received.Type, "subscriber %d should receive", i)
	}
}

func TestSendToFullInbox(t *testing.T) {
	c := NewInMemoryComms()
	ctx := context.Background()

	_, err := c.Subscribe(ctx, "bottleneck")
	require.NoError(t, err)

	// Fill the channel (capacity 100)
	for i := 0; i < 100; i++ {
		msg := AgentMessage{
			From: "sender",
			To:   "bottleneck",
			Type: "flood",
			ID:   string(rune(i)),
		}
		err := c.Send(ctx, msg)
		require.NoError(t, err)
	}

	// Next send should fail with inbox full
	msg := AgentMessage{
		From: "sender",
		To:   "bottleneck",
		Type: "overflow",
	}
	err = c.Send(ctx, msg)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "inbox full")
}

func TestSendContextCancelled(t *testing.T) {
	c := NewInMemoryComms()
	ctx := context.Background()

	_, err := c.Subscribe(ctx, "target")
	require.NoError(t, err)

	// Fill the channel
	for i := 0; i < 100; i++ {
		_ = c.Send(ctx, AgentMessage{From: "s", To: "target", Type: "fill"})
	}

	// Cancelled context should return context error
	cancelCtx, cancel := context.WithCancel(context.Background())
	cancel()

	err = c.Send(cancelCtx, AgentMessage{From: "s", To: "target", Type: "late"})
	require.Error(t, err)
	assert.ErrorIs(t, err, context.Canceled)
}

func TestConcurrentSubscribeUnsubscribe(t *testing.T) {
	c := NewInMemoryComms()
	ctx := context.Background()

	var wg sync.WaitGroup
	const numGoroutines = 20

	for i := 0; i < numGoroutines; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			agentID := "concurrent-" + string(rune('A'+id%26))
			_, _ = c.Subscribe(ctx, agentID)
		}(i)
	}
	wg.Wait()

	// Concurrent unsubscribe
	for i := 0; i < numGoroutines; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			agentID := "concurrent-" + string(rune('A'+id%26))
			_ = c.Unsubscribe(ctx, agentID)
		}(i)
	}
	wg.Wait()
}

func TestConcurrentSendBroadcast(t *testing.T) {
	c := NewInMemoryComms()
	ctx := context.Background()

	ch1, err := c.Subscribe(ctx, "receiver-1")
	require.NoError(t, err)
	ch2, err := c.Subscribe(ctx, "receiver-2")
	require.NoError(t, err)

	var wg sync.WaitGroup

	// Concurrent sends
	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func(n int) {
			defer wg.Done()
			msg := AgentMessage{
				From: "sender",
				To:   "receiver-1",
				Type: "concurrent",
				ID:   string(rune(n)),
			}
			_ = c.Send(ctx, msg)
		}(i)
	}

	// Concurrent broadcasts
	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func(n int) {
			defer wg.Done()
			msg := AgentMessage{
				From: "sender",
				Type: "broadcast",
				ID:   string(rune(n)),
			}
			_ = c.Broadcast(ctx, msg)
		}(i)
	}
	wg.Wait()

	// Drain channels to avoid goroutine leaks
	drain := func(ch <-chan AgentMessage) int {
		count := 0
		for {
			select {
			case <-ch:
				count++
			default:
				return count
			}
		}
	}

	c1 := drain(ch1)
	c2 := drain(ch2)

	// receiver-1 gets sends + broadcasts (from sender, but sender skips self)
	// receiver-2 gets broadcasts only
	assert.Greater(t, c1, 0)
	assert.Greater(t, c2, 0)
}

func TestAgentWithComms(t *testing.T) {
	c := NewInMemoryComms()
	ctx := context.Background()

	agent1 := NewAgentWithComms("agent-1", c)
	agent2 := NewAgentWithComms("agent-2", c)

	require.NotNil(t, agent1)
	require.NotNil(t, agent2)

	ch, err := c.Subscribe(ctx, "agent-2")
	require.NoError(t, err)

	err = agent1.Send(ctx, "agent-2", "greeting", map[string]any{"hello": "world"})
	require.NoError(t, err)

	msg := <-ch
	assert.Equal(t, "agent-1", msg.From)
	assert.Equal(t, "agent-2", msg.To)
	assert.Equal(t, "greeting", msg.Type)
	assert.Equal(t, "world", msg.Payload["hello"])
}

func TestAgentWithCommsBroadcast(t *testing.T) {
	c := NewInMemoryComms()
	ctx := context.Background()

	sender := NewAgentWithComms("sender", c)

	ch1, err := c.Subscribe(ctx, "listener-1")
	require.NoError(t, err)
	ch2, err := c.Subscribe(ctx, "listener-2")
	require.NoError(t, err)

	err = sender.Broadcast(ctx, "announcement", map[string]any{"msg": "hello"})
	require.NoError(t, err)

	msg1 := <-ch1
	msg2 := <-ch2

	assert.Equal(t, "sender", msg1.From)
	assert.Equal(t, "announcement", msg1.Type)
	assert.Equal(t, "sender", msg2.From)
	assert.Equal(t, "announcement", msg2.Type)
}

func TestListenReceivesMessages(t *testing.T) {
	c := NewInMemoryComms()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	sender := NewAgentWithComms("sender", c)
	listener := NewAgentWithComms("listener", c)

	var received []AgentMessage
	var listenErr error
	var wg sync.WaitGroup

	wg.Add(1)
	go func() {
		defer wg.Done()
		listenErr = listener.Listen(ctx, func(msg AgentMessage) error {
			received = append(received, msg)
			if len(received) >= 3 {
				cancel()
			}
			return nil
		})
	}()

	// Small delay to ensure Listen goroutine subscribes first
	time.Sleep(20 * time.Millisecond)

	// Send 3 messages from sender to listener
	for i := 0; i < 3; i++ {
		_ = sender.Send(ctx, "listener", "data", map[string]any{"i": i})
		time.Sleep(10 * time.Millisecond)
	}

	wg.Wait()

	// Listen returns ctx.Err() after cancel()
	assert.ErrorIs(t, listenErr, context.Canceled)
	// At least 1 message should be received
	assert.GreaterOrEqual(t, len(received), 1)
}

func TestListenHandlerError(t *testing.T) {
	c := NewInMemoryComms()
	ctx := context.Background()

	sender := NewAgentWithComms("sender", c)
	listener := NewAgentWithComms("listener", c)

	var wg sync.WaitGroup
	wg.Add(1)

	var listenErr error
	go func() {
		defer wg.Done()
		listenErr = listener.Listen(ctx, func(msg AgentMessage) error {
			return fmt.Errorf("handler error")
		})
	}()

	time.Sleep(20 * time.Millisecond)

	_ = sender.Send(ctx, "listener", "trigger", map[string]any{})

	wg.Wait()

	// Listen returns the handler error
	require.Error(t, listenErr)
	assert.Contains(t, listenErr.Error(), "handler error")
}

func TestMessageOrdering(t *testing.T) {
	c := NewInMemoryComms()
	ctx := context.Background()

	ch, err := c.Subscribe(ctx, "ordered")
	require.NoError(t, err)

	const numMessages = 50
	for i := 0; i < numMessages; i++ {
		msg := AgentMessage{
			From: "sender",
			To:   "ordered",
			Type: "seq",
			ID:   string(rune(i)),
		}
		require.NoError(t, c.Send(ctx, msg))
	}

	for i := 0; i < numMessages; i++ {
		msg := <-ch
		assert.Equal(t, string(rune(i)), msg.ID)
	}
}
