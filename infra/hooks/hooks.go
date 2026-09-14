package hooks

import (
	"context"
	"fmt"
	"sync"
)

// Event identifies a hook event type.
type Event string

const (
	EventPreTool  Event = "pre_tool"
	EventPostTool Event = "post_tool"
	EventPreChat  Event = "pre_chat"
	EventPostChat Event = "post_chat"
)

// Context holds information passed to hook handlers.
type Context struct {
	Event    Event
	ToolName string
	Input    any
	Output   any
	Error    error
	Metadata map[string]any
}

// Handler is a function that handles a hook event.
type Handler func(ctx context.Context, hookCtx *Context) error

// Service manages lifecycle hooks.
type Service interface {
	// Register adds a handler for the given event.
	Register(event Event, handler Handler)
	// Run executes all handlers for the given event.
	Run(ctx context.Context, hookCtx *Context) error
}

// InMemoryService is a thread-safe in-memory hook service.
type InMemoryService struct {
	mu       sync.RWMutex
	handlers map[Event][]Handler
}

// NewService creates a new hook service.
func NewService() *InMemoryService {
	return &InMemoryService{
		handlers: make(map[Event][]Handler),
	}
}

func (s *InMemoryService) Register(event Event, handler Handler) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.handlers[event] = append(s.handlers[event], handler)
}

func (s *InMemoryService) Run(ctx context.Context, hookCtx *Context) error {
	s.mu.RLock()
	handlers := s.handlers[hookCtx.Event]
	s.mu.RUnlock()

	for _, handler := range handlers {
		if err := handler(ctx, hookCtx); err != nil {
			return fmt.Errorf("hook %s: %w", hookCtx.Event, err)
		}
	}
	return nil
}
