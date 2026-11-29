package memory

import (
	"context"
	"crypto/sha256"
	"fmt"
	"strings"
	"time"

	"github.com/aleconstancio/arandu/internal/id"

	"github.com/aleconstancio/arandu"
)

const (
	// DefaultMinEntailment is the default minimum entailment score required to exit quarantine.
	DefaultMinEntailment = 0.65
	// DefaultMaxInlineEvidenceBytes caps inline Tier 0 RawContent stored directly in the DB.
	DefaultMaxInlineEvidenceBytes = 256 << 10
)

// QuarantineConfig configures staging validation invariants.
type QuarantineConfig struct {
	MinEntailment          float64
	MaxInlineEvidenceBytes int
	Canonicalizer          EntityCanonicalizer
	Decider                EpistemicDecider
}

// QuarantineGate enforces the 4 staging invariants + monotonic Taint IFC before
// any candidate claim can enter the active epistemic index:
//  1. Tier 0 SHA-256 + VerbatimSpan literal proof check
//  2. Deterministic zero-LLM canonicalization
//  3. Monotonic Taint IFC (trust cannot exceed source evidence)
//  4. Entailment verification against the verbatim quote
type QuarantineGate struct {
	minEntailment          float64
	maxInlineEvidenceBytes int
	canonicalizer          EntityCanonicalizer
	decider                EpistemicDecider
}

// NewQuarantineGate builds a QuarantineGate with safe deterministic defaults.
func NewQuarantineGate(cfg QuarantineConfig) *QuarantineGate {
	minEntail := cfg.MinEntailment
	if minEntail <= 0 {
		minEntail = DefaultMinEntailment
	}
	maxInline := cfg.MaxInlineEvidenceBytes
	if maxInline <= 0 {
		maxInline = DefaultMaxInlineEvidenceBytes
	}
	canon := cfg.Canonicalizer
	if canon == nil {
		canon = NewDeterministicCanonicalizer()
	}
	decider := cfg.Decider
	if decider == nil {
		decider = HeuristicDecider{}
	}
	return &QuarantineGate{
		minEntailment:          minEntail,
		maxInlineEvidenceBytes: maxInline,
		canonicalizer:          canon,
		decider:                decider,
	}
}

