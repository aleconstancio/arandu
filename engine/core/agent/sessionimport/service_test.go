package sessionimport_test

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"sync"
	"testing"
	"time"

	"github.com/urupedev/arandu/v2/engine/core/agent/sessionimport"
)

type memorySource struct {
	mu       sync.Mutex
	sessions map[string]sessionimport.ProviderSession
	scans    []sessionimport.ScanRequest
	loads    []sessionimport.LoadRequest
}

func newMemorySource() *memorySource {
	return &memorySource{sessions: make(map[string]sessionimport.ProviderSession)}
}

func (s *memorySource) put(session sessionimport.ProviderSession) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.sessions[session.ID] = session
}

func (s *memorySource) Scan(_ context.Context, req sessionimport.ScanRequest) (sessionimport.ScanResult, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.scans = append(s.scans, req)

	result := make([]sessionimport.ProviderSession, 0, len(s.sessions))
	for _, session := range s.sessions {
		if req.Provider != "" && session.Provider != req.Provider {
			continue
		}
		if req.CWD != "" && session.CWD != req.CWD {
			continue
		}
		if !req.Since.IsZero() && session.UpdatedAt.Before(req.Since) {
			continue
		}
		result = append(result, session)
	}
	sort.Slice(result, func(i, j int) bool { return result[i].ID < result[j].ID })
	if req.Limit > 0 && len(result) > req.Limit {
		result = result[:req.Limit]
	}
	return sessionimport.ScanResult{Sessions: result}, nil
}

func (s *memorySource) Load(_ context.Context, req sessionimport.LoadRequest) (sessionimport.ProviderSession, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.loads = append(s.loads, req)

	session, ok := s.sessions[req.SessionID]
	if !ok {
		return sessionimport.ProviderSession{}, fmt.Errorf("%w: %s", sessionimport.ErrSessionNotFound, req.SessionID)
	}
	return session, nil
}

type recordingSink struct {
	mu      sync.Mutex
	records []sessionimport.ImportRecord
	fail    error
}

func (s *recordingSink) Persist(_ context.Context, rec sessionimport.ImportRecord) (sessionimport.ImportTarget, error) {
	if s.fail != nil {
		return sessionimport.ImportTarget{}, s.fail
	}
	s.mu.Lock()
	defer s.mu.Unlock()

	s.records = append(s.records, rec)
	target := sessionimport.ImportTarget{
		SessionID: fmt.Sprintf("sess-%d", len(s.records)),
		RunID:     fmt.Sprintf("run-%d", len(s.records)),
	}
	if rec.Existing != nil {
		target.SessionID = rec.Existing.SessionID
	}
	return target, nil
}

func (s *recordingSink) calls() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return len(s.records)
}

func (s *recordingSink) record(index int) sessionimport.ImportRecord {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.records[index]
}

func baseSession(provider sessionimport.Provider, id string, turns ...sessionimport.Turn) sessionimport.ProviderSession {
	return sessionimport.ProviderSession{
		Provider:  provider,
		ID:        id,
		Title:     "Imported session",
		CWD:       "/work",
		Model:     "test-model",
		CreatedAt: time.Date(2026, 11, 8, 10, 0, 0, 0, time.UTC),
		UpdatedAt: time.Date(2026, 11, 8, 11, 0, 0, 0, time.UTC),
		Turns:     turns,
	}
}

func userTurn(content string) sessionimport.Turn {
	return sessionimport.Turn{Role: sessionimport.RoleUser, Content: content}
}

func assistantTurn(content string) sessionimport.Turn {
	return sessionimport.Turn{Role: sessionimport.RoleAssistant, Content: content}
}

func newImporter(t *testing.T, source sessionimport.Source, sink sessionimport.Sink) *sessionimport.Service {
	t.Helper()
	registry := sessionimport.NewRegistry()
	if source != nil {
		if err := registry.Register("acp", source); err != nil {
			t.Fatalf("register source: %v", err)
		}
	}
	return sessionimport.NewService(registry, sink)
}

