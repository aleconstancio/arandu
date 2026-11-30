// Package engine provides Probat's pluggable decision, artifact verification,
// anti-TOCTOU human confirmation, and signed ledger orchestration layer.
package engine

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/aleconstancio/probat"
	"github.com/aleconstancio/probat/guard"
	"github.com/aleconstancio/probat/internal/id"
	"github.com/aleconstancio/probat/ledger"
)

// Option configures an Engine instance.
type Option func(*Engine)

// WithSigner sets the cryptographic Signer for ledger entries and AuditBundles.
func WithSigner(s probat.Signer) Option {
	return func(e *Engine) {
		if s != nil {
			e.signer = s
		}
	}
}

// WithLedger sets the append-only Ledger store.
func WithLedger(l ledger.Store) Option {
	return func(e *Engine) {
		if l != nil {
			e.ledger = l
		}
	}
}

// WithGate sets the deterministic Gate (default: IFCGate).
func WithGate(g probat.Gate) Option {
	return func(e *Engine) {
		if g != nil {
			e.gate = g
		}
	}
}

// WithAnonymizer sets the PII Anonymizer (default: LGPDProfile).
func WithAnonymizer(a *guard.Anonymizer) Option {
	return func(e *Engine) {
		e.anonymizer = a
	}
}

// WithVault sets the TokenVault used to seal PII across async confirmations.
func WithVault(v guard.TokenVault) Option {
	return func(e *Engine) {
		if v != nil {
			e.vault = v
		}
	}
}

// WithObserver sets an optional structured audit Observer.
func WithObserver(o probat.Observer) Option {
	return func(e *Engine) {
		e.observer = o
	}
}

// WithVerifiers appends deterministic post-generation Verifiers for deliverables.
func WithVerifiers(vs ...probat.Verifier) Option {
	return func(e *Engine) {
		e.verifiers = append(e.verifiers, vs...)
	}
}

// Engine is the primary in-process entry point for Probat.
type Engine struct {
	mu         sync.RWMutex
	signer     probat.Signer
	ledger     ledger.Store
	gate       probat.Gate
	anonymizer *guard.Anonymizer
	vault      guard.TokenVault
	observer   probat.Observer
	verifiers  []probat.Verifier

	evidences map[string]probat.Evidence      // tenantID\0id -> Evidence
	artifacts map[string][]probat.ArtifactRef // tenantID\0workID -> ArtifactRefs
	decisions map[string]probat.Decision      // tenantID\0decisionID -> Decision
	proposals map[string]probat.Proposal      // tenantID\0proposalID -> Proposal
	now       func() time.Time
}

// New constructs an Engine with safe deterministic defaults (ephemeral Ed25519 signer,
// in-memory hash-chained ledger, IFCGate, LGPD Anonymizer, and KeyringVault).
func New(opts ...Option) (*Engine, error) {
	signer, err := ledger.GenerateEd25519Signer()
	if err != nil {
		return nil, err
	}
	e := &Engine{
		signer:     signer,
		gate:       &guard.IFCGate{},
		anonymizer: guard.NewAnonymizer(guard.LGPDProfile()),
		vault:      guard.NewKeyringVault(),
		evidences:  make(map[string]probat.Evidence),
		artifacts:  make(map[string][]probat.ArtifactRef),
		decisions:  make(map[string]probat.Decision),
		proposals:  make(map[string]probat.Proposal),
		now:        func() time.Time { return time.Now().UTC() },
	}
	for _, opt := range opts {
		if opt != nil {
			opt(e)
		}
	}
	if e.ledger == nil {
		e.ledger = ledger.NewMemoryStore(e.signer)
	}
	return e, nil
}

// Signer returns the Engine's configured Signer.
func (e *Engine) Signer() probat.Signer { return e.signer }

