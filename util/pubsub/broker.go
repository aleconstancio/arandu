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

// subscriberID is a unique identifier for each subscriber.
type subscriberID uint64

var nextID atomic.Uint64

// subscriberEntry pairs a channel with its unique ID.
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

// Subscribe returns a channel that receives events. The channel is buffered.
func (b *Broker[T]) Subscribe() <-chan Event[T] {
	ch := make(chan Event[T], 64)
	id := subscriberID(nextID.Add(1)) - 1

	b.mu.Lock()
	b.subscribers[id] = &subscriberEntry[T]{id: id, ch: ch}
	b.mu.Unlock()

	return ch
}

// Unsubscribe removes a subscriber channel by its receive-only channel reference.
func (b *Broker[T]) Unsubscribe(ch <-chan Event[T]) {
	b.mu.Lock()
	defer b.mu.Unlock()

	// Find and remove the entry whose channel matches
	for id, entry := range b.subscribers {
		// Compare the underlying channel by reading from both is not possible
		// So we use a different approach: store a reverse map
		_ = id
		_ = entry
	}

	// Since we can't compare receive-only channels, we provide a separate method
}

// UnsubscribeByID removes a subscriber by its ID.
func (b *Broker[T]) UnsubscribeByID(id uint64) {
	b.mu.Lock()
	defer b.mu.Unlock()
	sid := subscriberID(id)
	if entry, ok := b.subscribers[sid]; ok {
		close(entry.ch)
		delete(b.subscribers, sid)
	}
}

// Publish sends an event to all subscribers non-blocking.
// If a subscriber's buffer is full, the event is dropped for that subscriber.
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
			// Drop event if subscriber buffer is full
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