func TestServiceImport(t *testing.T) {
	source := newMemorySource()
	source.put(baseSession("acp", "acp-1", userTurn("hello"), assistantTurn("hi")))
	sink := &recordingSink{}
	importer := newImporter(t, source, sink)

	result, err := importer.Import(context.Background(), sessionimport.ImportRequest{
		TenantID:  "tenant-1",
		Provider:  "acp",
		SessionID: "acp-1",
	})
	if err != nil {
		t.Fatalf("Import: %v", err)
	}
	if !result.Created {
		t.Error("Created: got false, want true")
	}
	if result.Replaced {
		t.Error("Replaced: got true, want false")
	}
	if result.Provider != "acp" || result.ProviderSessionID != "acp-1" {
		t.Errorf("identity: got %q/%q", result.Provider, result.ProviderSessionID)
	}
	if result.SessionID == "" || result.RunID == "" {
		t.Errorf("target: got session %q run %q", result.SessionID, result.RunID)
	}
	if result.Fingerprint == "" {
		t.Error("empty fingerprint")
	}

	if sink.calls() != 1 {
		t.Fatalf("sink calls: got %d, want 1", sink.calls())
	}
	record := sink.record(0)
	if record.TenantID != "tenant-1" {
		t.Errorf("record tenant: got %q", record.TenantID)
	}
	if record.Session.Provider != "acp" || record.Session.ID != "acp-1" {
		t.Errorf("record identity: got %q/%q", record.Session.Provider, record.Session.ID)
	}
	if record.Fingerprint != result.Fingerprint {
		t.Errorf("record fingerprint: got %q, want %q", record.Fingerprint, result.Fingerprint)
	}
	if record.Existing != nil {
		t.Error("new import should have no existing target")
	}
	if len(record.Session.Turns) != 2 {
		t.Errorf("record turns: got %d, want 2", len(record.Session.Turns))
	}
}

func TestServiceImportIdempotent(t *testing.T) {
	source := newMemorySource()
	session := baseSession("acp", "acp-1", userTurn("hello"))
	source.put(session)
	sink := &recordingSink{}
	importer := newImporter(t, source, sink)
	req := sessionimport.ImportRequest{TenantID: "tenant-1", Provider: "acp", SessionID: "acp-1"}

	first, err := importer.Import(context.Background(), req)
	if err != nil {
		t.Fatalf("first Import: %v", err)
	}
	second, err := importer.Import(context.Background(), req)
	if err != nil {
		t.Fatalf("second Import: %v", err)
	}

	if second.Created || second.Replaced {
		t.Errorf("replay flags: created=%v replaced=%v, want false/false", second.Created, second.Replaced)
	}
	if second.SessionID != first.SessionID || second.RunID != first.RunID {
		t.Errorf("replay target: got %q/%q, want %q/%q", second.SessionID, second.RunID, first.SessionID, first.RunID)
	}
	if second.Fingerprint != first.Fingerprint {
		t.Errorf("fingerprint changed: got %q, want %q", second.Fingerprint, first.Fingerprint)
	}
	if second.ImportedAt != first.ImportedAt {
		t.Errorf("imported at changed: got %v, want %v", second.ImportedAt, first.ImportedAt)
	}
	if sink.calls() != 1 {
		t.Errorf("sink calls: got %d, want 1", sink.calls())
	}
}