// RegisterEvidence stores an immutable primary source anchored by SHA-256.
func (e *Engine) RegisterEvidence(_ context.Context, ev probat.Evidence) (probat.Evidence, error) {
	if err := ev.Scope.Validate(); err != nil {
		return probat.Evidence{}, err
	}
	if ev.ID == "" {
		ev.ID = id.New("ev-")
	}
	if ev.SourceURI == "" {
		return probat.Evidence{}, fmt.Errorf("%w: evidence source_uri is required", probat.ErrValidation)
	}
	if ev.Trust == 0 {
		ev.Trust = probat.TrustUntrustedExternal
	}
	if ev.CapturedAt.IsZero() {
		ev.CapturedAt = e.now()
	}
	if ev.RawContent != "" {
		sum := sha256.Sum256([]byte(ev.RawContent))
		computed := hex.EncodeToString(sum[:])
		if ev.ContentSHA256 != "" && ev.ContentSHA256 != computed {
			return probat.Evidence{}, fmt.Errorf("%w: evidence sha256 mismatch", probat.ErrValidation)
		}
		ev.ContentSHA256 = computed
	} else if ev.ContentSHA256 == "" {
		return probat.Evidence{}, fmt.Errorf("%w: evidence content_sha256 or raw_content is required", probat.ErrValidation)
	}

	k := scopeKey(ev.Scope.TenantID, ev.ID)
	e.mu.Lock()
	defer e.mu.Unlock()
	if _, exists := e.evidences[k]; exists {
		return probat.Evidence{}, probat.ErrAlreadyExists
	}
	e.evidences[k] = ev
	return ev, nil
}

// RevokeEvidence marks an existing Evidence as revoked by revokingID, invalidating
// any pending approvals that depend on it.
func (e *Engine) RevokeEvidence(_ context.Context, scope probat.Scope, evidenceID, revokingID string) error {
	if err := scope.Validate(); err != nil {
		return err
	}
	if evidenceID == "" || revokingID == "" {
		return fmt.Errorf("%w: evidence_id and revoking_id are required", probat.ErrValidation)
	}
	k := scopeKey(scope.TenantID, evidenceID)
	e.mu.Lock()
	defer e.mu.Unlock()
	ev, ok := e.evidences[k]
	if !ok {
		return probat.ErrNotFound
	}
	ev.RevokedBy = revokingID
	e.evidences[k] = ev
	return nil
}

// CommitArtifactRequest describes a deliverable artifact to verify, mask/seal, version, and log.
type CommitArtifactRequest struct {
	WorkID       string
	Name         string
	MediaType    string
	Content      string
	EvidenceIDs  []string
	MinCitations int
	SubjectID    string // optional LGPD subject key for crypto-shreddable PII sealing
}

// CommitArtifactResult returns the versioned ArtifactRef, masked content (if anonymized),
// sealed PII token map (if any), and the recorded LedgerEntry.
type CommitArtifactResult struct {
	Artifact      probat.ArtifactRef
	MaskedContent string
	SealedTokens  []byte
	Entry         probat.LedgerEntry
}

