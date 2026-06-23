package acp

import (
	"context"
	"encoding/json"
	"fmt"
	"sync"
	"time"
)

// Message is a JSON-RPC message for the ACP protocol.
type Message struct {
	JSONRPC string      `json:"jsonrpc"`
	ID      interface{} `json:"id,omitempty"`
	Method  string      `json:"method"`
	Params  interface{} `json:"params,omitempty"`
	Result  interface{} `json:"result,omitempty"`
	Error   *Error      `json:"error,omitempty"`
}

// Error is a JSON-RPC error.
type Error struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

// Session represents an ACP session.
type Session struct {
	ID        string `json:"id"`
	CWD       string `json:"cwd"`
	Model     string `json:"model,omitempty"`
	CreatedAt int64  `json:"created_at"`
}

// Event is an event sent to ACP clients.
type Event struct {
	Type    string      `json:"type"`
	Payload interface{} `json:"payload,omitempty"`
}

// Service manages ACP sessions and communication.
type Service interface {
	NewSession(ctx context.Context, cwd string) (*Session, error)
	Prompt(ctx context.Context, sessionID, message string) (<-chan Event, error)
	Cancel(ctx context.Context, sessionID string) error
	ListSessions(ctx context.Context) ([]Session, error)
	CloseSession(ctx context.Context, sessionID string) error
}

// Handler is called when an ACP message arrives.
type Handler func(ctx context.Context, msg *Message) *Message

// ServiceImpl is an in-memory ACP service.
type ServiceImpl struct {
	mu        sync.RWMutex
	sessions  map[string]*Session
	cancelFns map[string]context.CancelFunc
	handler   Handler
}

// NewService creates an ACP service with the given message handler.
func NewService(handler Handler) *ServiceImpl {
	return &ServiceImpl{
		sessions:  make(map[string]*Session),
		cancelFns: make(map[string]context.CancelFunc),
		handler:   handler,
	}
}

func (s *ServiceImpl) NewSession(_ context.Context, cwd string) (*Session, error) {
	id := fmt.Sprintf("acp-%d", time.Now().UnixMilli())
	sess := &Session{
		ID:        id,
		CWD:       cwd,
		CreatedAt: time.Now().UnixMilli(),
	}

	s.mu.Lock()
	s.sessions[id] = sess
	s.mu.Unlock()

	return sess, nil
}

func (s *ServiceImpl) Prompt(ctx context.Context, sessionID, message string) (<-chan Event, error) {
	s.mu.RLock()
	_, ok := s.sessions[sessionID]
	s.mu.RUnlock()

	if !ok {
		return nil, fmt.Errorf("session not found: %s", sessionID)
	}

	promptCtx, cancel := context.WithCancel(ctx)
	s.mu.Lock()
	s.cancelFns[sessionID] = cancel
	s.mu.Unlock()

	ch := make(chan Event, 64)

	go func() {
		defer close(ch)
		defer func() {
			s.mu.Lock()
			delete(s.cancelFns, sessionID)
			s.mu.Unlock()
		}()

		msg := &Message{
			JSONRPC: "2.0",
			Method:  "prompt",
			Params: map[string]interface{}{
				"session_id": sessionID,
				"message":    message,
			},
		}

		if s.handler != nil {
			resp := s.handler(promptCtx, msg)
			if resp != nil {
				select {
				case ch <- Event{Type: "response", Payload: resp.Result}:
				case <-promptCtx.Done():
				}
			}
		}
	}()

	return ch, nil
}

func (s *ServiceImpl) Cancel(_ context.Context, sessionID string) error {
	s.mu.Lock()
	cancel, ok := s.cancelFns[sessionID]
	s.mu.Unlock()

	if !ok {
		return fmt.Errorf("no active prompt: %s", sessionID)
	}
	cancel()
	return nil
}

func (s *ServiceImpl) ListSessions(_ context.Context) ([]Session, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	result := make([]Session, 0, len(s.sessions))
	for _, sess := range s.sessions {
		result = append(result, *sess)
	}
	return result, nil
}

func (s *ServiceImpl) CloseSession(_ context.Context, sessionID string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, ok := s.sessions[sessionID]; !ok {
		return fmt.Errorf("session not found: %s", sessionID)
	}
	delete(s.sessions, sessionID)
	delete(s.cancelFns, sessionID)
	return nil
}

// HandleMessage processes a raw JSON-RPC message.
func (s *ServiceImpl) HandleMessage(ctx context.Context, data []byte) []byte {
	var msg Message
	if err := json.Unmarshal(data, &msg); err != nil {
		resp := &Message{
			JSONRPC: "2.0",
			Error:   &Error{Code: -32700, Message: "parse error"},
		}
		out, _ := json.Marshal(resp)
		return out
	}

	if s.handler != nil {
		resp := s.handler(ctx, &msg)
		if resp != nil {
			out, _ := json.Marshal(resp)
			return out
		}
	}

	resp := &Message{
		JSONRPC: "2.0",
		ID:      msg.ID,
		Error:   &Error{Code: -32601, Message: "method not found"},
	}
	out, _ := json.Marshal(resp)
	return out
}