func TestServiceImportConflictAndReplace(t *testing.T) {
	source := newMemorySource()
	original := baseSession("acp", "acp-1", userTurn("hello"))
	source.put(original)
	sink := &recordingSink{}
	importer := newImporter(t, source, sink)
	ctx := context.Background()
	req := sessionimport.ImportRequest{TenantID: "tenant-1", Provider: "acp", SessionID: "acp-1"}

	first, err := importer.Import(ctx, req)
	if err != nil {
		t.Fatalf("first Import: %v", err)
	}

	changed := original
	changed.Turns = append(changed.Turns, assistantTurn("new content"))
	source.put(changed)

	_, err = importer.Import(ctx, req)
	if !errors.Is(err, sessionimport.ErrImportConflict) {
		t.Fatalf("conflicting Import: got %v, want ErrImportConflict", err)
	}
	if sink.calls() != 1 {
		t.Errorf("sink calls after conflict: got %d, want 1", sink.calls())
	}

	replaceReq := req
	replaceReq.Replace = true
	replaced, err := importer.Import(ctx, replaceReq)
	if err != nil {
		t.Fatalf("replace Import: %v", err)
	}
	if replaced.Created {
		t.Error("replace Created: got true, want false")
	}
	if !replaced.Replaced {
		t.Error("replace Replaced: got false, want true")
	}
	if replaced.SessionID != first.SessionID {
		t.Errorf("replace session id: got %q, want %q", replaced.SessionID, first.SessionID)
	}
	if replaced.Fingerprint == first.Fingerprint {
		t.Error("replace fingerprint did not change")
	}
	if sink.calls() != 2 {
		t.Fatalf("sink calls after replace: got %d, want 2", sink.calls())
	}
	if existing := sink.record(1).Existing; existing == nil || existing.SessionID != first.SessionID {
		t.Errorf("replace record Existing: got %+v, want session %q", existing, first.SessionID)
	}

	replay, err := importer.Import(ctx, replaceReq)
	if err != nil {
		t.Fatalf("replace replay: %v", err)
	}
	if replay.Created || replay.Replaced || replay.SessionID != first.SessionID {
		t.Errorf("replace replay: %+v", replay)
	}
	if sink.calls() != 2 {
		t.Errorf("sink calls after replay: got %d, want 2", sink.calls())
	}
}

func TestServiceImportTenantScoped(t *testing.T) {
	source := newMemorySource()
	source.put(baseSession("acp", "acp-1", userTurn("hello")))
	sink := &recordingSink{}
	importer := newImporter(t, source, sink)
	ctx := context.Background()

	first, err := importer.Import(ctx, sessionimport.ImportRequest{
		TenantID: "tenant-a", Provider: "acp", SessionID: "acp-1",
	})
	if err != nil {
		t.Fatalf("tenant-a Import: %v", err)
	}
	second, err := importer.Import(ctx, sessionimport.ImportRequest{
		TenantID: "tenant-b", Provider: "acp", SessionID: "acp-1",
	})
	if err != nil {
		t.Fatalf("tenant-b Import: %v", err)
	}
	if !first.Created || !second.Created {
		t.Errorf("tenant imports: created=%v/%v, want true/true", first.Created, second.Created)
	}
	if first.SessionID == second.SessionID {
		t.Errorf("tenant imports shared session %q", first.SessionID)
	}

	replay, err := importer.Import(ctx, sessionimport.ImportRequest{
		TenantID: "tenant-a", Provider: "acp", SessionID: "acp-1",
	})
	if err != nil {
		t.Fatalf("tenant-a replay: %v", err)
	}
	if replay.Created || replay.SessionID != first.SessionID {
		t.Errorf("tenant-a replay: %+v", replay)
	}
	if sink.calls() != 2 {
		t.Errorf("sink calls: got %d, want 2", sink.calls())
	}
}

func TestServiceImportUnknownProvider(t *testing.T) {
	importer := sessionimport.NewService(sessionimport.NewRegistry(), nil)
	_, err := importer.Import(context.Background(), sessionimport.ImportRequest{
		TenantID: "tenant-1", Provider: "missing", SessionID: "s-1",
	})
	if !errors.Is(err, sessionimport.ErrUnknownProvider) {
		t.Fatalf("got %v, want ErrUnknownProvider", err)
	}
}

func TestServiceImportNoSink(t *testing.T) {
	source := newMemorySource()
	source.put(baseSession("acp", "acp-1", userTurn("hello")))
	importer := newImporter(t, source, nil)

	_, err := importer.Import(context.Background(), sessionimport.ImportRequest{
		TenantID: "tenant-1", Provider: "acp", SessionID: "acp-1",
	})
	if !errors.Is(err, sessionimport.ErrNoSink) {
		t.Fatalf("got %v, want ErrNoSink", err)
	}
}