// CommitArtifact verifies citations against registered EvidenceIDs, masks and seals PII,
// versions the deliverable, and appends a signed LedgerEntry.
func (e *Engine) CommitArtifact(ctx context.Context, scope probat.Scope, req CommitArtifactRequest) (CommitArtifactResult, error) {
	if err := scope.Validate(); err != nil {
		return CommitArtifactResult{}, err
	}
	if req.WorkID == "" || req.Name == "" || req.Content == "" {
		return CommitArtifactResult{}, fmt.Errorf("%w: work_id, name, and content are required", probat.ErrValidation)
	}

	// Verify cited evidence exists and is not revoked; compute monotonic MinTrust.
	minTrust := probat.TrustHumanArbitrated
	allowedIDs := make(map[string]bool, len(req.EvidenceIDs))
	e.mu.RLock()
	for _, evID := range req.EvidenceIDs {
		ev, ok := e.evidences[scopeKey(scope.TenantID, evID)]
		if !ok {
			e.mu.RUnlock()
			return CommitArtifactResult{}, fmt.Errorf("%w: evidence %q not found", probat.ErrNotFound, evID)
		}
		if ev.RevokedBy != "" {
			e.mu.RUnlock()
			return CommitArtifactResult{}, fmt.Errorf("%w: evidence %q was revoked", probat.ErrStaleApproval, evID)
		}
		minTrust = probat.MinTrust(minTrust, ev.Trust)
		allowedIDs[evID] = true
	}
	e.mu.RUnlock()
	if len(req.EvidenceIDs) == 0 {
		minTrust = probat.TrustAgentInference
	}

	// Run citation verifier + configured deterministic verifiers.
	verifiers := make([]probat.Verifier, 0, 1+len(e.verifiers))
	if len(req.EvidenceIDs) > 0 || req.MinCitations > 0 {
		verifiers = append(verifiers, guard.NewCitationVerifier(guard.CitationConfig{
			AllowedIDs:   allowedIDs,
			MinCitations: req.MinCitations,
		}))
	}
	verifiers = append(verifiers, e.verifiers...)
	for _, v := range verifiers {
		viols, err := v.Verify(ctx, req.Content, nil)
		if err != nil {
			return CommitArtifactResult{}, err
		}
		if len(viols) > 0 {
			return CommitArtifactResult{}, fmt.Errorf("%w: verifier %s: %s", probat.ErrValidation, v.Name(), viols[0].Message)
		}
	}

	// Mask PII and seal TokenMap with subject key for crypto-shredding.
	masked := req.Content
	var sealed []byte
	if e.anonymizer != nil {
		var tm *guard.TokenMap
		masked, tm = e.anonymizer.AnonymizePII(req.Content)
		if e.vault != nil && tm != nil && tm.Len() > 0 {
			subj := req.SubjectID
			if subj == "" {
				subj = req.WorkID
			}
			var err error
			sealed, err = e.vault.Seal(ctx, scope, subj, tm)
			if err != nil {
				return CommitArtifactResult{}, err
			}
		}
	}

	sum := sha256.Sum256([]byte(req.Content))
	mediaType := req.MediaType
	if mediaType == "" {
		mediaType = "text/plain"
	}

	wk := scopeKey(scope.TenantID, req.WorkID)
	e.mu.Lock()
	existing := e.artifacts[wk]
	ver := 1
	for i := range existing {
		if existing[i].Name == req.Name && existing[i].Version >= ver {
			ver = existing[i].Version + 1
		}
	}
	ref := probat.ArtifactRef{
		ID:            id.New("art-"),
		Name:          req.Name,
		MediaType:     mediaType,
		Version:       ver,
		ContentSHA256: hex.EncodeToString(sum[:]),
		SizeBytes:     int64(len(req.Content)),
		Trust:         minTrust,
		Status:        probat.ArtifactVerified,
		SourceIDs:     slices.Clone(req.EvidenceIDs),
		CreatedAt:     e.now(),
	}
	e.artifacts[wk] = append(existing, ref)
	e.mu.Unlock()

	entry, err := e.ledger.Append(ctx, probat.LedgerEntry{
		TenantID:   scope.TenantID,
		WorkID:     req.WorkID,
		Kind:       "artifact.committed",
		ArtifactID: ref.ID,
		ActorID:    scope.ActorID,
		PayloadRef: ref.ContentSHA256,
	})
	if err != nil {
		return CommitArtifactResult{}, err
	}
	return CommitArtifactResult{
		Artifact:      ref,
		MaskedContent: masked,
		SealedTokens:  sealed,
		Entry:         entry,
	}, nil
}

