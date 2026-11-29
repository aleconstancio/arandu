package memory

import (
	"context"
	"fmt"
	"hash/fnv"
	"sort"
	"sync"
	"time"

	"github.com/aleconstancio/arandu/internal/id"

	"github.com/aleconstancio/arandu"
)

const (
	defaultStripes        = 64
	defaultMaxWriterQueue = 32
	defaultDigestDailyCap = 20
)

// InMemoryStore is a thread-safe, tenant-isolated in-memory implementation of the
// epistemic memory contract (EpistemicStore, CitationRecorder, DigestSink).
type InMemoryStore struct {
	gate      *QuarantineGate
	stripes   [defaultStripes]sync.Mutex
	writerSem chan struct{}
	digestCap int
	mu        sync.RWMutex
	evidence  map[string]*EvidenceRef           // key: tenant\x00id
	claims    map[string]*Claim                 // key: tenant\x00id
	digest    map[string][]HumanArbitrationItem // key: tenant
}

// StoreOption configures a InMemoryStore.
type StoreOption func(*InMemoryStore)

// WithQuarantineGate sets a custom QuarantineGate.
func WithQuarantineGate(g *QuarantineGate) StoreOption {
	return func(s *InMemoryStore) {
		if g != nil {
			s.gate = g
		}
	}
}

// WithDigestDailyCap caps unresolved items surfaced per tenant per day.
func WithDigestDailyCap(dailyCap int) StoreOption {
	return func(s *InMemoryStore) {
		if dailyCap > 0 {
			s.digestCap = dailyCap
		}
	}
}

// NewInMemoryStore creates an initialized in-memory epistemic store.
func NewInMemoryStore(opts ...StoreOption) *InMemoryStore {
	s := &InMemoryStore{
		gate:      NewQuarantineGate(QuarantineConfig{}),
		writerSem: make(chan struct{}, defaultMaxWriterQueue),
		digestCap: defaultDigestDailyCap,
		evidence:  make(map[string]*EvidenceRef),
		claims:    make(map[string]*Claim),
		digest:    make(map[string][]HumanArbitrationItem),
	}
	for _, opt := range opts {
		opt(s)
	}
	return s
}

func (s *InMemoryStore) stripeFor(scope arandu.Scope, subject, predicate string) *sync.Mutex {
	h := fnv.New32a()
	_, _ = h.Write([]byte(scope.TenantID))
	_, _ = h.Write([]byte{0})
	_, _ = h.Write([]byte(scope.SpaceID))
	_, _ = h.Write([]byte{0})
	_, _ = h.Write([]byte(subject))
	_, _ = h.Write([]byte{0})
	_, _ = h.Write([]byte(predicate))
	return &s.stripes[h.Sum32()%defaultStripes]
}

