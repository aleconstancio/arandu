// Package memory implements the epistemic proof-carrying, bi-temporal,
// tenant-isolated memory kernel (Tier 0 EvidenceRef -> Tier 1 Claim),
// Quarantine ETL, monotonic Taint IFC, and Human Arbitration Digest.
package memory

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"time"

	"github.com/aleconstancio/arandu"
)

// EvidenceRef represents Tier 0: an immutable primary artifact identified by SHA-256.
type EvidenceRef struct {
	ID               string            `json:"id"`
	Scope            arandu.Scope      `json:"scope"`
	SourceURI        string            `json:"source_uri"`
	ContentSHA256    [32]byte          `json:"content_sha256"`
	RawContent       string            `json:"raw_content,omitempty"`
	Trust            arandu.TrustLevel `json:"trust"`
	SourcePrecedence uint16            `json:"source_precedence"`
	CapturedAt       time.Time         `json:"captured_at"`
	RevokesID        string            `json:"revokes_id,omitempty"`
	RevokedBy        string            `json:"revoked_by,omitempty"`
}

// ShortHash returns the first 8 hex characters of ContentSHA256 for citation anchors.
func (e EvidenceRef) ShortHash() string {
	if e.ContentSHA256 == ([32]byte{}) && e.RawContent != "" {
		sum := sha256.Sum256([]byte(e.RawContent))
		return hex.EncodeToString(sum[:4])
	}
	return hex.EncodeToString(e.ContentSHA256[:4])
}

// VerbatimSpan binds a Tier 1 Claim to an exact literal substring and byte range in Tier 0.
type VerbatimSpan struct {
	EvidenceID   string   `json:"evidence_id"`
	EvidenceHash [32]byte `json:"evidence_hash"`
	ByteStart    int      `json:"byte_start"`
	ByteEnd      int      `json:"byte_end"`
	Quote        string   `json:"quote"`
}

// ClaimStatus tracks the bi-temporal and conflict lifecycle of a Tier 1 proposition.
type ClaimStatus string

// ClaimActive and related constants.
const (
	ClaimActive     ClaimStatus = "active"
	ClaimSuperseded ClaimStatus = "superseded"
	ClaimConflict   ClaimStatus = "conflict"
	ClaimStale      ClaimStatus = "stale"
)

// Claim represents Tier 1: a bi-temporal atomic proposition backed by a verified Tier 0 span.
type Claim struct {
	ID               string            `json:"id"`
	Scope            arandu.Scope      `json:"scope"`
	SubjectCanonical string            `json:"subject_canonical"`
	Predicate        string            `json:"predicate"`
	ObjectCanonical  string            `json:"object_canonical"`
	NaturalText      string            `json:"natural_text"`
	Proof            VerbatimSpan      `json:"proof"`
	Trust            arandu.TrustLevel `json:"trust"`
	SourcePrecedence uint16            `json:"source_precedence"`
	Status           ClaimStatus       `json:"status"`
	ValidFrom        time.Time         `json:"valid_from"`
	ValidUntil       *time.Time        `json:"valid_until,omitempty"`
	IngestedAt       time.Time         `json:"ingested_at"`
	SupersededByID   string            `json:"superseded_by_id,omitempty"`
	ConflictGroupID  string            `json:"conflict_group_id,omitempty"`
	CitedCount       int64             `json:"cited_count"`
	Embedding        []float32         `json:"embedding,omitempty"`
}

// ClaimCandidate is the staging input submitted to the memory quarantine pipeline.
type ClaimCandidate struct {
	ID             string            `json:"id,omitempty"`
	Evidence       EvidenceRef       `json:"evidence"`
	SubjectRaw     string            `json:"subject_raw"`
	Predicate      string            `json:"predicate"`
	ObjectRaw      string            `json:"object_raw"`
	NaturalText    string            `json:"natural_text"`
	Quote          string            `json:"quote"`
	ValidFrom      time.Time         `json:"valid_from"`
	RequestedTrust arandu.TrustLevel `json:"requested_trust"`
	Embedding      []float32         `json:"embedding,omitempty"`
}

// CommitAction reports how the quarantine pipeline adjudicated a ClaimCandidate.
type CommitAction string

