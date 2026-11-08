package acp

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/urupedev/arandu/v2/engine/core/agent/sessionimport"
)

func TestArchiveMapsSessionPromptAndEvents(t *testing.T) {
	archive := NewArchive("acp-work")
	created := time.Date(2026, 11, 8, 12, 0, 0, 0, time.UTC)
	session := Session{
		ID:        "acp-42",
		CWD:       "/repo",
		Model:     "test-model",
		CreatedAt: created.UnixMilli(),
	}
	if err := archive.RecordSession(session); err != nil {
		t.Fatalf("RecordSession: %v", err)
	}
	if err := archive.RecordPrompt("acp-42", "fix the bug"); err != nil {
		t.Fatalf("RecordPrompt: %v", err)
	}
	if err := archive.RecordEvent("acp-42", Event{Type: "response", Payload: "done"}); err != nil {
		t.Fatalf("RecordEvent response: %v", err)
	}
	if err := archive.RecordEvent("acp-42", Event{
		Type:    "tool",
		Payload: map[string]any{"name": "go test"},
	}); err != nil {
		t.Fatalf("RecordEvent tool: %v", err)
	}
	if err := archive.RecordEvent("acp-42", Event{Type: "error", Payload: "boom"}); err != nil {
		t.Fatalf("RecordEvent error: %v", err)
	}

	loaded, err := archive.Load(context.Background(), sessionimport.LoadRequest{
		Provider:  "acp-work",
		SessionID: "acp-42",
	})
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if loaded.Provider != "acp-work" {
		t.Errorf("Provider: got %q, want acp-work", loaded.Provider)
	}
	if loaded.ID != "acp-42" {
		t.Errorf("ID: got %q, want acp-42", loaded.ID)
	}
	if loaded.CWD != "/repo" || loaded.Model != "test-model" {
		t.Errorf("metadata: got cwd %q model %q", loaded.CWD, loaded.Model)
	}
	if !loaded.CreatedAt.Equal(created) {
		t.Errorf("CreatedAt: got %v, want %v", loaded.CreatedAt, created)
	}
	if len(loaded.Turns) != 4 {
		t.Fatalf("turns: got %d, want 4", len(loaded.Turns))
	}

	wantRoles := []sessionimport.Role{
		sessionimport.RoleUser,
		sessionimport.RoleAssistant,
		sessionimport.RoleTool,
		sessionimport.RoleSystem,
	}
	wantContent := []string{"fix the bug", "done", `{"name":"go test"}`, "boom"}
	for i, turn := range loaded.Turns {
		if turn.Role != wantRoles[i] {
			t.Errorf("turn %d role: got %q, want %q", i, turn.Role, wantRoles[i])
		}
		if turn.Content != wantContent[i] {
			t.Errorf("turn %d content: got %q, want %q", i, turn.Content, wantContent[i])
		}
		if turn.Timestamp.IsZero() {
			t.Errorf("turn %d has zero timestamp", i)
		}
	}
	if loaded.Turns[0].Metadata != nil {
		t.Errorf("prompt metadata: got %+v, want nil", loaded.Turns[0].Metadata)
	}
	if loaded.Turns[1].Metadata["acp.event"] != "response" {
		t.Errorf("response metadata: got %+v", loaded.Turns[1].Metadata)
	}
	if loaded.Turns[2].Metadata["acp.event"] != "tool" {
		t.Errorf("tool metadata: got %+v", loaded.Turns[2].Metadata)
	}

	loaded.Turns[0].Content = "mutated"
	loaded.Turns[1].Metadata["acp.event"] = "mutated"
	again, err := archive.Load(context.Background(), sessionimport.LoadRequest{SessionID: "acp-42"})
	if err != nil {
		t.Fatalf("second Load: %v", err)
	}
	if again.Turns[0].Content != "fix the bug" {
		t.Errorf("archive content leaked: got %q", again.Turns[0].Content)
	}
	if again.Turns[1].Metadata["acp.event"] != "response" {
		t.Errorf("archive metadata leaked: got %+v", again.Turns[1].Metadata)
	}
}

