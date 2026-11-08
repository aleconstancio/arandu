package session

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/urupedev/arandu/v2/behavior/run"
	"github.com/urupedev/arandu/v2/engine/core/agent/sessionimport"
)

// ProvenanceMetadataKey is the session metadata key holding import provenance.
const ProvenanceMetadataKey = "arandu.import"

// ImportRunKind is the kind of run recorded as provenance for an import.
const ImportRunKind = "session.import"

const (
	importEventImported = "session.imported"
	importEventReplaced = "session.replaced"
)

// Provenance links an Arandu session to the provider session it was imported
// from. Provider and ProviderSessionID are preserved verbatim.
type Provenance struct {
	Provider          string    `json:"provider"`
	ProviderSessionID string    `json:"provider_session_id"`
	Fingerprint       string    `json:"fingerprint"`
	ImportedAt        time.Time `json:"imported_at"`
}

// ImportProvenance returns the import provenance stored on the session.
func (s *Session) ImportProvenance() (*Provenance, bool) {
	if s == nil || s.Metadata == nil {
		return nil, false
	}
	raw, ok := s.Metadata[ProvenanceMetadataKey]
	if !ok {
		return nil, false
	}

	encoded, err := json.Marshal(raw)
	if err != nil {
		return nil, false
	}
	var provenance Provenance
	if err := json.Unmarshal(encoded, &provenance); err != nil {
		return nil, false
	}
	if provenance.Provider == "" || provenance.ProviderSessionID == "" {
		return nil, false
	}
	return &provenance, true
}

// TurnReplacer is an optional Store extension used to overwrite an imported
// session's turns in place during an explicit replace.
type TurnReplacer interface {
	ReplaceTurns(ctx context.Context, organizationID, sessionID string, turns []Turn) error
}

// ImportSinkOption configures an ImportSink.
type ImportSinkOption func(*ImportSink)

// WithImportClock injects the time source used for provenance timestamps.
func WithImportClock(now func() time.Time) ImportSinkOption {
	return func(s *ImportSink) {
		if now != nil {
			s.now = now
		}
	}
}

// ImportSink persists provider-neutral sessions into Arandu session storage and
// records a provenance run when a run store is configured.
type ImportSink struct {
	sessions Store
	runs     run.Store
	now      func() time.Time
}

// NewImportSink creates a sink. sessions is required; runs may be nil for hosts
// that only need session persistence.
func NewImportSink(sessions Store, runs run.Store, opts ...ImportSinkOption) *ImportSink {
	sink := &ImportSink{sessions: sessions, runs: runs, now: time.Now}
	for _, opt := range opts {
		opt(sink)
	}
	if sink.now == nil {
		sink.now = time.Now
	}
	return sink
}

// Persist implements sessionimport.Sink.
func (s *ImportSink) Persist(ctx context.Context, rec sessionimport.ImportRecord) (sessionimport.ImportTarget, error) {
	if s.sessions == nil {
		return sessionimport.ImportTarget{}, fmt.Errorf("%w: session store is required", sessionimport.ErrInvalidRequest)
	}
	if rec.TenantID == "" {
		return sessionimport.ImportTarget{}, fmt.Errorf("%w: tenant id is required", sessionimport.ErrInvalidRequest)
	}
	if rec.Session.Provider == "" || rec.Session.ID == "" {
		return sessionimport.ImportTarget{}, fmt.Errorf("%w: provider and provider session id are required", sessionimport.ErrInvalidRequest)
	}
	if rec.Fingerprint == "" {
		return sessionimport.ImportTarget{}, fmt.Errorf("%w: fingerprint is required", sessionimport.ErrInvalidRequest)
	}

	provenanceRun, err := s.startProvenanceRun(ctx, rec)
	if err != nil {
		return sessionimport.ImportTarget{}, err
	}

	now := s.now().UTC()
	var target sessionimport.ImportTarget
	if rec.Replace && rec.Existing != nil {
		target, err = s.replace(ctx, rec, now)
	} else {
		target, err = s.create(ctx, rec, now)
	}
	if err != nil {
		s.failProvenanceRun(ctx, rec.TenantID, provenanceRun)
		return sessionimport.ImportTarget{}, err
	}

	if provenanceRun != nil {
		target.RunID = provenanceRun.ID
	}
	if err := s.completeProvenanceRun(ctx, provenanceRun, rec, target); err != nil {
		// The session is already persisted. Return its target alongside the
		// error so the importer can record the successful side effect.
		return target, err
	}
	return target, nil
}