// Propose evaluates a Proposal deterministically against evidence validity,
// Authority windows, and Gates, returning a Decision and appending a LedgerEntry.
func (e *Engine) Propose(ctx context.Context, scope probat.Scope, prop probat.Proposal) (probat.Decision, error) {
	if err := scope.Validate(); err != nil {
		return probat.Decision{}, err
	}
	if prop.WorkID == "" || prop.Action == "" {
		return probat.Decision{}, fmt.Errorf("%w: work_id and action are required", probat.ErrValidation)
	}
	if prop.ActorID == "" {
		prop.ActorID = scope.ActorID
	}
	if prop.ID == "" {
		prop.ID = id.New("prop-")
	}

	now := e.now()
	minTrust := probat.TrustHumanArbitrated
	var evHashes []string
	var results []probat.PolicyResult
	staleOrInvalid := ""

	e.mu.RLock()
	for _, evID := range prop.EvidenceIDs {
		ev, ok := e.evidences[scopeKey(scope.TenantID, evID)]
		if !ok {
			staleOrInvalid = fmt.Sprintf("evidence %q not found", evID)
			break
		}
		if ev.RevokedBy != "" {
			staleOrInvalid = fmt.Sprintf("evidence %q revoked by %s", evID, ev.RevokedBy)
			break
		}
		if ev.Authority != nil && !ev.Authority.ValidAt(now) {
			staleOrInvalid = fmt.Sprintf("authority for %q (%s) not valid at %s", evID, ev.Authority.Issuer, now.Format(time.RFC3339))
			break
		}
		minTrust = probat.MinTrust(minTrust, ev.Trust)
		evHashes = append(evHashes, ev.ContentSHA256)
	}
	e.mu.RUnlock()

	if len(prop.EvidenceIDs) == 0 {
		minTrust = probat.TrustAgentInference
	}
	if prop.Artifact != nil && prop.Artifact.Trust != 0 {
		minTrust = probat.MinTrust(minTrust, prop.Artifact.Trust)
	}

	artSHA := ""
	if prop.Artifact != nil {
		artSHA = prop.Artifact.ContentSHA256
	}
	ch, err := ledger.ComputeChallengeHash(artSHA, prop.Args, evHashes, prop.PolicyDigest)
	if err != nil {
		return probat.Decision{}, err
	}

	dec := probat.Decision{
		ID:            id.New("dec-"),
		WorkID:        prop.WorkID,
		ProposalID:    prop.ID,
		Scope:         scope,
		ProposerID:    prop.ActorID,
		ChallengeHash: ch,
		Unknowns:      slices.Clone(prop.Unknowns),
		CreatedAt:     now,
		UpdatedAt:     now,
	}

	if staleOrInvalid != "" {
		dec.Status = probat.DecisionRejected
		dec.Reason = staleOrInvalid
		results = append(results, probat.PolicyResult{
			Name:    "evidence_validity",
			Kind:    probat.DecisionBlock,
			Reason:  staleOrInvalid,
			Checked: now,
		})
	} else {
		gateDec, gateErr := e.gate.Evaluate(ctx, probat.GateRequest{
			Scope:        scope,
			WorkID:       prop.WorkID,
			SessionTrust: minTrust,
			Action:       prop.Action,
			Privilege:    prop.Privilege,
			Arguments:    prop.Args,
			Artifact:     prop.Artifact,
			EvidenceIDs:  prop.EvidenceIDs,
		})
		if gateErr != nil {
			return probat.Decision{}, gateErr
		}
		results = append(results, probat.PolicyResult{
			Name:    gateDec.GateName,
			Kind:    gateDec.Kind,
			Reason:  gateDec.Reason,
			Checked: now,
		})
		switch gateDec.Kind {
		case probat.DecisionBlock:
			dec.Status = probat.DecisionRejected
			dec.Reason = gateDec.Reason
		case probat.DecisionAbstain:
			dec.Status = probat.DecisionAbstained
			dec.Reason = gateDec.Reason
		case probat.DecisionRequireHuman:
			dec.Status = probat.DecisionEscalated
			dec.ApprovalID = id.New("apr-")
			dec.Reason = gateDec.Reason
		default:
			dec.Status = probat.DecisionApproved
		}
	}
	dec.PolicyResults = results

	e.mu.Lock()
	e.proposals[scopeKey(scope.TenantID, prop.ID)] = prop
	e.decisions[scopeKey(scope.TenantID, dec.ID)] = dec
	e.mu.Unlock()

	artID := ""
	if prop.Artifact != nil {
		artID = prop.Artifact.ID
	}
	if _, err := e.ledger.Append(ctx, probat.LedgerEntry{
		TenantID:      scope.TenantID,
		WorkID:        prop.WorkID,
		Kind:          "proposal." + string(dec.Status),
		DecisionID:    dec.ID,
		ArtifactID:    artID,
		ChallengeHash: dec.ChallengeHash,
		ActorID:       prop.ActorID,
	}); err != nil {
		return probat.Decision{}, err
	}
	return dec, nil
}

