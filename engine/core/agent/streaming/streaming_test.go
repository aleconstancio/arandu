package streaming_test

import (
	"testing"
	"time"

	"github.com/aleconstancio/arandu/v2/engine/core/agent/streaming"
)

func TestStageEmitterFunc(t *testing.T) {
	var received streaming.StageEvent
	f := streaming.StageEmitterFunc(func(e streaming.StageEvent) {
		received = e
	})

	event := streaming.StageEvent{
		TurnID: "turn-1",
		Stage:  "test",
		Type:   streaming.StageEventStarted,
	}
	f.Emit(event)

	if received.TurnID != "turn-1" {
		t.Errorf("expected TurnID turn-1, got %s", received.TurnID)
	}
	if received.Type != streaming.StageEventStarted {
		t.Errorf("expected StageEventStarted, got %s", received.Type)
	}
}

func TestTeeEmitter(t *testing.T) {
	var count int
	emitters := streaming.TeeEmitter{
		streaming.StageEmitterFunc(func(e streaming.StageEvent) { count++ }),
		streaming.StageEmitterFunc(func(e streaming.StageEvent) { count++ }),
		streaming.StageEmitterFunc(func(e streaming.StageEvent) { count++ }),
	}

	emitters.Emit(streaming.StageEvent{Type: streaming.StageEventCompleted})
	if count != 3 {
		t.Errorf("expected 3 emissions, got %d", count)
	}
}

func TestChannelEmitter(t *testing.T) {
	ce := streaming.NewChannelEmitter(10)

	event := streaming.StageEvent{
		TurnID:   "turn-2",
		Stage:    "gen",
		Type:     streaming.StageEventCompleted,
		Duration: 100 * time.Millisecond,
	}
	ce.Emit(event)

	select {
	case got := <-ce.Events():
		if got.TurnID != "turn-2" {
			t.Errorf("expected TurnID turn-2, got %s", got.TurnID)
		}
		if got.Duration != 100*time.Millisecond {
			t.Errorf("expected duration 100ms, got %v", got.Duration)
		}
	default:
		t.Fatal("channel emitter did not deliver event")
	}
}

func TestChannelEmitterDropsWhenFull(t *testing.T) {
	ce := streaming.NewChannelEmitter(1)

	ce.Emit(streaming.StageEvent{TurnID: "1"})
	ce.Emit(streaming.StageEvent{TurnID: "2"}) // should be dropped

	got := <-ce.Events()
	if got.TurnID != "1" {
		t.Errorf("expected first event, got %s", got.TurnID)
	}

	select {
	case <-ce.Events():
		t.Fatal("expected no second event (should be dropped)")
	default:
		// expected
	}
}