func (s *ImportSink) create(ctx context.Context, rec sessionimport.ImportRecord, now time.Time) (sessionimport.ImportTarget, error) {
	session, err := s.sessions.Create(ctx, rec.TenantID)
	if err != nil {
		return sessionimport.ImportTarget{}, fmt.Errorf("create imported session: %w", err)
	}

	updates := SessionUpdates{Metadata: provenanceMetadata(rec, now)}
	if rec.Session.Title != "" {
		title := rec.Session.Title
		updates.Title = &title
	}
	if _, err := s.sessions.Update(ctx, rec.TenantID, session.ID, updates); err != nil {
		_ = s.sessions.Delete(ctx, rec.TenantID, session.ID)
		return sessionimport.ImportTarget{}, fmt.Errorf("annotate imported session: %w", err)
	}

	for _, turn := range rec.Session.Turns {
		if err := s.sessions.AddTurn(ctx, rec.TenantID, session.ID, sessionTurn(turn, now), 0); err != nil {
			_ = s.sessions.Delete(ctx, rec.TenantID, session.ID)
			return sessionimport.ImportTarget{}, fmt.Errorf("append imported turn: %w", err)
		}
	}
	return sessionimport.ImportTarget{SessionID: session.ID}, nil
}

func (s *ImportSink) replace(ctx context.Context, rec sessionimport.ImportRecord, now time.Time) (sessionimport.ImportTarget, error) {
	existing, err := s.sessions.Get(ctx, rec.TenantID, rec.Existing.SessionID)
	if err != nil {
		return sessionimport.ImportTarget{}, fmt.Errorf("load imported session for replace: %w", err)
	}

	replacer, ok := s.sessions.(TurnReplacer)
	if !ok {
		return sessionimport.ImportTarget{}, ErrImportReplaceUnsupported
	}

	metadata := cloneMetadata(existing.Metadata)
	if metadata == nil {
		metadata = make(map[string]any)
	}
	for key, value := range provenanceMetadata(rec, now) {
		metadata[key] = value
	}

	updates := SessionUpdates{Metadata: metadata}
	if rec.Session.Title != "" {
		title := rec.Session.Title
		updates.Title = &title
	}
	if _, err := s.sessions.Update(ctx, rec.TenantID, existing.ID, updates); err != nil {
		return sessionimport.ImportTarget{}, fmt.Errorf("annotate replaced session: %w", err)
	}

	turns := make([]Turn, 0, len(rec.Session.Turns))
	for _, turn := range rec.Session.Turns {
		turns = append(turns, sessionTurn(turn, now))
	}
	if err := replacer.ReplaceTurns(ctx, rec.TenantID, existing.ID, turns); err != nil {
		return sessionimport.ImportTarget{}, fmt.Errorf("replace imported turns: %w", err)
	}
	return sessionimport.ImportTarget{SessionID: existing.ID}, nil
}

func provenanceMetadata(rec sessionimport.ImportRecord, now time.Time) map[string]any {
	return map[string]any{
		ProvenanceMetadataKey: Provenance{
			Provider:          string(rec.Session.Provider),
			ProviderSessionID: rec.Session.ID,
			Fingerprint:       rec.Fingerprint,
			ImportedAt:        now,
		},
	}
}

