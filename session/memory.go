package session

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/aleconstancio/thoth/providers/llmiface"
)

type MemoryStore struct {
	mu    sync.RWMutex
	store map[string]map[string]*Session
}

func NewMemoryStore() *MemoryStore {
	return &MemoryStore{
		store: make(map[string]map[string]*Session),
	}
}

func (s *MemoryStore) Create(ctx context.Context, tenantID string) (*Session, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	id := fmt.Sprintf("sess_%d", time.Now().UnixNano())

	sesh := &Session{
		ID:        id,
		TenantID:  tenantID,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		Turns:     make([]Turn, 0),
		Status:    StatusActive,
	}

	if _, ok := s.store[tenantID]; !ok {
		s.store[tenantID] = make(map[string]*Session)
	}
	s.store[tenantID][id] = sesh

	return sesh, nil
}

func (s *MemoryStore) Get(ctx context.Context, tenantID, sessionID string) (*Session, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	tenant, ok := s.store[tenantID]
	if !ok {
		return nil, ErrSessionNotFound
	}
	sesh, ok := tenant[sessionID]
	if !ok {
		return nil, ErrSessionNotFound
	}

	copied := *sesh
	copied.Turns = make([]Turn, len(sesh.Turns))
	copy(copied.Turns, sesh.Turns)
	for i := range sesh.Turns {
		copied.Turns[i].ToolCalls = append([]llmiface.ToolCall(nil), sesh.Turns[i].ToolCalls...)
		copied.Turns[i].ToolResults = append([]llmiface.ToolResult(nil), sesh.Turns[i].ToolResults...)
	}

	return &copied, nil
}

func (s *MemoryStore) List(ctx context.Context, tenantID string) ([]Session, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	tenant, ok := s.store[tenantID]
	if !ok {
		return nil, nil
	}

	sessions := make([]Session, 0, len(tenant))
	for _, sesh := range tenant {
		light := *sesh
		light.Turns = nil
		sessions = append(sessions, light)
	}
	return sessions, nil
}

func (s *MemoryStore) AddTurn(ctx context.Context, tenantID, sessionID string, turn Turn, maxTurns int) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	tenant, ok := s.store[tenantID]
	if !ok {
		return ErrSessionNotFound
	}
	sesh, ok := tenant[sessionID]
	if !ok {
		return ErrSessionNotFound
	}

	sesh.Turns = append(sesh.Turns, turn)

	// Enforce max turns: drop oldest turns (FIFO) if limit exceeded
	if maxTurns > 0 && len(sesh.Turns) > maxTurns {
		excess := len(sesh.Turns) - maxTurns
		sesh.Turns = sesh.Turns[excess:]
	}

	sesh.UpdatedAt = time.Now()
	return nil
}

func (s *MemoryStore) Delete(ctx context.Context, tenantID, sessionID string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	tenant, ok := s.store[tenantID]
	if !ok {
		return ErrSessionNotFound
	}
	delete(tenant, sessionID)
	return nil
}

func (s *MemoryStore) UpdateStatus(ctx context.Context, tenantID, sessionID string, status Status) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	tenant, ok := s.store[tenantID]
	if !ok {
		return ErrSessionNotFound
	}
	sesh, ok := tenant[sessionID]
	if !ok {
		return ErrSessionNotFound
	}

	sesh.Status = status
	sesh.UpdatedAt = time.Now()
	return nil
}

var _ Store = (*MemoryStore)(nil)

// CleanupExpired removes sessions older than the given duration.
func (s *MemoryStore) CleanupExpired(_ context.Context, maxAge time.Duration) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	cutoff := time.Now().Add(-maxAge)
	removed := 0

	for tenantID, tenant := range s.store {
		for sessionID, sess := range tenant {
			if sess.UpdatedAt.Before(cutoff) {
				delete(tenant, sessionID)
				removed++
			}
		}
		if len(tenant) == 0 {
			delete(s.store, tenantID)
		}
	}
	return removed, nil
}
