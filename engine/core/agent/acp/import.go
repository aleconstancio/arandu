package acp

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"sync"
	"time"

	"github.com/urupedev/arandu/v2/engine/core/agent/sessionimport"
)

// DefaultImportProvider is the provider ID used when an ACP archive is created
// without an explicit instance ID.
const DefaultImportProvider = sessionimport.Provider("acp")

// Archive records ACP sessions, prompts and events as provider-neutral
// sessions that can be scanned and imported. It performs no network I/O and
// preserves ACP session IDs verbatim.
//
// An Archive is safe for concurrent use.
type Archive struct {
	mu       sync.RWMutex
	provider sessionimport.Provider
	sessions map[string]*archivedSession
	now      func() time.Time
}

type archivedSession struct {
	session   Session
	turns     []sessionimport.Turn
	updatedAt time.Time
}

// NewArchive creates an empty ACP archive for one provider instance. An empty
// provider ID defaults to DefaultImportProvider.
func NewArchive(provider sessionimport.Provider) *Archive {
	if provider == "" {
		provider = DefaultImportProvider
	}
	return &Archive{
		provider: provider,
		sessions: make(map[string]*archivedSession),
		now:      time.Now,
	}
}

// Provider returns the provider instance ID preserved in imported provenance.
func (a *Archive) Provider() sessionimport.Provider { return a.provider }

// RecordSession records or refreshes one ACP session. Existing turns are kept.
func (a *Archive) RecordSession(session Session) error {
	if session.ID == "" {
		return fmt.Errorf("%w: empty ACP session id", sessionimport.ErrInvalidSession)
	}

	created := time.Time{}
	if session.CreatedAt > 0 {
		created = time.UnixMilli(session.CreatedAt)
	}

	a.mu.Lock()
	defer a.mu.Unlock()

	record, ok := a.sessions[session.ID]
	if !ok {
		updatedAt := created
		if updatedAt.IsZero() {
			updatedAt = a.now()
		}
		record = &archivedSession{updatedAt: updatedAt}
		a.sessions[session.ID] = record
	}
	record.session = session
	return nil
}

// RecordPrompt appends a user prompt to a recorded session.
func (a *Archive) RecordPrompt(sessionID, message string) error {
	return a.RecordTurn(sessionID, sessionimport.Turn{
		Role:    sessionimport.RoleUser,
		Content: message,
	})
}

// RecordEvent maps one ACP event to a neutral turn. The ACP event type is kept
// in turn metadata; provider payloads are serialized but never interpreted by
// Arandu orchestration.
func (a *Archive) RecordEvent(sessionID string, event Event) error {
	turn := sessionimport.Turn{
		Role:    eventRole(event.Type),
		Content: stringifyPayload(event.Payload),
	}
	if event.Type != "" {
		turn.Metadata = map[string]string{"acp.event": event.Type}
	}
	return a.RecordTurn(sessionID, turn)
}

// RecordTurn appends a caller-supplied neutral turn to a recorded session.
func (a *Archive) RecordTurn(sessionID string, turn sessionimport.Turn) error {
	if sessionID == "" {
		return fmt.Errorf("%w: empty ACP session id", sessionimport.ErrInvalidSession)
	}
	if !turn.Role.Valid() {
		return fmt.Errorf("%w: unknown role %q", sessionimport.ErrInvalidSession, turn.Role)
	}

	a.mu.Lock()
	defer a.mu.Unlock()

	record, ok := a.sessions[sessionID]
	if !ok {
		return fmt.Errorf("%w: %s", sessionimport.ErrSessionNotFound, sessionID)
	}
	if turn.Timestamp.IsZero() {
		turn.Timestamp = a.now()
	}
	record.turns = append(record.turns, cloneTurn(turn))
	record.updatedAt = turn.Timestamp
	return nil
}

// Scan implements sessionimport.Source.
func (a *Archive) Scan(_ context.Context, req sessionimport.ScanRequest) (sessionimport.ScanResult, error) {
	if req.Limit < 0 {
		return sessionimport.ScanResult{}, fmt.Errorf("%w: negative limit", sessionimport.ErrInvalidRequest)
	}
	if req.Provider != "" && req.Provider != a.provider {
		return sessionimport.ScanResult{}, nil
	}

	a.mu.RLock()
	sessions := make([]sessionimport.ProviderSession, 0, len(a.sessions))
	for _, record := range a.sessions {
		session := a.providerSession(record)
		if req.CWD != "" && session.CWD != req.CWD {
			continue
		}
		if !req.Since.IsZero() && session.UpdatedAt.Before(req.Since) {
			continue
		}
		sessions = append(sessions, session)
	}
	a.mu.RUnlock()

	sort.Slice(sessions, func(i, j int) bool { return sessions[i].ID < sessions[j].ID })
	if req.Limit > 0 && len(sessions) > req.Limit {
		sessions = sessions[:req.Limit]
	}
	return sessionimport.ScanResult{Sessions: sessions}, nil
}