// Stage validates and normalizes a ClaimCandidate into a verified Claim ready for
// serialized adjudication. Returns a non-nil Claim and entailment score on pass,
// or a CommitRejected outcome explaining why quarantine dropped it.
func (q *QuarantineGate) Stage(ctx context.Context, cand ClaimCandidate) (*Claim, *EvidenceRef, CommitOutcome, error) {
	if err := cand.Evidence.Scope.Validate(); err != nil {
		return nil, nil, rejectOutcome("invalid_scope: " + err.Error()), nil
	}
	if cand.Evidence.ID == "" {
		cand.Evidence.ID = id.New("ev-")
	}
	if cand.Evidence.CapturedAt.IsZero() {
		cand.Evidence.CapturedAt = time.Now().UTC()
	}
	if cand.Evidence.SourceURI == "" {
		return nil, nil, rejectOutcome("missing_source_uri"), nil
	}
	if cand.Evidence.Trust == 0 {
		cand.Evidence.Trust = arandu.TrustAgentInference
	}

	// 1. Verify or compute SHA-256 of Tier 0 artifact.
	ev := cand.Evidence
	if len(ev.RawContent) > q.maxInlineEvidenceBytes {
		return nil, nil, rejectOutcome(fmt.Sprintf("evidence_raw_content_too_large: %d > %d", len(ev.RawContent), q.maxInlineEvidenceBytes)), nil
	}
	if ev.RawContent != "" {
		computed := sha256.Sum256([]byte(ev.RawContent))
		if ev.ContentSHA256 != ([32]byte{}) && ev.ContentSHA256 != computed {
			return nil, nil, rejectOutcome("evidence_sha256_mismatch"), nil
		}
		ev.ContentSHA256 = computed
	} else if ev.ContentSHA256 == ([32]byte{}) {
		return nil, nil, rejectOutcome("missing_evidence_hash"), nil
	}

	// 2. Verify VerbatimSpan proof against Tier 0.
	quote := strings.TrimSpace(cand.Quote)
	if quote == "" {
		return nil, nil, rejectOutcome("missing_verbatim_quote"), nil
	}
	byteStart, byteEnd := 0, len(quote)
	if ev.RawContent != "" {
		idx := strings.Index(ev.RawContent, quote)
		if idx < 0 {
			return nil, nil, rejectOutcome("verbatim_quote_not_found_in_evidence"), nil
		}
		byteStart = idx
		byteEnd = idx + len(quote)
	}

	// 3. Deterministic canonicalization (Zero-LLM).
	if strings.TrimSpace(cand.SubjectRaw) == "" || strings.TrimSpace(cand.Predicate) == "" || strings.TrimSpace(cand.ObjectRaw) == "" {
		return nil, nil, rejectOutcome("incomplete_semantic_triple"), nil
	}
	subjCanon, err := q.canonicalizer.Canonicalize(ctx, "entity", cand.SubjectRaw)
	if err != nil {
		return nil, nil, CommitOutcome{}, fmt.Errorf("canonicalize subject: %w", err)
	}
	predCanon := canonicalText(cand.Predicate)
	objCanon, err := q.canonicalizer.Canonicalize(ctx, predCanon, cand.ObjectRaw)
	if err != nil {
		return nil, nil, CommitOutcome{}, fmt.Errorf("canonicalize object: %w", err)
	}

	// 4. Monotonic Taint IFC: derived claim cannot exceed source evidence trust.
	reqTrust := cand.RequestedTrust
	if reqTrust == 0 {
		reqTrust = ev.Trust
	}
	effectiveTrust := arandu.MinTrust(reqTrust, ev.Trust)

	// 5. Entailment check strictly against the verbatim quote.
	claimText := strings.TrimSpace(cand.NaturalText)
	if claimText == "" {
		claimText = fmt.Sprintf("%s %s %s", subjCanon, predCanon, objCanon)
	}
	entailScore, err := q.decider.Entails(ctx, quote, claimText)
	if err != nil {
		return nil, nil, CommitOutcome{}, fmt.Errorf("entailment check: %w", err)
	}
	if entailScore < q.minEntailment {
		out := rejectOutcome(fmt.Sprintf("low_entailment: %.2f < %.2f", entailScore, q.minEntailment))
		out.EntailmentScore = entailScore
		return nil, nil, out, nil
	}

	now := time.Now().UTC()
	validFrom := cand.ValidFrom
	if validFrom.IsZero() {
		validFrom = ev.CapturedAt
	}
	claimID := cand.ID
	if claimID == "" {
		claimID = id.New("clm-")
	}

	claim := &Claim{
		ID:               claimID,
		Scope:            ev.Scope,
		SubjectCanonical: subjCanon,
		Predicate:        predCanon,
		ObjectCanonical:  objCanon,
		NaturalText:      claimText,
		Proof: VerbatimSpan{
			EvidenceID:   ev.ID,
			EvidenceHash: ev.ContentSHA256,
			ByteStart:    byteStart,
			ByteEnd:      byteEnd,
			Quote:        quote,
		},
		Trust:            effectiveTrust,
		SourcePrecedence: ev.SourcePrecedence,
		Status:           ClaimActive,
		ValidFrom:        validFrom,
		IngestedAt:       now,
		Embedding:        append([]float32(nil), cand.Embedding...),
	}
	return claim, &ev, CommitOutcome{EntailmentScore: entailScore}, nil
}

// Adjudicate determines whether an incoming claim duplicates, extends, supersedes,
// or conflicts with currently active claims in the same (tenant, space, subject, predicate) slot.
func (q *QuarantineGate) Adjudicate(ctx context.Context, incoming *Claim, existing []Claim) (action CommitAction, supersede, conflict []Claim, err error) {
	for i := range existing {
		cur := existing[i]
		if cur.Status != ClaimActive || cur.ValidUntil != nil {
			continue
		}
		if cur.ObjectCanonical == incoming.ObjectCanonical {
			return CommitDuplicate, nil, nil, nil
		}

		verdict, _, err := q.decider.Contradicts(ctx, cur.NaturalText, incoming.NaturalText)
		if err != nil {
			return "", nil, nil, fmt.Errorf("contradiction check: %w", err)
		}
		if verdict == VerdictConsistent {
			continue
		}

		// Deterministic precedence & trust hierarchy arbitration.
		if hasHigherAuthority(incoming, &cur) {
			supersede = append(supersede, cur)
			continue
		}
		if hasHigherAuthority(&cur, incoming) {
			return CommitRejected, nil, nil, nil
		}
		// Tie on both precedence and trust -> explicit CONFLICT state for human arbitration.
		conflict = append(conflict, cur)
	}

	if len(conflict) > 0 {
		return CommitConflict, supersede, conflict, nil
	}
	if len(supersede) > 0 {
		return CommitSuperseded, supersede, nil, nil
	}
	return CommitAccepted, nil, nil, nil
}

func hasHigherAuthority(a, b *Claim) bool {
	if a.SourcePrecedence != b.SourcePrecedence {
		return a.SourcePrecedence > b.SourcePrecedence
	}
	return a.Trust > b.Trust
}

func rejectOutcome(reason string) CommitOutcome {
	return CommitOutcome{
		Action:          CommitRejected,
		RejectionReason: reason,
	}
}
