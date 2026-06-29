package agent

import (
	"context"
	"errors"
	"sync"
	"testing"
)

func TestStageEmitterFuncReceivesEvents(t *testing.T) {
	var mu sync.Mutex
	var events []StageEvent
	emitter := StageEmitterFunc(func(e StageEvent) {
		mu.Lock()
		events = append(events, e)
		mu.Unlock()
	})

	emitter.Emit(StageEvent{TurnID: "t1", Stage: "ingest", Type: StageEventStarted})
	emitter.Emit(StageEvent{TurnID: "t1", Stage: "ingest", Type: StageEventCompleted})

	mu.Lock()
	defer mu.Unlock()
	if len(events) != 2 {
		t.Fatalf("expected 2 events, got %d", len(events))
	}
	if events[0].Type != StageEventStarted {
		t.Errorf("event[0].Type = %q, want %q", events[0].Type, StageEventStarted)
	}
	if events[1].Type != StageEventCompleted {
		t.Errorf("event[1].Type = %q, want %q", events[1].Type, StageEventCompleted)
	}
}

func TestTeeEmitterFansOut(t *testing.T) {
	var count1, count2 int
	e1 := StageEmitterFunc(func(_ StageEvent) { count1++ })
	e2 := StageEmitterFunc(func(_ StageEvent) { count2++ })

	tee := TeeEmitter{e1, e2}
	tee.Emit(StageEvent{TurnID: "t1", Stage: "s1", Type: StageEventStarted})

	if count1 != 1 || count2 != 1 {
		t.Errorf("expected both emitters to receive event, got count1=%d count2=%d", count1, count2)
	}
}

func TestChannelEmitterReceivesEvents(t *testing.T) {
	ce := NewChannelEmitter(10)

	ce.Emit(StageEvent{TurnID: "t1", Stage: "s1", Type: StageEventStarted})
	ce.Emit(StageEvent{TurnID: "t1", Stage: "s1", Type: StageEventCompleted})

	events := ce.Events()
	e1 := <-events
	e2 := <-events

	if e1.Type != StageEventStarted {
		t.Errorf("e1.Type = %q, want %q", e1.Type, StageEventStarted)
	}
	if e2.Type != StageEventCompleted {
		t.Errorf("e2.Type = %q, want %q", e2.Type, StageEventCompleted)
	}
}

func TestChannelEmitterNonBlocking(t *testing.T) {
	ce := NewChannelEmitter(1)

	ce.Emit(StageEvent{TurnID: "t1", Stage: "s1", Type: StageEventStarted})
	ce.Emit(StageEvent{TurnID: "t1", Stage: "s1", Type: StageEventCompleted})

	<-ce.Events()

	select {
	case <-ce.Events():
	default:
	}
}

func TestPipelineEmitsEventsWithEmitter(t *testing.T) {
	var mu sync.Mutex
	var events []StageEvent
	emitter := StageEmitterFunc(func(e StageEvent) {
		mu.Lock()
		events = append(events, e)
		mu.Unlock()
	})

	gen := &mockGenerator{result: &GatewayTurnResult{ReplyText: "ok"}}
	p := NewPipeline(
		WithStage(GenerateStage(gen)),
		WithEmitter(emitter),
	)

	_, err := p.Run(context.Background(), "raw")
	if err != nil {
		t.Fatalf("Run() error: %v", err)
	}

	mu.Lock()
	defer mu.Unlock()

	if len(events) < 2 {
		t.Fatalf("expected at least 2 events, got %d", len(events))
	}
	if events[0].Type != StageEventStarted || events[0].Stage != "generate" {
		t.Errorf("first event = %+v, want stage=generate type=started", events[0])
	}
	if events[1].Type != StageEventCompleted || events[1].Stage != "generate" {
		t.Errorf("second event = %+v, want stage=generate type=completed", events[1])
	}
}

func TestPipelineEmitsFailedOnStageError(t *testing.T) {
	var mu sync.Mutex
	var events []StageEvent
	emitter := StageEmitterFunc(func(e StageEvent) {
		mu.Lock()
		events = append(events, e)
		mu.Unlock()
	})

	gen := &mockGenerator{err: errors.New("llm timeout")}
	p := NewPipeline(
		WithStage(GenerateStage(gen)),
		WithEmitter(emitter),
	)

	_, err := p.Run(context.Background(), "raw")
	if err == nil {
		t.Fatal("expected error")
	}

	mu.Lock()
	defer mu.Unlock()

	found := false
	for _, e := range events {
		if e.Type == StageEventFailed && e.Stage == "generate" {
			found = true
			if e.Error != "generate: llm timeout" {
				t.Errorf("event.Error = %q, want %q", e.Error, "generate: llm timeout")
			}
		}
	}
	if !found {
		t.Error("expected stage.failed event for generate")
	}
}