// CommitClaim validates candidate through quarantine and commits with per-slot
// single-writer serialization and backpressure.
func (s *InMemoryStore) CommitClaim(ctx context.Context, candidate ClaimCandidate) (CommitOutcome, error) {
	claim, ev, baseOutcome, err := s.gate.Stage(ctx, candidate)
	if err != nil {
		return CommitOutcome{}, err
	}
	if baseOutcome.Action == CommitRejected {
		return baseOutcome, nil
	}

	select {
	case s.writerSem <- struct{}{}:
		defer func() { <-s.writerSem }()
	case <-ctx.Done():
		return CommitOutcome{}, ctx.Err()
	}

	stripe := s.stripeFor(claim.Scope, claim.SubjectCanonical, claim.Predicate)
	stripe.Lock()
	defer stripe.Unlock()

	s.mu.RLock()
	var active []Claim
	for _, c := range s.claims {
		if c.Scope.TenantID == claim.Scope.TenantID &&
			c.Scope.SpaceID == claim.Scope.SpaceID &&
			c.SubjectCanonical == claim.SubjectCanonical &&
			c.Predicate == claim.Predicate &&
			c.Status == ClaimActive && c.ValidUntil == nil {
			active = append(active, *c)
		}
	}
	s.mu.RUnlock()

	action, supersede, conflict, err := s.gate.Adjudicate(ctx, claim, active)
	if err != nil {
		return CommitOutcome{}, err
	}
	if action == CommitDuplicate {
		return CommitOutcome{
			Action:          CommitDuplicate,
			EntailmentScore: baseOutcome.EntailmentScore,
		}, nil
	}
	if action == CommitRejected {
		return CommitOutcome{
			Action:          CommitRejected,
			EntailmentScore: baseOutcome.EntailmentScore,
			RejectionReason: "lower_precedence_than_active_claim",
		}, nil
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	evKey := scopedKey(ev.Scope.TenantID, ev.ID)
	if _, exists := s.evidence[evKey]; !exists {
		evCopy := *ev
		s.evidence[evKey] = &evCopy
	}

	out := CommitOutcome{
		Action:          action,
		EntailmentScore: baseOutcome.EntailmentScore,
	}

	if action == CommitConflict {
		groupID := id.New("conf-")
		claim.Status = ClaimConflict
		claim.ConflictGroupID = groupID
		claimCopy := *claim
		s.claims[scopedKey(claim.Scope.TenantID, claim.ID)] = &claimCopy

		candIDs := []string{claim.ID}
		for i := range conflict {
			c := conflict[i]
			c.Status = ClaimConflict
			c.ConflictGroupID = groupID
			s.claims[scopedKey(c.Scope.TenantID, c.ID)] = &c
			candIDs = append(candIDs, c.ID)
		}
		out.Claim = claim
		out.ConflictGroupID = groupID
		s.appendDigestLocked(HumanArbitrationItem{
			ID:           id.New("arb-"),
			Scope:        claim.Scope,
			Kind:         "conflict",
			TargetID:     groupID,
			Summary:      fmt.Sprintf("Conflict on %s.%s: %q", claim.SubjectCanonical, claim.Predicate, claim.NaturalText),
			CandidateIDs: candIDs,
			CreatedAt:    time.Now().UTC(),
		})
		return out, nil
	}

	now := claim.ValidFrom
	for i := range supersede {
		old := supersede[i]
		t := now
		if t.Before(old.ValidFrom) {
			t = old.ValidFrom
		}
		old.ValidUntil = &t
		old.Status = ClaimSuperseded
		old.SupersededByID = claim.ID
		s.claims[scopedKey(old.Scope.TenantID, old.ID)] = &old
		out.SupersededIDs = append(out.SupersededIDs, old.ID)
	}
	claimCopy := *claim
	s.claims[scopedKey(claim.Scope.TenantID, claim.ID)] = &claimCopy
	out.Claim = claim

	return out, nil
}

// QueryMemory performs scope-strict, bi-temporal hybrid retrieval (exact canonical + keyword + cosine RRF).
func (s *InMemoryStore) QueryMemory(_ context.Context, query RecallQuery) (RecallBundle, error) {
	if err := query.Scope.Validate(); err != nil {
		return RecallBundle{}, err
	}

	limit := query.Limit
	if limit <= 0 {
		limit = 15
	}

	s.mu.RLock()
	defer s.mu.RUnlock()

	type rankedClaim struct {
		claim *Claim
		score float64
	}
	var lexical []rankedClaim
	var vectorRanked []rankedClaim
	var conflicts []Claim

	queryTokens := contentTokens(query.Text)
	subjSet := make(map[string]bool, len(query.Subjects))
	for _, sub := range query.Subjects {
		subjSet[canonicalText(sub)] = true
	}

	for _, c := range s.claims {
		if !matchesScope(c.Scope, query.Scope) {
			continue
		}
		if c.Trust < query.MinTrust {
			continue
		}
		if !matchesBiTemporal(*c, query.AsOf) {
			continue
		}
		if len(subjSet) > 0 && !subjSet[c.SubjectCanonical] {
			continue
		}
		if c.Status == ClaimConflict {
			if query.IncludeConflicts {
				conflicts = append(conflicts, *c)
			}
			continue
		}
		if c.Status != ClaimActive {
			continue
		}

		lex := lexicalMatchScore(*c, queryTokens, subjSet)
		if query.Text == "" || lex > 0 || subjSet[c.SubjectCanonical] {
			lexical = append(lexical, rankedClaim{claim: c, score: lex + float64(c.Trust)/100.0})
		}
		if len(query.Embedding) > 0 && len(c.Embedding) == len(query.Embedding) {
			cos := cosineSim(query.Embedding, c.Embedding)
			if cos > 0 {
				vectorRanked = append(vectorRanked, rankedClaim{claim: c, score: cos})
			}
		}
	}

	sort.Slice(lexical, func(i, j int) bool { return lexical[i].score > lexical[j].score })
	sort.Slice(vectorRanked, func(i, j int) bool { return vectorRanked[i].score > vectorRanked[j].score })

	rrf := make(map[string]*rankedClaim)
	const kRRF = 60.0
	for idx, item := range lexical {
		rc, ok := rrf[item.claim.ID]
		if !ok {
			rc = &rankedClaim{claim: item.claim}
			rrf[item.claim.ID] = rc
		}
		rc.score += 1.0 / (kRRF + float64(idx))
	}
	for idx, item := range vectorRanked {
		rc, ok := rrf[item.claim.ID]
		if !ok {
			rc = &rankedClaim{claim: item.claim}
			rrf[item.claim.ID] = rc
		}
		rc.score += 1.0 / (kRRF + float64(idx))
	}

	fused := make([]rankedClaim, 0, len(rrf))
	for _, rc := range rrf {
		fused = append(fused, *rc)
	}
	sort.Slice(fused, func(i, j int) bool { return fused[i].score > fused[j].score })
	if len(fused) > limit {
		fused = fused[:limit]
	}

	claims := make([]Claim, len(fused))
	for i := range fused {
		claims[i] = *fused[i].claim
	}

	return RecallBundle{
		Claims:    claims,
		Conflicts: conflicts,
	}, nil
}

// RevokeEvidence marks a Tier 0 artifact revoked and cascades STALE to derived Tier 1 claims.
func (s *InMemoryStore) RevokeEvidence(_ context.Context, scope arandu.Scope, evidenceID, revokingEvidenceID string) (InvalidationReport, error) {
	if err := scope.Validate(); err != nil {
		return InvalidationReport{}, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()

	evKey := scopedKey(scope.TenantID, evidenceID)
	ev, ok := s.evidence[evKey]
	if !ok || (scope.SpaceID != "" && ev.Scope.SpaceID != scope.SpaceID) {
		return InvalidationReport{}, fmt.Errorf("%w: evidence %q not found for tenant %q", arandu.ErrNotFound, evidenceID, scope.TenantID)
	}
	if revokingEvidenceID == "" {
		revokingEvidenceID = "revoked"
	}
	ev.RevokedBy = revokingEvidenceID

	now := time.Now().UTC()
	report := InvalidationReport{EvidenceID: evidenceID}

	for _, c := range s.claims {
		if !matchesScope(c.Scope, scope) || c.Proof.EvidenceID != evidenceID {
			continue
		}
		if c.Status == ClaimActive || c.Status == ClaimConflict {
			t := now
			c.ValidUntil = &t
			c.Status = ClaimStale
			c.SupersededByID = revokingEvidenceID
			report.RevokedClaimIDs = append(report.RevokedClaimIDs, c.ID)
		}
	}
	return report, nil
}

var (
	_ EpistemicStore   = (*InMemoryStore)(nil)
	_ CitationRecorder = (*InMemoryStore)(nil)
	_ DigestSink       = (*InMemoryStore)(nil)
)
