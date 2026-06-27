// Package streaming provides stage lifecycle event types and emitters
// for pipeline execution telemetry.
package streaming

import "time"

// StageEventType describes the kind of stage event.
type StageEventType string

const (
	StageEventStarted   StageEventType = "stage.started"
	StageEventCompleted StageEventType = "stage.completed"
	StageEventFailed    StageEventType = "stage.failed"
)

// StageEvent is a progress event emitted during pipeline execution.
type StageEvent struct {
	TurnID   string         `json:"turn_id"`
	Stage    string         `json:"stage"`
	Type     StageEventType `json:"type"`
	Duration time.Duration  `json:"duration,omitempty"`
	Error    string         `json:"error,omitempty"`
}

// StageEmitter receives stage lifecycle events.
type StageEmitter interface {
	Emit(event StageEvent)
}

// StageEmitterFunc is a convenience adapter.
type StageEmitterFunc func(StageEvent)

func (f StageEmitterFunc) Emit(event StageEvent) { f(event) }

// TeeEmitter fans out events to multiple emitters.
type TeeEmitter []StageEmitter

func (t TeeEmitter) Emit(event StageEvent) {
	for _, e := range t {
		e.Emit(event)
	}
}

// ChannelEmitter sends events to a channel. Non-blocking — drops events if full.
type ChannelEmitter struct {
	ch chan StageEvent
}

func NewChannelEmitter(bufferSize int) *ChannelEmitter {
	return &ChannelEmitter{ch: make(chan StageEvent, bufferSize)}
}

func (c *ChannelEmitter) Emit(event StageEvent) {
	select {
	case c.ch <- event:
	default:
	}
}

func (c *ChannelEmitter) Events() <-chan StageEvent {
	return c.ch
}
