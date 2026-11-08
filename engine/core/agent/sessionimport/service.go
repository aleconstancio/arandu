package sessionimport

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"sync"
	"time"
)

// Service implements Importer over a source registry, a persistence sink and a
// tenant-scoped import ledger.
//
// Imports are serialized inside one Service instance. External multi-process
// coordination, when needed, belongs to a durable Ledger implementation.
type Service struct {
	registry *Registry
	sink     Sink
	ledger   Ledger
	now      func() time.Time
	mu       sync.Mutex
}

// Option configures a Service.
type Option func(*Service)

// WithLedger injects import bookkeeping. The default is an in-memory ledger.
func WithLedger(ledger Ledger) Option {
	return func(s *Service) {
		if ledger != nil {
			s.ledger = ledger
		}
	}
}

// WithClock injects the time source used for import timestamps.
func WithClock(now func() time.Time) Option {
	return func(s *Service) {
		if now != nil {
			s.now = now
		}
	}
}

// NewService creates an importer. A nil registry behaves as an empty registry;
// imports then fail with ErrUnknownProvider. A nil sink makes Scan usable but
// Import fail with ErrNoSink.
func NewService(registry *Registry, sink Sink, opts ...Option) *Service {
	if registry == nil {
		registry = NewRegistry()
	}
	service := &Service{
		registry: registry,
		sink:     sink,
		ledger:   NewMemoryLedger(),
		now:      time.Now,
	}
	for _, opt := range opts {
		opt(service)
	}
	if service.ledger == nil {
		service.ledger = NewMemoryLedger()
	}
	if service.now == nil {
		service.now = time.Now
	}
	return service
}

// Scan implements Importer. With an empty Provider it scans every registered
// source and returns sessions sorted by provider and provider session ID.
func (s *Service) Scan(ctx context.Context, req ScanRequest) (ScanResult, error) {
	if req.Limit < 0 {
		return ScanResult{}, fmt.Errorf("%w: negative limit", ErrInvalidRequest)
	}

	var providers []Provider
	if req.Provider != "" {
		providers = []Provider{req.Provider}
	} else {
		providers = s.registry.Providers()
	}

	sessions := make([]ProviderSession, 0)
	for _, provider := range providers {
		source, err := s.registry.Source(provider)
		if err != nil {
			return ScanResult{}, err
		}

		sourceReq := req
		sourceReq.Provider = provider
		if req.Provider == "" {
			// Apply the limit once, after merging every source.
			sourceReq.Limit = 0
		}

		result, err := source.Scan(ctx, sourceReq)
		if err != nil {
			return ScanResult{}, fmt.Errorf("scan provider %q: %w", provider, err)
		}
		for _, session := range result.Sessions {
			session.Provider = providerOrRegistered(session.Provider, provider)
			if err := validateSession(session, provider); err != nil {
				return ScanResult{}, err
			}
			sessions = append(sessions, cloneSession(session))
		}
	}

	slices.SortFunc(sessions, func(a, b ProviderSession) int {
		if a.Provider != b.Provider {
			return compareStrings(string(a.Provider), string(b.Provider))
		}
		return compareStrings(a.ID, b.ID)
	})

	if req.Limit > 0 && len(sessions) > req.Limit {
		sessions = sessions[:req.Limit]
	}
	return ScanResult{Sessions: sessions}, nil
}

