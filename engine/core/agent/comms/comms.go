// Package comms implements inter-agent communication.
// This package provides a message-passing system for agents to communicate
// with each other through a pub/sub pattern.
package comms

import (
	"context"
	"fmt"
	"sync"
	"time"
)

// AgentMessage represents a message between agents.
type AgentMessage struct {
	From      string         `json:"from"`
	To        string         `json:"to"`
	Type      string         `json:"type"`
	Payload   map[string]any `json:"payload"`
	Timestamp time.Time      `json:"timestamp"`
	ID        string         `json:"id"`
}

// AgentComms defines the interface for inter-agent communication.
type AgentComms interface {
	Send(ctx context.Context, msg AgentMessage) error
	Broadcast(ctx context.Context, msg AgentMessage) error
	Subscribe(ctx context.Context, agentID string) (<-chan AgentMessage, error)
	Unsubscribe(ctx context.Context, agentID string) error
}

// InMemoryComms implements AgentComms with in-memory channels.
type InMemoryComms struct {
	mu          sync.RWMutex
	subscribers map[string]chan AgentMessage
}

// NewInMemoryComms creates a new InMemoryComms instance.
func NewInMemoryComms() *InMemoryComms {
	return &InMemoryComms{
		subscribers: make(map[string]chan AgentMessage),
	}
}

// Send sends a message to a specific agent.
func (c *InMemoryComms) Send(ctx context.Context, msg AgentMessage) error {
	c.mu.RLock()
	ch, ok := c.subscribers[msg.To]
	c.mu.RUnlock()

	if !ok {
		return fmt.Errorf("agent %s not subscribed", msg.To)
	}

	select {
	case ch <- msg:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	default:
		return fmt.Errorf("inbox full for agent %s", msg.To)
	}
}

// Broadcast sends a message to all subscribed agents.
func (c *InMemoryComms) Broadcast(ctx context.Context, msg AgentMessage) error {
	c.mu.RLock()
	defer c.mu.RUnlock()

	for agentID, ch := range c.subscribers {
		if agentID == msg.From {
			continue // Don't send to self
		}
		select {
		case ch <- msg:
		case <-ctx.Done():
			return ctx.Err()
		default:
			// Skip agents with full inboxes
		}
	}
	return nil
}

// Subscribe creates a channel for an agent to receive messages.
func (c *InMemoryComms) Subscribe(ctx context.Context, agentID string) (<-chan AgentMessage, error) {
	c.mu.Lock()
	defer c.mu.Unlock()

	if _, exists := c.subscribers[agentID]; exists {
		return nil, fmt.Errorf("agent %s already subscribed", agentID)
	}

	ch := make(chan AgentMessage, 100)
	c.subscribers[agentID] = ch
	return ch, nil
}

// Unsubscribe removes an agent's message channel.
func (c *InMemoryComms) Unsubscribe(ctx context.Context, agentID string) error {
	c.mu.Lock()
	defer c.mu.Unlock()

	ch, exists := c.subscribers[agentID]
	if !exists {
		return fmt.Errorf("agent %s not subscribed", agentID)
	}

	close(ch)
	delete(c.subscribers, agentID)
	return nil
}

// AgentWithComms wraps an Agent with communication capabilities.
type AgentWithComms struct {
	agentID string
	comms   AgentComms
}

// NewAgentWithComms creates a new AgentWithComms instance.
func NewAgentWithComms(agentID string, comms AgentComms) *AgentWithComms {
	return &AgentWithComms{
		agentID: agentID,
		comms:   comms,
	}
}

// Send sends a message to another agent.
func (a *AgentWithComms) Send(ctx context.Context, to string, msgType string, payload map[string]any) error {
	msg := AgentMessage{
		From:      a.agentID,
		To:        to,
		Type:      msgType,
		Payload:   payload,
		Timestamp: time.Now(),
		ID:        fmt.Sprintf("%s-%d", a.agentID, time.Now().UnixNano()),
	}
	return a.comms.Send(ctx, msg)
}

// Broadcast sends a message to all agents.
func (a *AgentWithComms) Broadcast(ctx context.Context, msgType string, payload map[string]any) error {
	msg := AgentMessage{
		From:      a.agentID,
		Type:      msgType,
		Payload:   payload,
		Timestamp: time.Now(),
		ID:        fmt.Sprintf("%s-%d", a.agentID, time.Now().UnixNano()),
	}
	return a.comms.Broadcast(ctx, msg)
}

// Listen starts listening for incoming messages.
func (a *AgentWithComms) Listen(ctx context.Context, handler func(AgentMessage) error) error {
	ch, err := a.comms.Subscribe(ctx, a.agentID)
	if err != nil {
		return err
	}
	defer func() { _ = a.comms.Unsubscribe(ctx, a.agentID) }()

	for {
		select {
		case msg, ok := <-ch:
			if !ok {
				return nil
			}
			if err := handler(msg); err != nil {
				return err
			}
		case <-ctx.Done():
			return ctx.Err()
		}
	}
}