// Load implements sessionimport.Source.
func (a *Archive) Load(_ context.Context, req sessionimport.LoadRequest) (sessionimport.ProviderSession, error) {
	if req.Provider != "" && req.Provider != a.provider {
		return sessionimport.ProviderSession{}, fmt.Errorf(
			"%w: %q", sessionimport.ErrUnknownProvider, req.Provider,
		)
	}

	a.mu.RLock()
	defer a.mu.RUnlock()

	record, ok := a.sessions[req.SessionID]
	if !ok {
		return sessionimport.ProviderSession{}, fmt.Errorf(
			"%w: %s", sessionimport.ErrSessionNotFound, req.SessionID,
		)
	}
	return a.providerSession(record), nil
}

func (a *Archive) providerSession(record *archivedSession) sessionimport.ProviderSession {
	created := time.Time{}
	if record.session.CreatedAt > 0 {
		created = time.UnixMilli(record.session.CreatedAt)
	}
	turns := make([]sessionimport.Turn, len(record.turns))
	for i, turn := range record.turns {
		turns[i] = cloneTurn(turn)
	}
	return sessionimport.ProviderSession{
		Provider:  a.provider,
		ID:        record.session.ID,
		CWD:       record.session.CWD,
		Model:     record.session.Model,
		CreatedAt: created,
		UpdatedAt: record.updatedAt,
		Turns:     turns,
	}
}

func cloneTurn(turn sessionimport.Turn) sessionimport.Turn {
	cloned := turn
	if turn.Metadata != nil {
		cloned.Metadata = make(map[string]string, len(turn.Metadata))
		for key, value := range turn.Metadata {
			cloned.Metadata[key] = value
		}
	}
	return cloned
}

func eventRole(eventType string) sessionimport.Role {
	switch eventType {
	case "tool", "tool_result":
		return sessionimport.RoleTool
	case "error":
		return sessionimport.RoleSystem
	default:
		return sessionimport.RoleAssistant
	}
}

func stringifyPayload(payload any) string {
	switch value := payload.(type) {
	case nil:
		return ""
	case string:
		return value
	case []byte:
		return string(value)
	case json.RawMessage:
		return string(value)
	default:
		encoded, err := json.Marshal(value)
		if err != nil {
			return fmt.Sprint(value)
		}
		return string(encoded)
	}
}

// RecordingService wraps an ACP Service and records sessions, prompts and
// events into an Archive. All other behavior is delegated unchanged, so the
// adapter is additive to the ACP public contract.
type RecordingService struct {
	Service
	archive *Archive
}

// NewRecordingService wraps service. A nil archive creates a default archive.
func NewRecordingService(service Service, archive *Archive) *RecordingService {
	if archive == nil {
		archive = NewArchive(DefaultImportProvider)
	}
	return &RecordingService{Service: service, archive: archive}
}

// Archive returns the archive receiving recorded ACP activity.
func (s *RecordingService) Archive() *Archive { return s.archive }

// NewSession implements Service.
func (s *RecordingService) NewSession(ctx context.Context, cwd string) (*Session, error) {
	session, err := s.Service.NewSession(ctx, cwd)
	if err != nil {
		return nil, err
	}
	if err := s.archive.RecordSession(*session); err != nil {
		return session, err
	}
	return session, nil
}

// Prompt implements Service and records the prompt plus every event emitted by
// the wrapped service.
func (s *RecordingService) Prompt(ctx context.Context, sessionID, message string) (<-chan Event, error) {
	events, err := s.Service.Prompt(ctx, sessionID, message)
	if err != nil {
		return nil, err
	}

	if err := s.archive.RecordPrompt(sessionID, message); err != nil {
		if !errors.Is(err, sessionimport.ErrSessionNotFound) {
			_ = s.Service.Cancel(ctx, sessionID)
			return nil, err
		}
		if recordErr := s.ensureRecorded(ctx, sessionID); recordErr != nil {
			_ = s.Service.Cancel(ctx, sessionID)
			return nil, recordErr
		}
		if recordErr := s.archive.RecordPrompt(sessionID, message); recordErr != nil {
			_ = s.Service.Cancel(ctx, sessionID)
			return nil, recordErr
		}
	}

	recorded := make(chan Event)
	go func() {
		defer close(recorded)
		for event := range events {
			_ = s.archive.RecordEvent(sessionID, event)
			select {
			case recorded <- event:
			case <-ctx.Done():
				return
			}
		}
	}()
	return recorded, nil
}

// ListSessions implements Service and captures sessions created outside the
// wrapper so they can still be scanned and imported.
func (s *RecordingService) ListSessions(ctx context.Context) ([]Session, error) {
	sessions, err := s.Service.ListSessions(ctx)
	if err != nil {
		return nil, err
	}
	for _, session := range sessions {
		_ = s.archive.RecordSession(session)
	}
	return sessions, nil
}

func (s *RecordingService) ensureRecorded(ctx context.Context, sessionID string) error {
	sessions, err := s.Service.ListSessions(ctx)
	if err != nil {
		return err
	}
	for _, session := range sessions {
		if session.ID != sessionID {
			continue
		}
		return s.archive.RecordSession(session)
	}
	return fmt.Errorf("%w: %s", sessionimport.ErrSessionNotFound, sessionID)
}

var (
	_ Service              = (*RecordingService)(nil)
	_ sessionimport.Source = (*Archive)(nil)
)