func TestServiceImportValidation(t *testing.T) {
	source := newMemorySource()
	importer := newImporter(t, source, &recordingSink{})
	ctx := context.Background()

	cases := []sessionimport.ImportRequest{
		{Provider: "acp", SessionID: "acp-1"},
		{TenantID: "tenant-1", SessionID: "acp-1"},
		{TenantID: "tenant-1", Provider: "acp"},
	}
	for _, req := range cases {
		if _, err := importer.Import(ctx, req); !errors.Is(err, sessionimport.ErrInvalidRequest) {
			t.Errorf("%+v: got %v, want ErrInvalidRequest", req, err)
		}
	}
}

func TestServiceRejectsMismatchedSourceIdentity(t *testing.T) {
	source := &mismatchedSource{}
	registry := sessionimport.NewRegistry()
	if err := registry.Register("acp", source); err != nil {
		t.Fatalf("register: %v", err)
	}
	importer := sessionimport.NewService(registry, &recordingSink{})

	_, err := importer.Import(context.Background(), sessionimport.ImportRequest{
		TenantID: "tenant-1", Provider: "acp", SessionID: "acp-1",
	})
	if !errors.Is(err, sessionimport.ErrInvalidSession) {
		t.Fatalf("got %v, want ErrInvalidSession", err)
	}
}

type mismatchedSource struct{}

func (s *mismatchedSource) Scan(context.Context, sessionimport.ScanRequest) (sessionimport.ScanResult, error) {
	return sessionimport.ScanResult{}, nil
}

func (s *mismatchedSource) Load(context.Context, sessionimport.LoadRequest) (sessionimport.ProviderSession, error) {
	return baseSession("acp", "other", userTurn("hello")), nil
}

func TestServiceScan(t *testing.T) {
	acp := newMemorySource()
	acp.put(baseSession("acp", "acp-2", userTurn("two")))
	acp.put(baseSession("acp", "acp-1", userTurn("one")))

	native := newMemorySource()
	native.put(baseSession("native", "native-1", userTurn("native")))

	registry := sessionimport.NewRegistry()
	if err := registry.Register("native", native); err != nil {
		t.Fatalf("register native: %v", err)
	}
	if err := registry.Register("acp", acp); err != nil {
		t.Fatalf("register acp: %v", err)
	}
	importer := sessionimport.NewService(registry, nil)
	ctx := context.Background()

	all, err := importer.Scan(ctx, sessionimport.ScanRequest{})
	if err != nil {
		t.Fatalf("Scan all: %v", err)
	}
	if len(all.Sessions) != 3 {
		t.Fatalf("Scan all: got %d sessions, want 3", len(all.Sessions))
	}
	want := []string{"acp/acp-1", "acp/acp-2", "native/native-1"}
	for i, session := range all.Sessions {
		got := string(session.Provider) + "/" + session.ID
		if got != want[i] {
			t.Errorf("session %d: got %q, want %q", i, got, want[i])
		}
	}

	only, err := importer.Scan(ctx, sessionimport.ScanRequest{Provider: "native"})
	if err != nil {
		t.Fatalf("Scan provider: %v", err)
	}
	if len(only.Sessions) != 1 || only.Sessions[0].Provider != "native" {
		t.Errorf("Scan provider: %+v", only.Sessions)
	}

	limited, err := importer.Scan(ctx, sessionimport.ScanRequest{Limit: 1})
	if err != nil {
		t.Fatalf("Scan limit: %v", err)
	}
	if len(limited.Sessions) != 1 || limited.Sessions[0].ID != "acp-1" {
		t.Errorf("Scan limit: %+v", limited.Sessions)
	}

	if _, err := importer.Scan(ctx, sessionimport.ScanRequest{Provider: "missing"}); !errors.Is(err, sessionimport.ErrUnknownProvider) {
		t.Errorf("Scan unknown provider: got %v, want ErrUnknownProvider", err)
	}
	if _, err := importer.Scan(ctx, sessionimport.ScanRequest{Limit: -1}); !errors.Is(err, sessionimport.ErrInvalidRequest) {
		t.Errorf("Scan negative limit: got %v, want ErrInvalidRequest", err)
	}
}

