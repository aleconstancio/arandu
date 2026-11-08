package session

import (
	"context"
	"encoding/json"
	"errors"
	"testing"
	"time"

	"github.com/urupedev/arandu/v2/behavior/run"
	"github.com/urupedev/arandu/v2/engine/core/agent/sessionimport"
)

func importRecord(session sessionimport.ProviderSession, fingerprint string) sessionimport.ImportRecord {
	return sessionimport.ImportRecord{
		TenantID:    "tenant-1",
		Session:     session,
		Fingerprint: fingerprint,
	}
}

func importedSession(turns ...sessionimport.Turn) sessionimport.ProviderSession {
	return sessionimport.ProviderSession{
		Provider: "acp",
		ID:       "acp-1",
		Title:    "Imported",
		CWD:      "/repo",
		Model:    "test-model",
		Turns:    turns,
	}
}

func TestImportSinkCreatesSessionAndRunProvenance(t *testing.T) {
	ctx := context.Background()
	sessions := NewMemoryStore()
	runs := run.NewMemoryStore()
	importedAt := time.Date(2026, 11, 8, 12, 0, 0, 0, time.UTC)
	sink := NewImportSink(sessions, runs, WithImportClock(func() time.Time { return importedAt }))

	source := importedSession(
		sessionimport.Turn{Role: sessionimport.RoleUser, Content: "hello", Timestamp: importedAt},
		sessionimport.Turn{Role: sessionimport.RoleAssistant, Content: "hi", Timestamp: importedAt.Add(time.Second)},
	)
	fingerprint := sessionimport.Fingerprint(source)
	target, err := sink.Persist(ctx, importRecord(source, fingerprint))
	if err != nil {
		t.Fatalf("Persist: %v", err)
	}
	if target.SessionID == "" || target.RunID == "" {
		t.Fatalf("target: got session %q run %q", target.SessionID, target.RunID)
	}

	stored, err := sessions.Get(ctx, "tenant-1", target.SessionID)
	if err != nil {
		t.Fatalf("Get imported session: %v", err)
	}
	if stored.Title != "Imported" {
		t.Errorf("Title: got %q, want Imported", stored.Title)
	}
	if len(stored.Turns) != 2 {
		t.Fatalf("turns: got %d, want 2", len(stored.Turns))
	}
	if stored.Turns[0].Content != "hello" || stored.Turns[1].Content != "hi" {
		t.Errorf("turn content: %+v", stored.Turns)
	}
	if stored.Turns[0].ID == "" || stored.Turns[0].ID == stored.Turns[1].ID {
		t.Errorf("turn ids: got %q and %q", stored.Turns[0].ID, stored.Turns[1].ID)
	}

	provenance, ok := stored.ImportProvenance()
	if !ok {
		t.Fatal("missing import provenance")
	}
	if provenance.Provider != "acp" || provenance.ProviderSessionID != "acp-1" {
		t.Errorf("provenance identity: got %+v", provenance)
	}
	if provenance.Fingerprint != fingerprint {
		t.Errorf("provenance fingerprint: got %q, want %q", provenance.Fingerprint, fingerprint)
	}
	if !provenance.ImportedAt.Equal(importedAt) {
		t.Errorf("provenance time: got %v, want %v", provenance.ImportedAt, importedAt)
	}

	provenanceRun, err := runs.Get(ctx, "tenant-1", target.RunID)
	if err != nil {
		t.Fatalf("Get provenance run: %v", err)
	}
	if provenanceRun.Kind != ImportRunKind {
		t.Errorf("run kind: got %q, want %q", provenanceRun.Kind, ImportRunKind)
	}
	if provenanceRun.Status != run.StatusDone {
		t.Errorf("run status: got %q, want done", provenanceRun.Status)
	}
	var input map[string]any
	if err := json.Unmarshal(provenanceRun.Input, &input); err != nil {
		t.Fatalf("unmarshal run input: %v", err)
	}
	if input["provider"] != "acp" || input["provider_session_id"] != "acp-1" {
		t.Errorf("run input: %+v", input)
	}

	events, err := runs.Events(ctx, "tenant-1", target.RunID, 0)
	if err != nil {
		t.Fatalf("Events: %v", err)
	}
	if len(events) != 1 || events[0].Type != importEventImported {
		t.Fatalf("events: %+v", events)
	}
	var event map[string]any
	if err := json.Unmarshal(events[0].Payload, &event); err != nil {
		t.Fatalf("unmarshal event: %v", err)
	}
	if event["session_id"] != target.SessionID {
		t.Errorf("event session id: %+v", event)
	}
}

