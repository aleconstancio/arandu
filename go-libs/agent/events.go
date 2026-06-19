package agent

import "context"

// EventType categorizes pipeline trigger events.
type EventType string

const (
	EventReactive EventType = "reactive" // Direct mention, reply, keyword
	EventAmbient  EventType = "ambient"  // Volume pulse, time pulse
	EventPassive  EventType = "passive"  // Passive mode — no intervention
	EventSkipped  EventType = "skipped"  // Below threshold
)

// PulseDetector determines if an event should trigger the pipeline.
type PulseDetector interface {
	ShouldProcess(ctx context.Context, input *PipelineInput) (bool, EventType, string, error)
}

// NoOpPulseDetector always approves processing.
type NoOpPulseDetector struct{}

func (d *NoOpPulseDetector) ShouldProcess(_ context.Context, _ *PipelineInput) (bool, EventType, string, error) {
	return true, EventReactive, "always", nil
}
