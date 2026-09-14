package permission

import (
	"context"
	"log/slog"
	"sync"

	"github.com/google/uuid"
)

// Approver is a callback that receives a permission request and returns approval.
type Approver func(req Request) bool

// InMemoryService is a thread-safe permission service.
type InMemoryService struct {
	mode        PermissionMode
	approver    Approver
	autoApprove map[string]bool
	mu          sync.RWMutex
}

// NewInMemoryService creates a permission service with the given mode.
func NewInMemoryService(mode PermissionMode, approver Approver) *InMemoryService {
	if approver == nil {
		approver = func(req Request) bool { return true }
	}
	return &InMemoryService{
		mode:        mode,
		approver:    approver,
		autoApprove: make(map[string]bool),
	}
}

func (s *InMemoryService) Request(_ context.Context, req Request) bool {
	// Check session auto-approval first (applies to all modes)
	s.mu.RLock()
	approved := s.autoApprove[req.SessionID]
	s.mu.RUnlock()
	if approved {
		return true
	}

	switch s.mode {
	case ModeDisabled:
		return true
	case ModeAutoApproveReadOnly:
		if req.ReadOnly {
			return true
		}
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