// ApprovalInput carries a human confirmation or rejection for an escalated Decision.
type ApprovalInput struct {
	DecisionID            string
	Approved              bool
	ExpectedChallengeHash string
	Reason                string
}

// Approve adjudicates an escalated Decision, enforcing Proposer != Approver and
// anti-TOCTOU ChallengeHash + Evidence revocation checks.
func (e *Engine) Approve(ctx context.Context, scope probat.Scope, in ApprovalInput) (probat.Decision, error) {
	if err := scope.Validate(); err != nil {
		return probat.Decision{}, err
	}
	if scope.ActorID == "" {
		return probat.Decision{}, fmt.Errorf("%w: approver actor_id is required", probat.ErrValidation)
	}

	dk := scopeKey(scope.TenantID, in.DecisionID)
	e.mu.Lock()
	dec, ok := e.decisions[dk]
	if !ok {
		e.mu.Unlock()
		return probat.Decision{}, probat.ErrNotFound
	}
	if dec.Status != probat.DecisionEscalated {
		e.mu.Unlock()
		return probat.Decision{}, fmt.Errorf("%w: decision status is %s", probat.ErrInvalidState, dec.Status)
	}
	if dec.ProposerID != "" && dec.ProposerID == scope.ActorID {
		e.mu.Unlock()
		return probat.Decision{}, probat.ErrSelfApproval
	}
	if in.ExpectedChallengeHash != "" && in.ExpectedChallengeHash != dec.ChallengeHash {
		e.mu.Unlock()
		return probat.Decision{}, probat.ErrStaleApproval
	}

	// Re-check evidence revocation before committing approval (anti-TOCTOU).
	prop := e.proposals[scopeKey(scope.TenantID, dec.ProposalID)]
	for _, evID := range prop.EvidenceIDs {
		ev, exists := e.evidences[scopeKey(scope.TenantID, evID)]
		if !exists || ev.RevokedBy == "" {
			continue
		}
		dec.Status = probat.DecisionRejected
		dec.Reason = fmt.Sprintf("stale approval: evidence %q revoked by %s", evID, ev.RevokedBy)
		dec.UpdatedAt = e.now()
		e.decisions[dk] = dec
		e.mu.Unlock()
		_, _ = e.ledger.Append(ctx, probat.LedgerEntry{
			TenantID:      scope.TenantID,
			WorkID:        dec.WorkID,
			Kind:          "approval.invalidated_stale",
			DecisionID:    dec.ID,
			ChallengeHash: dec.ChallengeHash,
			ActorID:       scope.ActorID,
		})
		return probat.Decision{}, probat.ErrStaleApproval
	}

	if in.Approved {
		dec.Status = probat.DecisionApproved
	} else {
		dec.Status = probat.DecisionRejected
	}
	dec.DecidedBy = scope.ActorID
	if in.Reason != "" {
		dec.Reason = in.Reason
	}
	dec.UpdatedAt = e.now()
	e.decisions[dk] = dec
	e.mu.Unlock()

	kind := "decision.rejected"
	if in.Approved {
		kind = "decision.approved"
	}
	if _, err := e.ledger.Append(ctx, probat.LedgerEntry{
		TenantID:      scope.TenantID,
		WorkID:        dec.WorkID,
		Kind:          kind,
		DecisionID:    dec.ID,
		ChallengeHash: dec.ChallengeHash,
		ActorID:       scope.ActorID,
	}); err != nil {
		return probat.Decision{}, err
	}
	return dec, nil
}

// GetDecision returns a Decision by ID within scope.
func (e *Engine) GetDecision(_ context.Context, scope probat.Scope, decisionID string) (probat.Decision, error) {
	if err := scope.Validate(); err != nil {
		return probat.Decision{}, err
	}
	e.mu.RLock()
	defer e.mu.RUnlock()
	dec, ok := e.decisions[scopeKey(scope.TenantID, decisionID)]
	if !ok {
		return probat.Decision{}, probat.ErrNotFound
	}
	return dec, nil
}

