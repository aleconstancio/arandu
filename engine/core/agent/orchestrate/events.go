package orchestrate

import "time"

type OrchEventType string

const (
	OrchEventStarted       OrchEventType = "orch.started"
	OrchEventAgentStarted  OrchEventType = "orch.agent.started"
	OrchEventAgentComplete OrchEventType = "orch.agent.complete"
	OrchEventAgentFailed   OrchEventType = "orch.agent.failed"
	OrchEventMerging       OrchEventType = "orch.merging"
	OrchEventComplete      OrchEventType = "orch.complete"
	OrchEventFailed        OrchEventType = "orch.failed"
)

type OrchEvent struct {
	Type      OrchEventType
	Pattern   string
	AgentName string
	Duration  time.Duration
	Error     error
	Metadata  map[string]any
}

type OrchEmitter interface {
	Emit(OrchEvent)
}

type OrchEmitterFunc func(OrchEvent)

func (f OrchEmitterFunc) Emit(e OrchEvent) { f(e) }