func TestArchiveScanFiltersAndOrder(t *testing.T) {
	archive := NewArchive("")
	old := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	current := time.Date(2026, 6, 1, 0, 0, 0, 0, time.UTC)

	for _, item := range []struct {
		id      string
		cwd     string
		created time.Time
	}{
		{"acp-b", "/one", current},
		{"acp-a", "/one", old},
		{"acp-c", "/two", current},
	} {
		if err := archive.RecordSession(Session{
			ID:        item.id,
			CWD:       item.cwd,
			CreatedAt: item.created.UnixMilli(),
		}); err != nil {
			t.Fatalf("RecordSession %s: %v", item.id, err)
		}
	}

	all, err := archive.Scan(context.Background(), sessionimport.ScanRequest{})
	if err != nil {
		t.Fatalf("Scan all: %v", err)
	}
	if len(all.Sessions) != 3 {
		t.Fatalf("Scan all: got %d, want 3", len(all.Sessions))
	}
	if all.Sessions[0].ID != "acp-a" || all.Sessions[1].ID != "acp-b" || all.Sessions[2].ID != "acp-c" {
		t.Errorf("Scan order: got %q, %q, %q", all.Sessions[0].ID, all.Sessions[1].ID, all.Sessions[2].ID)
	}
	if all.Sessions[0].Provider != DefaultImportProvider {
		t.Errorf("default provider: got %q", all.Sessions[0].Provider)
	}

	byCWD, err := archive.Scan(context.Background(), sessionimport.ScanRequest{CWD: "/one"})
	if err != nil {
		t.Fatalf("Scan CWD: %v", err)
	}
	if len(byCWD.Sessions) != 2 {
		t.Errorf("Scan CWD: got %d, want 2", len(byCWD.Sessions))
	}

	recent, err := archive.Scan(context.Background(), sessionimport.ScanRequest{
		Since: time.Date(2026, 3, 1, 0, 0, 0, 0, time.UTC),
	})
	if err != nil {
		t.Fatalf("Scan Since: %v", err)
	}
	if len(recent.Sessions) != 2 {
		t.Errorf("Scan Since: got %d, want 2", len(recent.Sessions))
	}

	limited, err := archive.Scan(context.Background(), sessionimport.ScanRequest{Limit: 1})
	if err != nil {
		t.Fatalf("Scan Limit: %v", err)
	}
	if len(limited.Sessions) != 1 || limited.Sessions[0].ID != "acp-a" {
		t.Errorf("Scan Limit: %+v", limited.Sessions)
	}

	otherProvider, err := archive.Scan(context.Background(), sessionimport.ScanRequest{Provider: "native"})
	if err != nil {
		t.Fatalf("Scan other provider: %v", err)
	}
	if len(otherProvider.Sessions) != 0 {
		t.Errorf("Scan other provider: got %d sessions", len(otherProvider.Sessions))
	}

	if _, err := archive.Scan(context.Background(), sessionimport.ScanRequest{Limit: -1}); !errors.Is(err, sessionimport.ErrInvalidRequest) {
		t.Errorf("Scan negative limit: got %v, want ErrInvalidRequest", err)
	}
}

func TestArchiveUnknownSession(t *testing.T) {
	archive := NewArchive("")
	ctx := context.Background()

	if _, err := archive.Load(ctx, sessionimport.LoadRequest{SessionID: "missing"}); !errors.Is(err, sessionimport.ErrSessionNotFound) {
		t.Errorf("Load missing: got %v, want ErrSessionNotFound", err)
	}
	if _, err := archive.Load(ctx, sessionimport.LoadRequest{Provider: "other", SessionID: "missing"}); !errors.Is(err, sessionimport.ErrUnknownProvider) {
		t.Errorf("Load other provider: got %v, want ErrUnknownProvider", err)
	}
	if err := archive.RecordPrompt("missing", "hello"); !errors.Is(err, sessionimport.ErrSessionNotFound) {
		t.Errorf("RecordPrompt missing: got %v, want ErrSessionNotFound", err)
	}
	if err := archive.RecordSession(Session{}); !errors.Is(err, sessionimport.ErrInvalidSession) {
		t.Errorf("RecordSession empty id: got %v, want ErrInvalidSession", err)
	}
	if err := archive.RecordTurn("missing", sessionimport.Turn{Role: "bad"}); !errors.Is(err, sessionimport.ErrInvalidSession) {
		t.Errorf("RecordTurn bad role: got %v, want ErrInvalidSession", err)
	}
}

