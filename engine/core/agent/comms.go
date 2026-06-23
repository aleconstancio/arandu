package agent

import (
	"context"
	"fmt"
	"sync"
	"time"
)

// AgentMessage is a message sent between agents.
type AgentMessage struct {
	From      string         `json:"from"`
	To        string         `json:"to"`
	Type      string         `json:"type"`
	Payload   map[string]any `json:"payload"`
	Timestamp time.Time      `json:"timestamp"`
	ID        string         `json:"id"`
}

// MessageType constants for common inter-agent messages.
const (
	MessageTypeHandoff    = "handoff"     // Agent hands off to another agent
	MessageTypeQuery      = "query"       // Agent requests information
	MessageTypeResponse   = "response"    // Response to a query
	MessageTypeBroadcast  = "broadcast"   // Message to all agents
	MessageTypeCollaborate = "collaborate" // Request for collaboration
)

// AgentComms defines the interface for inter-agent communication.
type AgentComms interface {
	// Send sends a message to a specific agent.
	Send(ctx context.Context, msg AgentMessage) error

	// Broadcast sends a message to all agents.
	Broadcast(ctx context.Context, msg AgentMessage) error

	// Subscribe returns a channel of messages for a specific agent.
	Subscribe(ctx context.Context, agentID string) (<-chan AgentMessage, error)

	// Unsubscribe stops receiving messages for an agent.
	Unsubscribe(ctx context.Context, agentID string) error
}

// InMemoryComms is a simple in-memory implementation of AgentComms.
type InMemoryComms struct {
	mu          sync.RWMutex
	subscribers map[string][]chan AgentMessage
}

// NewInMemoryComms creates a new in-memory communication system.
func NewInMemoryComms() *InMemoryComms {
	return &InMemoryComms{
		subscribers: make(map[string][]chan AgentMessage),
	}
}

// Send sends a message to a specific agent.
func (c *InMemoryComms) Send(ctx context.Context, msg AgentMessage) error {
	c.mu.RLock()
	defer c.mu.RUnlock()

	if msg.Timestamp.IsZero() {
		msg.Timestamp = time.Now()
	}
	if msg.ID == "" {
		msg.ID = fmt.Sprintf("msg-%d", time.Now().UnixNano())
	}

	subs, ok := c.subscribers[msg.To]
	if !ok || len(subs) == 0 {
		return fmt.Errorf("agent %s not subscribed", msg.To)
	}

	for _, ch := range subs {
		select {
		case ch <- msg:
		default:
			// Channel full, skip
		}
	}

	return nil
}

// Broadcast sends a message to all agents.
func (c *InMemoryComms) Broadcast(ctx context.Context, msg AgentMessage) error {
	c.mu.RLock()
	defer c.mu.RUnlock()

	if msg.Timestamp.IsZero() {
		msg.Timestamp = time.Now()
	}
	if msg.ID == "" {
		msg.ID = fmt.Sprintf("msg-%d", time.Now().UnixNano())
	}

	for agentID, subs := range c.subscribers {
		if agentID == msg.From {
			continue // Don't send to self
		}
		for _, ch := range subs {
			select {
			case ch <- msg:
			default:
				// Channel full, skip
			}
		}
	}

	return nil
}

// Subscribe returns a channel of messages for a specific agent.
func (c *InMemoryComms) Subscribe(ctx context.Context, agentID string) (<-chan AgentMessage, error) {
	c.mu.Lock()
	defer c.mu.Unlock()

	ch := make(chan AgentMessage, 64)
	c.subscribers[agentID] = append(c.subscribers[agentID], ch)

	return ch, nil
}

// Unsubscribe stops receiving messages for an agent.
func (c *InMemoryComms) Unsubscribe(ctx context.Context, agentID string) error {
	c.mu.Lock()
	defer c.mu.Unlock()

	subs, ok := c.subscribers[agentID]
	if !ok {
		return nil
	}

	for _, ch := range subs {
		close(ch)
	}

	delete(c.subscribers, agentID)
	return nil
}

// AgentWithComms extends Agent with inter-agent communication capabilities.
type AgentWithComms struct {
	*Agent
	comms    AgentComms
	agentID  string
}

// NewAgentWithComms creates an agent with communication capabilities.
func NewAgentWithComms(a *Agent, comms AgentComms, agentID string) *AgentWithComms {
	return &AgentWithComms{
		Agent:   a,
		comms:   comms,
		agentID: agentID,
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
	}
	return a.comms.Send(ctx, msg)
}

// Broadcast sends a message to all other agents.
func (a *AgentWithComms) Broadcast(ctx context.Context, msgType string, payload map[string]any) error {
	msg := AgentMessage{
		From:      a.agentID,
		To:        "*", // Broadcast
		Type:      msgType,
		Payload:   payload,
		Timestamp: time.Now(),
	}
	return a.comms.Broadcast(ctx, msg)
}

// Listen starts listening for incoming messages and processes them.
func (a *AgentWithComms) Listen(ctx context.Context, handler func(AgentMessage) error) error {
	ch, err := a.comms.Subscribe(ctx, a.agentID)
	if err != nil {
		return err
	}

	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case msg, ok := <-ch:
			if !ok {
				return nil
			}
			if err := handler(msg); err != nil {
				// Log error but continue listening
				continue
			}
		}
	}
}
