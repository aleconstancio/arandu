package pubsub

import (
	"sync"
	"sync/atomic"
)

// EventType identifies the kind of event.
type EventType string

const (
	CreatedEvent EventType = "created"
	UpdatedEvent EventType = "updated"
	DeletedEvent EventType = "deleted"
)

// Event wraps a typed payload with its event type.
type Event[T any] struct {
	Type    EventType
	Payload T
}

type subscriberID uint64

var nextID atomic.Uint64

type subscriberEntry[T any] struct {
	id  subscriberID
	ch  chan Event[T]
}

// Broker is a generic publish-subscribe broker for typed events.
// It fans out events to all subscribers non-blocking.
type Broker[T any] struct {
	mu          sync.RWMutex
	subscribers map[subscriberID]*subscriberEntry[T]
}

// NewBroker creates a new typed event broker.
func NewBroker[T any]() *Broker[T] {
	return &Broker[T]{
		subscribers: make(map[subscriberID]*subscriberEntry[T]),
	}
}

// Subscribe returns a channel that receives events.
func (b *Broker[T]) Subscribe() <-chan Event[T] {
	ch := make(chan Event[T], 64)
	id := subscriberID(nextID.Add(1)) - 1

	b.mu.Lock()
	b.subscribers[id] = &subscriberEntry[T]{id: id, ch: ch}
	b.mu.Unlock()

	return ch
}

// SubscribeWithID returns a channel and an unsubscribe function.
func (b *Broker[T]) SubscribeWithID() (<-chan Event[T], func()) {
	ch := make(chan Event[T], 64)
	id := subscriberID(nextID.Add(1)) - 1

	b.mu.Lock()
	b.subscribers[id] = &subscriberEntry[T]{id: id, ch: ch}
	b.mu.Unlock()

	unsub := func() {
		b.mu.Lock()
		defer b.mu.Unlock()
		if entry, ok := b.subscribers[id]; ok {
			close(entry.ch)
			delete(b.subscribers, id)
		}
	}

	return ch, unsub
}

// Publish sends an event to all subscribers non-blocking.
func (b *Broker[T]) Publish(eventType EventType, payload T) {
	event := Event[T]{
		Type:    eventType,
		Payload: payload,
	}

	b.mu.RLock()
	defer b.mu.RUnlock()

	for _, entry := range b.subscribers {
		select {
		case entry.ch <- event:
		default:
		}
	}
}

// SubscriberCount returns the number of active subscribers.
func (b *Broker[T]) SubscriberCount() int {
	b.mu.RLock()
	defer b.mu.RUnlock()
	return len(b.subscribers)
}

// Close closes all subscriber channels.
func (b *Broker[T]) Close() {
	b.mu.Lock()
	defer b.mu.Unlock()
	for _, entry := range b.subscribers {
		close(entry.ch)
	}
	b.subscribers = make(map[subscriberID]*subscriberEntry[T])
}