func TestArchiveImportsThroughSessionImporter(t *testing.T) {
	archive := NewArchive("acp-local")
	if err := archive.RecordSession(Session{ID: "acp-99", CWD: "/work"}); err != nil {
		t.Fatalf("RecordSession: %v", err)
	}
	if err := archive.RecordPrompt("acp-99", "hello"); err != nil {
		t.Fatalf("RecordPrompt: %v", err)
	}
	if err := archive.RecordEvent("acp-99", Event{Type: "response", Payload: "hi"}); err != nil {
		t.Fatalf("RecordEvent: %v", err)
	}

	registry := sessionimport.NewRegistry()
	if err := registry.Register("acp-local", archive); err != nil {
		t.Fatalf("register: %v", err)
	}
	sink := &captureSink{}
	importer := sessionimport.NewService(registry, sink)
	ctx := context.Background()

	scan, err := importer.Scan(ctx, sessionimport.ScanRequest{Provider: "acp-local"})
	if err != nil {
		t.Fatalf("Scan: %v", err)
	}
	if len(scan.Sessions) != 1 || scan.Sessions[0].ID != "acp-99" {
		t.Fatalf("Scan: %+v", scan.Sessions)
	}

	result, err := importer.Import(ctx, sessionimport.ImportRequest{
		TenantID: "tenant-1", Provider: "acp-local", SessionID: "acp-99",
	})
	if err != nil {
		t.Fatalf("Import: %v", err)
	}
	if result.ProviderSessionID != "acp-99" || !result.Created {
		t.Errorf("result: %+v", result)
	}
	if sink.record.Session.Provider != "acp-local" || sink.record.Session.ID != "acp-99" {
		t.Errorf("sink identity: %+v", sink.record.Session)
	}
	if len(sink.record.Session.Turns) != 2 {
		t.Errorf("sink turns: got %d, want 2", len(sink.record.Session.Turns))
	}
}

type captureSink struct {
	record sessionimport.ImportRecord
}

func (s *captureSink) Persist(_ context.Context, rec sessionimport.ImportRecord) (sessionimport.ImportTarget, error) {
	s.record = rec
	return sessionimport.ImportTarget{SessionID: "sess-1", RunID: "run-1"}, nil
}

func TestRecordingServiceRecordsLiveACP(t *testing.T) {
	service := NewService(func(ctx context.Context, msg *Message) *Message {
		return &Message{JSONRPC: "2.0", ID: msg.ID, Result: "ok"}
	})
	archive := NewArchive("")
	recording := NewRecordingService(service, archive)
	ctx := context.Background()

	session, err := recording.NewSession(ctx, "/tmp/project")
	if err != nil {
		t.Fatalf("NewSession: %v", err)
	}
	events, err := recording.Prompt(ctx, session.ID, "hello")
	if err != nil {
		t.Fatalf("Prompt: %v", err)
	}
	count := 0
	for event := range events {
		if event.Type != "response" {
			t.Errorf("event type: got %q, want response", event.Type)
		}
		count++
	}
	if count != 1 {
		t.Fatalf("events: got %d, want 1", count)
	}

	loaded, err := archive.Load(ctx, sessionimport.LoadRequest{SessionID: session.ID})
	if err != nil {
		t.Fatalf("Load recorded session: %v", err)
	}
	if loaded.ID != session.ID {
		t.Errorf("session id: got %q, want %q", loaded.ID, session.ID)
	}
	if loaded.CWD != "/tmp/project" {
		t.Errorf("cwd: got %q", loaded.CWD)
	}
	if len(loaded.Turns) != 2 {
		t.Fatalf("turns: got %d, want 2", len(loaded.Turns))
	}
	if loaded.Turns[0].Role != sessionimport.RoleUser || loaded.Turns[0].Content != "hello" {
		t.Errorf("prompt turn: %+v", loaded.Turns[0])
	}
	if loaded.Turns[1].Role != sessionimport.RoleAssistant || loaded.Turns[1].Content != "ok" {
		t.Errorf("response turn: %+v", loaded.Turns[1])
	}
}

func TestRecordingServiceCapturesPreExistingSession(t *testing.T) {
	service := NewService(func(ctx context.Context, msg *Message) *Message {
		return &Message{JSONRPC: "2.0", ID: msg.ID, Result: "ok"}
	})
	ctx := context.Background()
	preExisting, err := service.NewSession(ctx, "/tmp")
	if err != nil {
		t.Fatalf("NewSession: %v", err)
	}

	archive := NewArchive("")
	recording := NewRecordingService(service, archive)
	events, err := recording.Prompt(ctx, preExisting.ID, "hello")
	if err != nil {
		t.Fatalf("Prompt: %v", err)
	}
	for range events {
	}

	loaded, err := archive.Load(ctx, sessionimport.LoadRequest{SessionID: preExisting.ID})
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if len(loaded.Turns) != 2 {
		t.Errorf("turns: got %d, want 2", len(loaded.Turns))
	}
}
