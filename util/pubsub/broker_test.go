package pubsub

import (
	"testing"
	"time"
)

func TestBrokerPublishSubscribe(t *testing.T) {
	broker := NewBroker[string]()

	sub := broker.Subscribe()

	broker.Publish(CreatedEvent, "hello")

	select {
	case event := <-sub:
		if event.Type != CreatedEvent {
			t.Fatalf("expected CreatedEvent, got %s", event.Type)
		}
		if event.Payload != "hello" {
			t.Fatalf("expected hello, got %s", event.Payload)
		}
	case <-time.After(time.Second):
		t.Fatal("timed out waiting for event")
	}
}

func TestBrokerMultipleSubscribers(t *testing.T) {
	broker := NewBroker[int]()

	sub1 := broker.Subscribe()
	sub2 := broker.Subscribe()

	broker.Publish(UpdatedEvent, 42)

	for _, sub := range []<-chan Event[int]{sub1, sub2} {
		select {
		case event := <-sub:
			if event.Payload != 42 {
				t.Fatalf("expected 42, got %d", event.Payload)
			}
		case <-time.After(time.Second):
			t.Fatal("timed out waiting for event")
		}
	}
}

func TestBrokerNonBlocking(t *testing.T) {
	broker := NewBroker[string]()

	// Create a subscriber with a small buffer
	_ = broker.Subscribe()

	// Fill the buffer
	for i := 0; i < 64; i++ {
		broker.Publish(CreatedEvent, "msg")
	}

	// This should not block (event dropped)
	broker.Publish(CreatedEvent, "dropped")

	if broker.SubscriberCount() != 1 {
		t.Fatalf("expected 1 subscriber, got %d", broker.SubscriberCount())
	}
}

func TestBrokerClose(t *testing.T) {
	broker := NewBroker[string]()

	sub := broker.Subscribe()
	broker.Close()

	_, ok := <-sub
	if ok {
		t.Fatal("expected channel to be closed")
	}

	if broker.SubscriberCount() != 0 {
		t.Fatalf("expected 0 subscribers after close, got %d", broker.SubscriberCount())
	}
}