func sessionTurn(turn sessionimport.Turn, fallback time.Time) Turn {
	timestamp := turn.Timestamp
	if timestamp.IsZero() {
		timestamp = fallback
	}
	return Turn{
		ID:        "turn_" + uuid.NewString(),
		Role:      string(turn.Role),
		Content:   turn.Content,
		Timestamp: timestamp,
	}
}

type importRunInput struct {
	Provider          string `json:"provider"`
	ProviderSessionID string `json:"provider_session_id"`
	Fingerprint       string `json:"fingerprint"`
	Replace           bool   `json:"replace,omitempty"`
}

type importRunEvent struct {
	Provider          string `json:"provider"`
	ProviderSessionID string `json:"provider_session_id"`
	SessionID         string `json:"session_id"`
	Fingerprint       string `json:"fingerprint"`
	Replaced          bool   `json:"replaced,omitempty"`
}

func (s *ImportSink) startProvenanceRun(ctx context.Context, rec sessionimport.ImportRecord) (*run.Run, error) {
	if s.runs == nil {
		return nil, nil
	}

	input, err := json.Marshal(importRunInput{
		Provider:          string(rec.Session.Provider),
		ProviderSessionID: rec.Session.ID,
		Fingerprint:       rec.Fingerprint,
		Replace:           rec.Replace && rec.Existing != nil,
	})
	if err != nil {
		return nil, fmt.Errorf("marshal import provenance: %w", err)
	}

	created, err := s.runs.Create(ctx, &run.CreateRequest{
		TenantID:    rec.TenantID,
		Kind:        ImportRunKind,
		Input:       input,
		MaxAttempts: 1,
	})
	if err != nil {
		return nil, fmt.Errorf("create import provenance run: %w", err)
	}
	if created.Run == nil {
		return nil, fmt.Errorf("create import provenance run: empty run")
	}

	leased, err := s.runs.Lease(ctx, rec.TenantID, created.Run.ID, run.LeaseRequest{
		Owner: "session-import",
		TTL:   time.Minute,
	})
	if err != nil {
		s.failProvenanceRun(ctx, rec.TenantID, created.Run)
		return nil, fmt.Errorf("lease import provenance run: %w", err)
	}
	return leased, nil
}

func (s *ImportSink) completeProvenanceRun(
	ctx context.Context,
	provenanceRun *run.Run,
	rec sessionimport.ImportRecord,
	target sessionimport.ImportTarget,
) error {
	if provenanceRun == nil {
		return nil
	}

	replaced := rec.Replace && rec.Existing != nil
	eventType := importEventImported
	if replaced {
		eventType = importEventReplaced
	}
	payload, err := json.Marshal(importRunEvent{
		Provider:          string(rec.Session.Provider),
		ProviderSessionID: rec.Session.ID,
		SessionID:         target.SessionID,
		Fingerprint:       rec.Fingerprint,
		Replaced:          replaced,
	})
	if err != nil {
		s.failProvenanceRun(ctx, rec.TenantID, provenanceRun)
		return fmt.Errorf("marshal import event: %w", err)
	}

	if _, err := s.runs.AppendEvent(ctx, rec.TenantID, &run.RunEvent{
		RunID:   provenanceRun.ID,
		Type:    eventType,
		Payload: payload,
	}); err != nil {
		s.failProvenanceRun(ctx, rec.TenantID, provenanceRun)
		return fmt.Errorf("append import event: %w", err)
	}

	if _, err := s.runs.Transition(ctx, rec.TenantID, provenanceRun.ID, run.StatusDone); err != nil {
		return fmt.Errorf("complete import provenance run: %w", err)
	}
	return nil
}

func (s *ImportSink) failProvenanceRun(ctx context.Context, tenantID string, provenanceRun *run.Run) {
	if s.runs == nil || provenanceRun == nil {
		return
	}
	_, _ = s.runs.Transition(ctx, tenantID, provenanceRun.ID, run.StatusFailed)
}

var _ sessionimport.Sink = (*ImportSink)(nil)
