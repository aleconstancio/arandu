package scheduler

import (
	"context"

	"github.com/aleconstancio/talos/infra/worker"
)

// SimpleRouter routes events by their type field to registered handlers.
type SimpleRouter struct {
	handlers map[string]worker.EventHandler
}

func (r *SimpleRouter) Classify(_ context.Context, event worker.Event) string {
	return event.Type
}

func (r *SimpleRouter) Route(routeKey string) (worker.EventHandler, bool) {
	if r.handlers == nil {
		return nil, false
	}
	h, ok := r.handlers[routeKey]
	return h, ok
}
