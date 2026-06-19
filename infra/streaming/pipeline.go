package streaming

import (
	"context"
	"fmt"
	"time"

	"github.com/aleconstancio/thoth/go-libs/agent"
)

// PipelineStreamer subscribes to an agent.StageEmitter and converts lifecycle
// events into streaming.Event values on the returned channel. The channel is
// closed when the provided context is done or the emitter stops producing.
func PipelineStreamer(ctx context.Context, emitter agent.StageEmitter) <-chan Event {
	ch := make(chan Event, 32)

	ce, ok := emitter.(*agent.ChannelEmitter)
	if ok {
		go pipeChannelEmitter(ctx, ce, ch)
		return ch
	}

	// Wrap any StageEmitter via TeeEmitter trick: emit into our channel.
	// The caller is expected to use a ChannelEmitter for production wiring.
	close(ch)
	return ch
}

// pipeChannelEmitter reads StageEvents from a ChannelEmitter and writes
// converted SSE events to the output channel. It stops when ctx is cancelled.
func pipeChannelEmitter(ctx context.Context, ce *agent.ChannelEmitter, out chan<- Event) {
	defer close(out)
	for {
		select {
		case <-ctx.Done():
			return
		case se, ok := <-ce.Events():
			if !ok {
				return
			}
			select {
			case out <- stageToSSE(se):
			case <-ctx.Done():
				return
			}
		}
	}
}

// stageToSSE converts an agent.StageEvent to a streaming.Event.
func stageToSSE(se agent.StageEvent) Event {
	status := "started"
	switch se.Type {
	case agent.StageEventCompleted:
		status = "completed"
	case agent.StageEventFailed:
		status = "failed"
	}

	var durationMs int64
	if se.Duration > 0 {
		durationMs = int64(se.Duration / time.Millisecond)
	}

	return Event{
		ID:    fmt.Sprintf("%s_%s", se.TurnID, se.Stage),
		Event: "stage",
		Data: StageEvent{
			Stage:      se.Stage,
			Status:     status,
			DurationMs: durationMs,
		},
	}
}

// StageEmitterAdapter wraps a function as an agent.StageEmitter that converts
// events to streaming.Event and passes them to the provided callback.
func StageEmitterAdapter(fn func(Event)) agent.StageEmitter {
	return agent.StageEmitterFunc(func(se agent.StageEvent) {
		fn(stageToSSE(se))
	})
}