// CommitAccepted and related constants.
const (
	CommitAccepted   CommitAction = "accepted"
	CommitSuperseded CommitAction = "superseded"
	CommitConflict   CommitAction = "conflict"
	CommitDuplicate  CommitAction = "duplicate"
	CommitRejected   CommitAction = "rejected"
)

// CommitOutcome describes the exact result of committing a candidate through quarantine.
type CommitOutcome struct {
	Action          CommitAction `json:"action"`
	Claim           *Claim       `json:"claim,omitempty"`
	SupersededIDs   []string     `json:"superseded_ids,omitempty"`
	ConflictGroupID string       `json:"conflict_group_id,omitempty"`
	EntailmentScore float64      `json:"entailment_score"`
	RejectionReason string       `json:"rejection_reason,omitempty"`
}

// RecallQuery configures bi-temporal, scope-strict hybrid retrieval.
type RecallQuery struct {
	Scope            arandu.Scope      `json:"scope"`
	Text             string            `json:"text"`
	Subjects         []string          `json:"subjects,omitempty"`
	Embedding        []float32         `json:"embedding,omitempty"`
	AsOf             *time.Time        `json:"as_of,omitempty"`
	MinTrust         arandu.TrustLevel `json:"min_trust,omitempty"`
	IncludeConflicts bool              `json:"include_conflicts,omitempty"`
	Limit            int               `json:"limit,omitempty"`
}

// RecallBundle returns proof-carrying Claims alongside relevant Conflicts.
type RecallBundle struct {
	Claims    []Claim `json:"claims"`
	Conflicts []Claim `json:"conflicts,omitempty"`
}

// InvalidationReport summarizes cascade effects of revoking a Tier 0 EvidenceRef.
type InvalidationReport struct {
	EvidenceID      string   `json:"evidence_id"`
	RevokedClaimIDs []string `json:"revoked_claim_ids"`
}

// HumanArbitrationItem surfaces unresolved CONFLICTs within a daily attention budget.
type HumanArbitrationItem struct {
	ID           string       `json:"id"`
	Scope        arandu.Scope `json:"scope"`
	Kind         string       `json:"kind"`
	TargetID     string       `json:"target_id"`
	Summary      string       `json:"summary"`
	CandidateIDs []string     `json:"candidate_ids,omitempty"`
	Resolved     bool         `json:"resolved"`
	Resolution   string       `json:"resolution,omitempty"`
	CreatedAt    time.Time    `json:"created_at"`
}

// ContradictionVerdict classifies the semantic relationship between two claims.
type ContradictionVerdict string

// VerdictConsistent and related constants.
const (
	VerdictConsistent  ContradictionVerdict = "consistent"
	VerdictContradicts ContradictionVerdict = "contradicts"
	VerdictUpdates     ContradictionVerdict = "updates"
)

// EpistemicStore is the primary deep module interface for proof-carrying bi-temporal memory.
type EpistemicStore interface {
	CommitClaim(ctx context.Context, candidate ClaimCandidate) (CommitOutcome, error)
	QueryMemory(ctx context.Context, query RecallQuery) (RecallBundle, error)
	RevokeEvidence(ctx context.Context, scope arandu.Scope, evidenceID, revokingEvidenceID string) (InvalidationReport, error)
}

// EpistemicDecider evaluates logical entailment and contradiction.
type EpistemicDecider interface {
	Entails(ctx context.Context, quote, claim string) (float64, error)
	Contradicts(ctx context.Context, existing, incoming string) (ContradictionVerdict, float64, error)
}

// EntityCanonicalizer deterministically normalizes rigid domain entities (zero-LLM).
type EntityCanonicalizer interface {
	Canonicalize(ctx context.Context, kind, raw string) (string, error)
}

// CitationRecorder attributes verified output citations back to active claims.
type CitationRecorder interface {
	RecordCitations(ctx context.Context, scope arandu.Scope, claimIDs []string) error
}

// DigestSink stores bounded conflict items for human arbitration.
type DigestSink interface {
	SubmitArbitration(ctx context.Context, item HumanArbitrationItem) error
	PendingArbitrations(ctx context.Context, scope arandu.Scope, limit int) ([]HumanArbitrationItem, error)
	ResolveArbitration(ctx context.Context, scope arandu.Scope, itemID, resolution string) error
}
