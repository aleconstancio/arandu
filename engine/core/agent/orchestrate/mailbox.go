package orchestrate

import (
	"context"
	"fmt"
	"sync"
	"time"
)

type MessageType string

const (
	MessageTask      MessageType = "task"
	MessageResult    MessageType = "result"
	MessageQuestion  MessageType = "question"
	MessageBroadcast MessageType = "broadcast"
)

type Message struct {
	ID        string
	From      string
	To        string
	Type      MessageType
	Payload   any
	Metadata  map[string]any
	CreatedAt time.Time
}

type Mailbox struct {
	mu         sync.RWMutex
	channels   map[string]chan *Message
	bufferSize int
}

func NewMailbox(bufferSize int) *Mailbox {
	return &Mailbox{
		channels:   make(map[string]chan *Message),
		bufferSize: bufferSize,
	}
}

func (m *Mailbox) Register(name string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, exists := m.channels[name]; !exists {
		m.channels[name] = make(chan *Message, m.bufferSize)
	}
}

func (m *Mailbox) Send(msg *Message) error {
	m.mu.RLock()
	ch, ok := m.channels[msg.To]
	m.mu.RUnlock()
	if !ok {
		return fmt.Errorf("mailbox: agent %q not registered", msg.To)
	}
	select {
	case ch <- msg:
		return nil
	default:
		return fmt.Errorf("mailbox: inbox for %q is full", msg.To)
	}
}

func (m *Mailbox) Receive(ctx context.Context, agentName string) (*Message, error) {
	m.mu.RLock()
	ch, ok := m.channels[agentName]
	m.mu.RUnlock()
	if !ok {
		return nil, fmt.Errorf("mailbox: agent %q not registered", agentName)
	}
	select {
	case msg := <-ch:
		return msg, nil
	case <-ctx.Done():
		return nil, ctx.Err()
	}
}

func (m *Mailbox) Broadcast(msg *Message) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	for name, ch := range m.channels {
		if name == msg.From {
			continue
		}
		select {
		case ch <- msg:
		default:
		}
	}
}