func TestImportSinkReplaceUpdatesTurnsInPlace(t *testing.T) {
	ctx := context.Background()
	sessions := NewMemoryStore()
	runs := run.NewMemoryStore()
	sink := NewImportSink(sessions, runs)

	original := importedSession(sessionimport.Turn{Role: sessionimport.RoleUser, Content: "hello"})
	first, err := sink.Persist(ctx, importRecord(original, sessionimport.Fingerprint(original)))
	if err != nil {
		t.Fatalf("first Persist: %v", err)
	}

	changed := importedSession(
		sessionimport.Turn{Role: sessionimport.RoleUser, Content: "hello"},
		sessionimport.Turn{Role: sessionimport.RoleAssistant, Content: "hi"},
		sessionimport.Turn{Role: sessionimport.RoleUser, Content: "more"},
	)
	record := importRecord(changed, sessionimport.Fingerprint(changed))
	record.Replace = true
	record.Existing = &sessionimport.ImportTarget{SessionID: first.SessionID, RunID: first.RunID}
	second, err := sink.Persist(ctx, record)
	if err != nil {
		t.Fatalf("replace Persist: %v", err)
	}
	if second.SessionID != first.SessionID {
		t.Errorf("replace session id: got %q, want %q", second.SessionID, first.SessionID)
	}
	if second.RunID == first.RunID || second.RunID == "" {
		t.Errorf("replace run id: got %q, want a new run", second.RunID)
	}

	stored, err := sessions.Get(ctx, "tenant-1", first.SessionID)
	if err != nil {
		t.Fatalf("Get replaced session: %v", err)
	}
	if len(stored.Turns) != 3 {
		t.Fatalf("turns after replace: got %d, want 3", len(stored.Turns))
	}
	if stored.Turns[2].Content != "more" {
		t.Errorf("last turn: got %q", stored.Turns[2].Content)
	}
	provenance, ok := stored.ImportProvenance()
	if !ok || provenance.Fingerprint != sessionimport.Fingerprint(changed) {
		t.Errorf("provenance after replace: %+v", provenance)
	}

	events, err := runs.Events(ctx, "tenant-1", second.RunID, 0)
	if err != nil {
		t.Fatalf("Events: %v", err)
	}
	if len(events) != 1 || events[0].Type != importEventReplaced {
		t.Fatalf("replace events: %+v", events)
	}
}

func TestImportSinkTenantScoped(t *testing.T) {
	ctx := context.Background()
	sessions := NewMemoryStore()
	runs := run.NewMemoryStore()
	sink := NewImportSink(sessions, runs)
	source := importedSession(sessionimport.Turn{Role: sessionimport.RoleUser, Content: "hello"})
	fingerprint := sessionimport.Fingerprint(source)

	firstRecord := importRecord(source, fingerprint)
	first, err := sink.Persist(ctx, firstRecord)
	if err != nil {
		t.Fatalf("tenant-1 Persist: %v", err)
	}

	secondRecord := importRecord(source, fingerprint)
	secondRecord.TenantID = "tenant-2"
	second, err := sink.Persist(ctx, secondRecord)
	if err != nil {
		t.Fatalf("tenant-2 Persist: %v", err)
	}
	if first.SessionID == second.SessionID {
		t.Errorf("tenants shared session %q", first.SessionID)
	}
	if _, err := sessions.Get(ctx, "tenant-1", second.SessionID); !errors.Is(err, ErrSessionNotFound) {
		t.Errorf("cross-tenant session lookup: got %v, want ErrSessionNotFound", err)
	}
	if _, err := runs.Get(ctx, "tenant-1", second.RunID); !errors.Is(err, run.ErrRunNotFound) {
		t.Errorf("cross-tenant run lookup: got %v, want ErrRunNotFound", err)
	}
}

