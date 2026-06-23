package permission

import (
	"log/slog"
	"sync"

	"github.com/google/uuid"
)

// Approver is a callback that receives a permission request and returns approval.
// In a web UI, this would show a dialog. In CLI, it could auto-approve or prompt.
type Approver func(req Request) bool

// InMemoryService is a thread-safe permission service for development and testing.
type InMemoryService struct {
	mode          PermissionMode
	approver      Approver
	autoApprove   map[string]bool // sessionID -> auto-approved
	mu            sync.RWMutex
	pending       map[string]chan bool
}

// NewInMemoryService creates a permission service with the given mode.
// The approver callback is called for requests that need user consent.
func NewInMemoryService(mode PermissionMode, approver Approver) *InMemoryService {
	if approver == nil {
		approver = func(req Request) bool { return true }
	}
	return &InMemoryService{
		mode:        mode,
		approver:    approver,
		autoApprove: make(map[string]bool),
		pending:     make(map[string]chan bool),
	}
}

func (s *InMemoryService) Request(_ interface{}, req Request) bool {
	switch s.mode {
	case ModeDisabled:
		return true
	case ModeAutoApproveSession:
		s.mu.RLock()
		approved := s.autoApprove[req.SessionID]
		s.mu.RUnlock()
		if approved {
			return true
		}
	case ModeAutoApproveReadOnly:
		if req.ReadOnly {
			return true
		}
	}

	s.mu.RLock()
	approved := s.autoApprove[req.SessionID]
	s.mu.RUnlock()
	if approved {
		return true
	}

	if req.ID == "" {
		req.ID = uuid.New().String()
	}

	slog.Info("permission request",
		"tool", req.ToolName,
		"action", req.Action,
		"session", req.SessionID,
		"read_only", req.ReadOnly,
	)

	return s.approver(req)
}

func (s *InMemoryService) GrantSession(sessionID string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.autoApprove[sessionID] = true
	slog.Info("permission auto-approved for session", "session", sessionID)
}

func (s *InMemoryService) IsSessionAutoApproved(sessionID string) bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.autoApprove[sessionID]
}