// RecordOutcome records an observed post-execution Outcome and appends a LedgerEntry.
func (e *Engine) RecordOutcome(ctx context.Context, scope probat.Scope, out probat.Outcome) error {
	if err := scope.Validate(); err != nil {
		return err
	}
	if out.DecisionID == "" || out.Status == "" {
		return fmt.Errorf("%w: decision_id and status are required", probat.ErrValidation)
	}
	dk := scopeKey(scope.TenantID, out.DecisionID)
	e.mu.Lock()
	dec, ok := e.decisions[dk]
	if !ok {
		e.mu.Unlock()
		return probat.ErrNotFound
	}
	dec.Status = probat.DecisionOutcomeRecorded
	dec.UpdatedAt = e.now()
	e.decisions[dk] = dec
	e.mu.Unlock()

	_, err := e.ledger.Append(ctx, probat.LedgerEntry{
		TenantID:   scope.TenantID,
		WorkID:     dec.WorkID,
		Kind:       "outcome.recorded",
		DecisionID: dec.ID,
		PayloadRef: out.PayloadHash,
		ActorID:    scope.ActorID,
	})
	return err
}

// ExportBundle exports a signed, offline-verifiable AuditBundle for workID.
func (e *Engine) ExportBundle(ctx context.Context, scope probat.Scope, workID string) (ledger.AuditBundle, error) {
	if err := scope.Validate(); err != nil {
		return ledger.AuditBundle{}, err
	}
	entries, err := e.ledger.List(ctx, scope.TenantID, workID)
	if err != nil {
		return ledger.AuditBundle{}, err
	}
	e.mu.RLock()
	arts := slices.Clone(e.artifacts[scopeKey(scope.TenantID, workID)])
	e.mu.RUnlock()
	return ledger.SealBundle(ctx, ledger.AuditBundle{
		TenantID:  scope.TenantID,
		WorkID:    workID,
		Entries:   entries,
		Artifacts: arts,
	}, e.signer)
}

// WrapTool wraps any Go function with Probat's deterministic Propose gate and Outcome
// recording so external agent frameworks (eino, adk-go, or plain Go) can plug in
// with a single call.
func WrapTool[In, Out any](
	eng *Engine,
	action string,
	priv probat.Privilege,
	fn func(context.Context, In) (Out, error),
) func(context.Context, probat.Scope, string, []string, In) (Out, probat.Decision, error) {
	return func(ctx context.Context, scope probat.Scope, workID string, evidenceIDs []string, in In) (Out, probat.Decision, error) {
		var zero Out
		raw, err := json.Marshal(in)
		if err != nil {
			return zero, probat.Decision{}, fmt.Errorf("%w: marshal args: %w", probat.ErrValidation, err)
		}
		dec, err := eng.Propose(ctx, scope, probat.Proposal{
			WorkID:      workID,
			ActorID:     scope.ActorID,
			Action:      action,
			Privilege:   priv,
			Args:        raw,
			EvidenceIDs: evidenceIDs,
		})
		if err != nil {
			return zero, probat.Decision{}, err
		}
		switch dec.Status {
		case probat.DecisionEscalated:
			return zero, dec, fmt.Errorf("%w: decision=%s approval=%s", probat.ErrApprovalRequired, dec.ID, dec.ApprovalID)
		case probat.DecisionRejected, probat.DecisionAbstained:
			return zero, dec, fmt.Errorf("%w: %s", probat.ErrBlocked, dec.Reason)
		}
		out, execErr := fn(ctx, in)
		status := "executed"
		if execErr != nil {
			status = "failed"
		}
		_ = eng.RecordOutcome(ctx, scope, probat.Outcome{
			DecisionID: dec.ID,
			Status:     status,
			Summary:    strings.TrimSpace(fmt.Sprintf("%v", execErr)),
		})
		return out, dec, execErr
	}
}

func scopeKey(tenantID, itemID string) string {
	return tenantID + "\x00" + itemID
}
