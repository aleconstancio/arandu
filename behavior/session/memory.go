package session

import (
	"context"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/urupedev/arandu/v2/domain"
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

func (s *MemoryStore) Create(ctx context.Context, organizationID string) (*Session, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	id := "sess_" + uuid.NewString()

	sesh := &Session{
		ID:             id,
		OrganizationID: organizationID,
		CreatedAt:      time.Now(),
		UpdatedAt:      time.Now(),
		Turns:          make([]Turn, 0),
		Status:         StatusActive,
	}

	if _, ok := s.store[organizationID]; !ok {
		s.store[organizationID] = make(map[string]*Session)
	}
	s.store[organizationID][id] = sesh

	return sesh, nil
}

func cloneMetadata(m map[string]any) map[string]any {
	if m == nil {
		return nil
	}
	cloned := make(map[string]any, len(m))
	for k, v := range m {
		cloned[k] = v
	}
	return cloned
}

func (s *MemoryStore) Get(ctx context.Context, organizationID, sessionID string) (*Session, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	organization, ok := s.store[organizationID]
	if !ok {
		return nil, ErrSessionNotFound
	}
	sesh, ok := organization[sessionID]
	if !ok {
		return nil, ErrSessionNotFound
	}

	copied := *sesh
	copied.Turns = make([]Turn, len(sesh.Turns))
	copy(copied.Turns, sesh.Turns)
	for i := range sesh.Turns {
		copied.Turns[i].ToolCalls = append([]domain.ToolCall(nil), sesh.Turns[i].ToolCalls...)
		copied.Turns[i].ToolResults = append([]domain.ToolResult(nil), sesh.Turns[i].ToolResults...)
	}
	copied.Metadata = cloneMetadata(sesh.Metadata)

	return &copied, nil
}

func (s *MemoryStore) List(ctx context.Context, organizationID string) ([]Session, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	organization, ok := s.store[organizationID]
	if !ok {
		return nil, nil
	}

	sessions := make([]Session, 0, len(organization))
	for _, sesh := range organization {
		light := *sesh
		light.Turns = nil
		light.Metadata = cloneMetadata(sesh.Metadata)
		sessions = append(sessions, light)
	}
	return sessions, nil
}

func (s *MemoryStore) Update(ctx context.Context, organizationID, sessionID string, updates SessionUpdates) (*Session, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	organization, ok := s.store[organizationID]
	if !ok {
		return nil, ErrSessionNotFound
	}
	sesh, ok := organization[sessionID]
	if !ok {
		return nil, ErrSessionNotFound
	}

	if updates.Title != nil {
		sesh.Title = *updates.Title
	}
	if updates.Pinned != nil {
		sesh.Pinned = *updates.Pinned
	}
	if updates.Archived != nil {
		sesh.Archived = *updates.Archived
	}
	if updates.Status != nil {
		sesh.Status = *updates.Status
	}
	if updates.Metadata != nil {
		sesh.Metadata = cloneMetadata(updates.Metadata)
	}
	sesh.UpdatedAt = time.Now()

	copied := *sesh
	copied.Turns = make([]Turn, len(sesh.Turns))
	copy(copied.Turns, sesh.Turns)
	for i := range sesh.Turns {
		copied.Turns[i].ToolCalls = append([]domain.ToolCall(nil), sesh.Turns[i].ToolCalls...)
		copied.Turns[i].ToolResults = append([]domain.ToolResult(nil), sesh.Turns[i].ToolResults...)
	}
	copied.Metadata = cloneMetadata(sesh.Metadata)

	return &copied, nil
}

func (s *MemoryStore) AddTurn(ctx context.Context, organizationID, sessionID string, turn Turn, maxTurns int) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	organization, ok := s.store[organizationID]
	if !ok {
		return ErrSessionNotFound
	}
	sesh, ok := organization[sessionID]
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

// ReplaceTurns replaces every turn of a session in place.
func (s *MemoryStore) ReplaceTurns(ctx context.Context, organizationID, sessionID string, turns []Turn) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	organization, ok := s.store[organizationID]
	if !ok {
		return ErrSessionNotFound
	}
	sesh, ok := organization[sessionID]
	if !ok {
		return ErrSessionNotFound
	}

	replaced := make([]Turn, len(turns))
	copy(replaced, turns)
	for i := range turns {
		replaced[i].ToolCalls = append([]domain.ToolCall(nil), turns[i].ToolCalls...)
		replaced[i].ToolResults = append([]domain.ToolResult(nil), turns[i].ToolResults...)
	}
	sesh.Turns = replaced
	sesh.UpdatedAt = time.Now()
	return nil
}

func (s *MemoryStore) Delete(ctx context.Context, organizationID, sessionID string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	organization, ok := s.store[organizationID]
	if !ok {
		return ErrSessionNotFound
	}
	delete(organization, sessionID)
	return nil
}

func (s *MemoryStore) UpdateStatus(ctx context.Context, organizationID, sessionID string, status Status) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	organization, ok := s.store[organizationID]
	if !ok {
		return ErrSessionNotFound
	}
	sesh, ok := organization[sessionID]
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

	for organizationID, organization := range s.store {
		for sessionID, sess := range organization {
			if sess.UpdatedAt.Before(cutoff) {
				delete(organization, sessionID)
				removed++
			}
		}
		if len(organization) == 0 {
			delete(s.store, organizationID)
		}
	}
	return removed, nil
}