// Import implements Importer.
func (s *Service) Import(ctx context.Context, req ImportRequest) (ImportResult, error) {
	if req.TenantID == "" {
		return ImportResult{}, fmt.Errorf("%w: tenant id is required", ErrInvalidRequest)
	}
	if req.Provider == "" {
		return ImportResult{}, fmt.Errorf("%w: provider is required", ErrInvalidRequest)
	}
	if req.SessionID == "" {
		return ImportResult{}, fmt.Errorf("%w: provider session id is required", ErrInvalidRequest)
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	session, err := s.load(ctx, req.TenantID, req.Provider, req.SessionID)
	if err != nil {
		return ImportResult{}, err
	}
	if s.sink == nil {
		return ImportResult{}, ErrNoSink
	}
	fingerprint := Fingerprint(session)
	ref := Ref{Provider: req.Provider, SessionID: req.SessionID}

	entry, found, err := s.ledger.Lookup(ctx, req.TenantID, ref)
	if err != nil {
		return ImportResult{}, fmt.Errorf("lookup import record: %w", err)
	}

	if found && entry.Fingerprint == fingerprint {
		return ImportResult{
			Provider:          req.Provider,
			ProviderSessionID: req.SessionID,
			SessionID:         entry.SessionID,
			RunID:             entry.RunID,
			Fingerprint:       fingerprint,
			ImportedAt:        entry.ImportedAt,
		}, nil
	}

	if found && !req.Replace {
		return ImportResult{}, fmt.Errorf(
			"%w: %s/%s changed since import (pass replace to accept)",
			ErrImportConflict, req.Provider, req.SessionID,
		)
	}

	record := ImportRecord{
		TenantID:    req.TenantID,
		Session:     session,
		Fingerprint: fingerprint,
		Replace:     found && req.Replace,
	}
	if found {
		record.Existing = &ImportTarget{SessionID: entry.SessionID, RunID: entry.RunID}
	}

	target, err := s.sink.Persist(ctx, record)
	if err != nil {
		importErr := fmt.Errorf("persist %s/%s: %w", req.Provider, req.SessionID, err)
		if target.SessionID == "" {
			return ImportResult{}, importErr
		}
		// The sink persisted the session but failed a later step. Record the
		// successful side effect so a retry stays idempotent.
		entry = Entry{
			TenantID:          req.TenantID,
			Provider:          req.Provider,
			ProviderSessionID: req.SessionID,
			Fingerprint:       fingerprint,
			SessionID:         target.SessionID,
			RunID:             target.RunID,
			ImportedAt:        s.now().UTC(),
		}
		if saveErr := s.ledger.Save(ctx, entry); saveErr != nil {
			return ImportResult{}, errors.Join(
				importErr,
				fmt.Errorf("save import record: %w", saveErr),
			)
		}
		return ImportResult{}, importErr
	}

	now := s.now().UTC()
	entry = Entry{
		TenantID:          req.TenantID,
		Provider:          req.Provider,
		ProviderSessionID: req.SessionID,
		Fingerprint:       fingerprint,
		SessionID:         target.SessionID,
		RunID:             target.RunID,
		ImportedAt:        now,
	}
	if err := s.ledger.Save(ctx, entry); err != nil {
		return ImportResult{}, fmt.Errorf("save import record: %w", err)
	}

	return ImportResult{
		Provider:          req.Provider,
		ProviderSessionID: req.SessionID,
		SessionID:         target.SessionID,
		RunID:             target.RunID,
		Fingerprint:       fingerprint,
		Created:           !found,
		Replaced:          found && req.Replace,
		ImportedAt:        now,
	}, nil
}

func (s *Service) load(ctx context.Context, tenantID string, provider Provider, sessionID string) (ProviderSession, error) {
	source, err := s.registry.Source(provider)
	if err != nil {
		return ProviderSession{}, err
	}

	session, err := source.Load(ctx, LoadRequest{
		TenantID:  tenantID,
		Provider:  provider,
		SessionID: sessionID,
	})
	if err != nil {
		return ProviderSession{}, fmt.Errorf("load provider session %q: %w", sessionID, err)
	}
	session.Provider = providerOrRegistered(session.Provider, provider)
	if err := validateSession(session, provider); err != nil {
		return ProviderSession{}, err
	}
	if session.ID != sessionID {
		return ProviderSession{}, fmt.Errorf(
			"%w: source returned session %q for %q",
			ErrInvalidSession, session.ID, sessionID,
		)
	}
	return cloneSession(session), nil
}

func validateSession(session ProviderSession, provider Provider) error {
	if session.Provider == "" {
		return fmt.Errorf("%w: empty provider", ErrInvalidSession)
	}
	if session.Provider != provider {
		return fmt.Errorf(
			"%w: session provider %q does not match source %q",
			ErrInvalidSession, session.Provider, provider,
		)
	}
	if session.ID == "" {
		return fmt.Errorf("%w: empty provider session id", ErrInvalidSession)
	}
	for i, turn := range session.Turns {
		if !turn.Role.Valid() {
			return fmt.Errorf("%w: turn %d has unknown role %q", ErrInvalidSession, i, turn.Role)
		}
	}
	return nil
}

func providerOrRegistered(actual, registered Provider) Provider {
	if actual == "" {
		return registered
	}
	return actual
}

func compareStrings(a, b string) int {
	switch {
	case a < b:
		return -1
	case a > b:
		return 1
	default:
		return 0
	}
}

var _ Importer = (*Service)(nil)
