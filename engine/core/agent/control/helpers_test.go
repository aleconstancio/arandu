package control_test

import (
	"context"
	"encoding/json"
	"sync"
	"testing"
	"time"

	"github.com/urupedev/arandu/v2/behavior/run"
	"github.com/urupedev/arandu/v2/engine/core/agent/control"
)

const (
	tenantA = "tenant-a"
	tenantB = "tenant-b"
)

type auditLog struct {
	mu     sync.Mutex
	events []control.AuditEvent
	err    error
}

func (l *auditLog) Record(_ context.Context, event *control.AuditEvent) error {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.err != nil {
		return l.err
	}
	l.events = append(l.events, *event)
	return nil
}

func (l *auditLog) snapshot() []control.AuditEvent {
	l.mu.Lock()
	defer l.mu.Unlock()
	return append([]control.AuditEvent(nil), l.events...)
}

func (l *auditLog) setError(err error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.err = err
}

type usageCall struct {
	tenantID string
	runID    string
}

type fakeUsage struct {
	mu    sync.Mutex
	usage control.Usage
	err   error
	calls []usageCall
}

func (f *fakeUsage) Usage(_ context.Context, tenantID, runID string) (control.Usage, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.calls = append(f.calls, usageCall{tenantID: tenantID, runID: runID})
	if f.err != nil {
		return control.Usage{}, f.err
	}
	result := f.usage
	if result.TenantID == "" {
		result.TenantID = tenantID
	}
	if result.RunID == "" {
		result.RunID = runID
	}
	return result, nil
}

func (f *fakeUsage) callCount() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return len(f.calls)
}

type knowledgeCall struct {
	tenantID string
	query    control.KnowledgeQuery
}

type fakeKnowledge struct {
	mu      sync.Mutex
	entries map[string][]control.KnowledgeEntry
	err     error
	calls   []knowledgeCall
}

func (f *fakeKnowledge) ReadProjectKnowledge(
	_ context.Context,
	tenantID string,
	query control.KnowledgeQuery,
) ([]control.KnowledgeEntry, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.calls = append(f.calls, knowledgeCall{tenantID: tenantID, query: query})
	if f.err != nil {
		return nil, f.err
	}
	return append([]control.KnowledgeEntry(nil), f.entries[tenantID]...), nil
}

func (f *fakeKnowledge) lastCall() (knowledgeCall, bool) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if len(f.calls) == 0 {
		return knowledgeCall{}, false
	}
	return f.calls[len(f.calls)-1], true
}

type harness struct {
	service   *control.Service
	store     *run.MemoryStore
	routines  *control.MemoryRoutines
	usage     *fakeUsage
	knowledge *fakeKnowledge
	audits    *auditLog
}

func newHarness(t *testing.T, extra ...control.Option) *harness {
	t.Helper()

	store := run.NewMemoryStore()
	routines := control.NewMemoryRoutines()
	usage := &fakeUsage{usage: control.Usage{
		TotalTokens:   1200,
		ContextTokens: 900,
		ContextLimit:  8000,
		Layers: []control.ContextLayer{
			{Name: "history", Tokens: 600, Source: "messages"},
			{Name: "knowledge", Tokens: 300, Source: "project"},
		},
	}}
	knowledge := &fakeKnowledge{entries: map[string][]control.KnowledgeEntry{
		tenantA: {{
			TenantID:  tenantA,
			ID:        "kn-a",
			ProjectID: "project-a",
			Title:     "Alpha",
			Body:      "alpha body",
		}},
		tenantB: {{
			TenantID:  tenantB,
			ID:        "kn-b",
			ProjectID: "project-b",
			Title:     "Beta",
			Body:      "beta body",
		}},
	}}
	audits := &auditLog{}

	opts := make([]control.Option, 0, 6+len(extra))
	opts = append(opts,
		control.WithRunKinds("agent", "research"),
		control.WithAuthorizer(control.AuthorizerFunc(func(context.Context, *control.AuthorizationRequest) error {
			return nil
		})),
		control.WithAuditor(audits),
		control.WithRoutineScheduler(routines),
		control.WithUsageReader(usage),
		control.WithKnowledgeReader(knowledge),
	)
	opts = append(opts, extra...)

	return &harness{
		service:   control.NewService(store, opts...),
		store:     store,
		routines:  routines,
		usage:     usage,
		knowledge: knowledge,
		audits:    audits,
	}
}

func jsonInput(t *testing.T, value any) json.RawMessage {
	t.Helper()
	raw, err := json.Marshal(value)
	if err != nil {
		t.Fatalf("marshal input: %v", err)
	}
	return raw
}

func ctxFor(tenantID string) context.Context {
	return control.WithTenant(context.Background(), tenantID)
}

func callOK[T any](t *testing.T, service *control.Service, tenantID, name string, input any) T {
	t.Helper()
	result, err := service.Call(ctxFor(tenantID), name, jsonInput(t, input))
	if err != nil {
		t.Fatalf("%s: unexpected error: %v", name, err)
	}
	typed, ok := result.(T)
	if !ok {
		t.Fatalf("%s: unexpected result type %T", name, result)
	}
	return typed
}

func callErr(t *testing.T, service *control.Service, tenantID, name string, input any) error {
	t.Helper()
	_, err := service.Call(ctxFor(tenantID), name, jsonInput(t, input))
	if err == nil {
		t.Fatalf("%s: expected error", name)
	}
	return err
}

func auditOutcomes(events []control.AuditEvent, action control.Action) []control.AuditOutcome {
	outcomes := make([]control.AuditOutcome, 0, len(events))
	for _, event := range events {
		if event.Action == action {
			outcomes = append(outcomes, event.Outcome)
		}
	}
	return outcomes
}

func fixedClock(now time.Time) func() time.Time {
	return func() time.Time { return now }
}
