package sessionimport

import (
	"context"
	"sync"
	"time"
)

// ImportTarget is the Arandu session and provenance run that received an
// import. RunID may be empty when the sink does not record run provenance.
type ImportTarget struct {
	SessionID string `json:"session_id"`
	RunID     string `json:"run_id,omitempty"`
}

// ImportRecord is the provider-neutral payload handed to a Sink. Existing is
// set only for an explicit replace of an earlier import.
type ImportRecord struct {
	TenantID    string
	Session     ProviderSession
	Fingerprint string
	Existing    *ImportTarget
	Replace     bool
}

// Sink persists an imported provider session into Arandu session/run
// provenance. Implementations must not copy provider-private payloads into
// orchestration state; only the neutral session fields are available here.
type Sink interface {
	Persist(ctx context.Context, rec ImportRecord) (ImportTarget, error)
}

// Ref identifies an imported provider session inside a tenant.
type Ref struct {
	Provider  Provider `json:"provider"`
	SessionID string   `json:"session_id"`
}

// Entry is the durable import record keyed by tenant, provider and provider
// session ID.
type Entry struct {
	TenantID          string    `json:"tenant_id"`
	Provider          Provider  `json:"provider"`
	ProviderSessionID string    `json:"provider_session_id"`
	Fingerprint       string    `json:"fingerprint"`
	SessionID         string    `json:"session_id"`
	RunID             string    `json:"run_id,omitempty"`
	ImportedAt        time.Time `json:"imported_at"`
}

// Ref returns the provider identity of the entry.
func (e Entry) Ref() Ref {
	return Ref{Provider: e.Provider, SessionID: e.ProviderSessionID}
}

// Ledger stores import records. Lookups are scoped by tenant so the same
// provider session may be imported independently by different tenants.
type Ledger interface {
	Lookup(ctx context.Context, tenantID string, ref Ref) (Entry, bool, error)
	Save(ctx context.Context, entry Entry) error
}

// MemoryLedger is an in-process Ledger safe for concurrent use.
type MemoryLedger struct {
	mu      sync.RWMutex
	entries map[string]Entry
}

// NewMemoryLedger creates an empty ledger.
func NewMemoryLedger() *MemoryLedger {
	return &MemoryLedger{entries: make(map[string]Entry)}
}

// Lookup implements Ledger.
func (l *MemoryLedger) Lookup(_ context.Context, tenantID string, ref Ref) (Entry, bool, error) {
	l.mu.RLock()
	defer l.mu.RUnlock()

	entry, ok := l.entries[ledgerKey(tenantID, ref)]
	return entry, ok, nil
}

// Save implements Ledger.
func (l *MemoryLedger) Save(_ context.Context, entry Entry) error {
	entry.ImportedAt = entry.ImportedAt.UTC()

	l.mu.Lock()
	defer l.mu.Unlock()

	l.entries[ledgerKey(entry.TenantID, entry.Ref())] = entry
	return nil
}

func ledgerKey(tenantID string, ref Ref) string {
	return tenantID + "\x00" + string(ref.Provider) + "\x00" + ref.SessionID
}

var _ Ledger = (*MemoryLedger)(nil)