func TestServiceImportRecordsPartialSinkSuccess(t *testing.T) {
	source := newMemorySource()
	source.put(baseSession("acp", "acp-1", userTurn("hello")))
	sink := &partialSink{
		target: sessionimport.ImportTarget{SessionID: "sess-1", RunID: "run-1"},
		err:    errors.New("provenance run failed"),
	}
	importer := newImporter(t, source, sink)
	req := sessionimport.ImportRequest{TenantID: "tenant-1", Provider: "acp", SessionID: "acp-1"}

	if _, err := importer.Import(context.Background(), req); !errors.Is(err, sink.err) {
		t.Fatalf("first Import: got %v, want %v", err, sink.err)
	}
	result, err := importer.Import(context.Background(), req)
	if err != nil {
		t.Fatalf("retry Import: %v", err)
	}
	if result.Created || result.SessionID != "sess-1" || result.RunID != "run-1" {
		t.Errorf("retry result: %+v", result)
	}
	if sink.calls != 1 {
		t.Errorf("sink calls: got %d, want 1", sink.calls)
	}
}

type partialSink struct {
	calls  int
	target sessionimport.ImportTarget
	err    error
}

func (s *partialSink) Persist(context.Context, sessionimport.ImportRecord) (sessionimport.ImportTarget, error) {
	s.calls++
	return s.target, s.err
}

func TestServiceScanPropagatesSourceError(t *testing.T) {
	source := &failingSource{err: errors.New("boom")}
	registry := sessionimport.NewRegistry()
	if err := registry.Register("acp", source); err != nil {
		t.Fatalf("register: %v", err)
	}
	importer := sessionimport.NewService(registry, nil)

	if _, err := importer.Scan(context.Background(), sessionimport.ScanRequest{}); !errors.Is(err, source.err) {
		t.Fatalf("got %v, want source error", err)
	}
}

type failingSource struct {
	err error
}

func (s *failingSource) Scan(context.Context, sessionimport.ScanRequest) (sessionimport.ScanResult, error) {
	return sessionimport.ScanResult{}, s.err
}

func (s *failingSource) Load(context.Context, sessionimport.LoadRequest) (sessionimport.ProviderSession, error) {
	return sessionimport.ProviderSession{}, s.err
}

func TestFingerprint(t *testing.T) {
	session := baseSession("acp", "acp-1", userTurn("hello"))
	first := sessionimport.Fingerprint(session)

	reorderedTimezone := session
	reorderedTimezone.CreatedAt = session.CreatedAt.In(time.FixedZone("offset", -3*60*60))
	if got := sessionimport.Fingerprint(reorderedTimezone); got != first {
		t.Errorf("timezone changed fingerprint: got %q, want %q", got, first)
	}

	changed := session
	changed.Turns = []sessionimport.Turn{userTurn("different")}
	if got := sessionimport.Fingerprint(changed); got == first {
		t.Error("content change did not change fingerprint")
	}

	titleChange := session
	titleChange.Title = "Other"
	if got := sessionimport.Fingerprint(titleChange); got == first {
		t.Error("title change did not change fingerprint")
	}
}

func TestRegistryDuplicateProvider(t *testing.T) {
	registry := sessionimport.NewRegistry()
	source := newMemorySource()
	if err := registry.Register("acp", source); err != nil {
		t.Fatalf("register: %v", err)
	}
	if err := registry.Register("acp", source); !errors.Is(err, sessionimport.ErrDuplicateProvider) {
		t.Fatalf("got %v, want ErrDuplicateProvider", err)
	}
	if err := registry.Register("", source); !errors.Is(err, sessionimport.ErrInvalidRequest) {
		t.Fatalf("got %v, want ErrInvalidRequest", err)
	}
	if err := registry.Register("other", nil); !errors.Is(err, sessionimport.ErrInvalidRequest) {
		t.Fatalf("got %v, want ErrInvalidRequest", err)
	}
}