func TestImportSinkWithoutRunStore(t *testing.T) {
	ctx := context.Background()
	sessions := NewMemoryStore()
	sink := NewImportSink(sessions, nil)
	source := importedSession(sessionimport.Turn{Role: sessionimport.RoleUser, Content: "hello"})

	target, err := sink.Persist(ctx, importRecord(source, sessionimport.Fingerprint(source)))
	if err != nil {
		t.Fatalf("Persist: %v", err)
	}
	if target.RunID != "" {
		t.Errorf("RunID: got %q, want empty", target.RunID)
	}
	if _, err := sessions.Get(ctx, "tenant-1", target.SessionID); err != nil {
		t.Errorf("Get session: %v", err)
	}
}

func TestImportSinkValidation(t *testing.T) {
	ctx := context.Background()
	source := importedSession(sessionimport.Turn{Role: sessionimport.RoleUser, Content: "hello"})
	fingerprint := sessionimport.Fingerprint(source)

	cases := []struct {
		name string
		sink *ImportSink
		rec  sessionimport.ImportRecord
	}{
		{
			name: "nil session store",
			sink: NewImportSink(nil, nil),
			rec:  importRecord(source, fingerprint),
		},
		{
			name: "missing tenant",
			sink: NewImportSink(NewMemoryStore(), nil),
			rec:  sessionimport.ImportRecord{Session: source, Fingerprint: fingerprint},
		},
		{
			name: "missing provider",
			sink: NewImportSink(NewMemoryStore(), nil),
			rec: sessionimport.ImportRecord{
				TenantID:    "tenant-1",
				Session:     sessionimport.ProviderSession{ID: "acp-1"},
				Fingerprint: fingerprint,
			},
		},
		{
			name: "missing fingerprint",
			sink: NewImportSink(NewMemoryStore(), nil),
			rec:  importRecord(source, ""),
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := tc.sink.Persist(ctx, tc.rec); !errors.Is(err, sessionimport.ErrInvalidRequest) {
				t.Fatalf("got %v, want ErrInvalidRequest", err)
			}
		})
	}
}

func TestImportSinkReplaceRequiresReplacer(t *testing.T) {
	ctx := context.Background()
	base := NewMemoryStore()
	sink := NewImportSink(basicStore{base}, nil)
	source := importedSession(sessionimport.Turn{Role: sessionimport.RoleUser, Content: "hello"})
	target, err := sink.Persist(ctx, importRecord(source, sessionimport.Fingerprint(source)))
	if err != nil {
		t.Fatalf("first Persist: %v", err)
	}

	changed := importedSession(sessionimport.Turn{Role: sessionimport.RoleUser, Content: "changed"})
	record := importRecord(changed, sessionimport.Fingerprint(changed))
	record.Replace = true
	record.Existing = &sessionimport.ImportTarget{SessionID: target.SessionID}
	if _, err := sink.Persist(ctx, record); !errors.Is(err, ErrImportReplaceUnsupported) {
		t.Fatalf("got %v, want ErrImportReplaceUnsupported", err)
	}
}

type basicStore struct {
	store Store
}

func (s basicStore) Create(ctx context.Context, organizationID string) (*Session, error) {
	return s.store.Create(ctx, organizationID)
}

func (s basicStore) Get(ctx context.Context, organizationID, sessionID string) (*Session, error) {
	return s.store.Get(ctx, organizationID, sessionID)
}

func (s basicStore) List(ctx context.Context, organizationID string) ([]Session, error) {
	return s.store.List(ctx, organizationID)
}

func (s basicStore) Update(ctx context.Context, organizationID, sessionID string, updates SessionUpdates) (*Session, error) {
	return s.store.Update(ctx, organizationID, sessionID, updates)
}

func (s basicStore) AddTurn(ctx context.Context, organizationID, sessionID string, turn Turn, maxTurns int) error {
	return s.store.AddTurn(ctx, organizationID, sessionID, turn, maxTurns)
}

func (s basicStore) Delete(ctx context.Context, organizationID, sessionID string) error {
	return s.store.Delete(ctx, organizationID, sessionID)
}

func (s basicStore) UpdateStatus(ctx context.Context, organizationID, sessionID string, status Status) error {
	return s.store.UpdateStatus(ctx, organizationID, sessionID, status)
}

func (s basicStore) CleanupExpired(ctx context.Context, maxAge time.Duration) (int, error) {
	return s.store.CleanupExpired(ctx, maxAge)
}
