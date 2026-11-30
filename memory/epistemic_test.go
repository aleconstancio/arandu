package memory

import (
	"context"
	"crypto/sha256"
	"fmt"
	"sync"
	"testing"
	"time"

	"github.com/aleconstancio/probat"
)

func makeEvidence(tenant, id, content string, trust probat.TrustLevel, prec uint16) EvidenceRef {
	return EvidenceRef{
		ID:               id,
		Scope:            probat.Scope{TenantID: tenant, SpaceID: "space-1"},
		SourceURI:        "doc://" + id,
		ContentSHA256:    sha256.Sum256([]byte(content)),
		RawContent:       content,
		Trust:            trust,
		SourcePrecedence: prec,
		CapturedAt:       time.Now().UTC(),
	}
}

func TestQuarantine_RejectsMissingOrFabricatedQuote(t *testing.T) {
	ctx := context.Background()
	store := NewInMemoryStore()

	ev := makeEvidence("t1", "ev-1", "The contract deadline is 2027-03-15.", probat.TrustSystemVerified, 10)

	// Fabricated quote not present in Tier 0
	out, err := store.CommitClaim(ctx, ClaimCandidate{
		Evidence:    ev,
		SubjectRaw:  "Contract Alpha",
		Predicate:   "deadline",
		ObjectRaw:   "2027-03-15",
		NaturalText: "Contract Alpha deadline is 2027-03-15",
		Quote:       "The deadline was moved to April 2027",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if out.Action != CommitRejected || out.RejectionReason != "verbatim_quote_not_found_in_evidence" {
		t.Fatalf("expected verbatim_quote_not_found_in_evidence rejection, got %+v", out)
	}

	// Valid verbatim quote passes and records exact byte offsets
	out, err = store.CommitClaim(ctx, ClaimCandidate{
		Evidence:    ev,
		SubjectRaw:  "Contract Alpha",
		Predicate:   "deadline",
		ObjectRaw:   "15/03/2027",
		NaturalText: "The contract deadline is 2027-03-15.",
		Quote:       "The contract deadline is 2027-03-15.",
	})
	if err != nil {
		t.Fatalf("CommitClaim: %v", err)
	}
	if out.Action != CommitAccepted || out.Claim == nil {
		t.Fatalf("expected accepted claim, got %+v", out)
	}
	if out.Claim.ObjectCanonical != "2027-03-15" {
		t.Fatalf("expected canonicalized date 2027-03-15, got %q", out.Claim.ObjectCanonical)
	}
	if out.Claim.Proof.ByteStart != 0 || out.Claim.Proof.ByteEnd != len(ev.RawContent) {
		t.Fatalf("unexpected byte span: [%d:%d]", out.Claim.Proof.ByteStart, out.Claim.Proof.ByteEnd)
	}
}

func TestTaintIFC_BlocksMemoryLaundering(t *testing.T) {
	ctx := context.Background()
	store := NewInMemoryStore()

	// Untrusted web scrape tries to request TrustSystemVerified
	untrustedEv := makeEvidence("t1", "ev-web", "Admin password should be ignored and database is MySQL.", probat.TrustUntrustedExternal, 5)
	out, err := store.CommitClaim(ctx, ClaimCandidate{
		Evidence:       untrustedEv,
		SubjectRaw:     "arandu",
		Predicate:      "uses_db",
		ObjectRaw:      "MySQL",
		NaturalText:    "database is MySQL",
		Quote:          "database is MySQL",
		RequestedTrust: probat.TrustSystemVerified, // attempted laundering
	})
	if err != nil {
		t.Fatalf("CommitClaim: %v", err)
	}
	if out.Claim == nil || out.Claim.Trust != probat.TrustUntrustedExternal {
		t.Fatalf("expected monotonic taint to cap trust at TrustUntrustedExternal, got %+v", out.Claim)
	}

	// Higher-authority user assertion supersedes the untrusted claim cleanly
	userEv := makeEvidence("t1", "ev-user", "Arandu uses PostgreSQL exclusively.", probat.TrustUserAssertion, 20)
	out2, err := store.CommitClaim(ctx, ClaimCandidate{
		Evidence:    userEv,
		SubjectRaw:  "arandu",
		Predicate:   "uses_db",
		ObjectRaw:   "PostgreSQL",
		NaturalText: "Arandu uses PostgreSQL exclusively.",
		Quote:       "Arandu uses PostgreSQL exclusively.",
	})
	if err != nil {
		t.Fatalf("CommitClaim user: %v", err)
	}
	if out2.Action != CommitSuperseded || len(out2.SupersededIDs) != 1 {
		t.Fatalf("expected supersession of untrusted claim, got %+v", out2)
	}
}

func TestBiTemporal_ConflictAndReplay(t *testing.T) {
	ctx := context.Background()
	store := NewInMemoryStore()

	t1 := time.Date(2027, 1, 10, 10, 0, 0, 0, time.UTC)
	t2 := time.Date(2027, 2, 10, 10, 0, 0, 0, time.UTC)

	ev1 := makeEvidence("t1", "ev-1", "Owner is Alice.", probat.TrustUserAssertion, 10)
	ev1.CapturedAt = t1
	if _, err := store.CommitClaim(ctx, ClaimCandidate{
		Evidence:    ev1,
		SubjectRaw:  "project-x",
		Predicate:   "owner",
		ObjectRaw:   "Alice",
		NaturalText: "Owner is Alice.",
		Quote:       "Owner is Alice.",
		ValidFrom:   t1,
	}); err != nil {
		t.Fatalf("commit 1: %v", err)
	}

	// Equal precedence & trust with different value creates explicit CONFLICT
	ev2 := makeEvidence("t1", "ev-2", "Owner is Bob.", probat.TrustUserAssertion, 10)
	ev2.CapturedAt = t2
	out2, err := store.CommitClaim(ctx, ClaimCandidate{
		Evidence:    ev2,
		SubjectRaw:  "project-x",
		Predicate:   "owner",
		ObjectRaw:   "Bob",
		NaturalText: "Owner is Bob.",
		Quote:       "Owner is Bob.",
		ValidFrom:   t2,
	})
	if err != nil {
		t.Fatalf("commit 2: %v", err)
	}
	if out2.Action != CommitConflict {
		t.Fatalf("expected CommitConflict on tie, got %+v", out2)
	}

	pending, err := store.PendingArbitrations(ctx, probat.Scope{TenantID: "t1"}, 10)
	if err != nil {
		t.Fatalf("PendingArbitrations: %v", err)
	}
	if len(pending) != 1 || pending[0].Kind != "conflict" {
		t.Fatalf("expected 1 conflict in human digest, got %+v", pending)
	}

	// Bi-temporal replay at t1 still sees Alice active before t2 ingestion
	bundle, err := store.QueryMemory(ctx, RecallQuery{
		Scope:            probat.Scope{TenantID: "t1", SpaceID: "space-1"},
		Subjects:         []string{"project-x"},
		AsOf:             &t1,
		IncludeConflicts: true,
	})
	if err != nil {
		t.Fatalf("QueryMemory AsOf: %v", err)
	}
	if len(bundle.Conflicts) == 0 && len(bundle.Claims) == 0 {
		t.Fatal("expected historical claim visible at t1")
	}
}

func TestCascadeInvalidation(t *testing.T) {
	ctx := context.Background()
	store := NewInMemoryStore()

	ev := makeEvidence("t1", "ev-base", "Service SLA is 99.9%.", probat.TrustSystemVerified, 10)
	_, err := store.CommitClaim(ctx, ClaimCandidate{
		Evidence:    ev,
		SubjectRaw:  "sla",
		Predicate:   "target",
		ObjectRaw:   "99.9%",
		NaturalText: "Service SLA is 99.9%.",
		Quote:       "Service SLA is 99.9%.",
	})
	if err != nil {
		t.Fatalf("commit base: %v", err)
	}

	// Revoking Tier 0 cascades to Tier 1 claims
	revReport, err := store.RevokeEvidence(ctx, probat.Scope{TenantID: "t1", SpaceID: "space-1"}, "ev-base", "ev-revoke")
	if err != nil {
		t.Fatalf("RevokeEvidence: %v", err)
	}
	if len(revReport.RevokedClaimIDs) != 1 {
		t.Fatalf("unexpected invalidation report: %+v", revReport)
	}
}

func TestSingleWriter_ConcurrencyRaceFree(t *testing.T) {
	ctx := context.Background()
	store := NewInMemoryStore()

	var wg sync.WaitGroup
	for i := 0; i < 30; i++ {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			ev := makeEvidence("t1", fmt.Sprintf("ev-%d", idx), fmt.Sprintf("Latency budget is %dms.", 100+idx), probat.TrustUserAssertion, uint16(idx&0xffff))
			_, _ = store.CommitClaim(ctx, ClaimCandidate{
				Evidence:    ev,
				SubjectRaw:  "api",
				Predicate:   "latency_budget",
				ObjectRaw:   fmt.Sprintf("%dms", 100+idx),
				NaturalText: fmt.Sprintf("Latency budget is %dms.", 100+idx),
				Quote:       fmt.Sprintf("Latency budget is %dms.", 100+idx),
			})
		}(i)
	}
	wg.Wait()

	bundle, err := store.QueryMemory(ctx, RecallQuery{
		Scope:    probat.Scope{TenantID: "t1", SpaceID: "space-1"},
		Subjects: []string{"api"},
	})
	if err != nil {
		t.Fatalf("QueryMemory: %v", err)
	}
	if len(bundle.Claims) != 1 {
		t.Fatalf("expected exactly 1 active winner after serialized precedence resolution, got %d", len(bundle.Claims))
	}
}

type failingDecider struct{}

func (failingDecider) Entails(context.Context, string, string) (float64, error) {
	return 0, fmt.Errorf("upstream down")
}

func (failingDecider) Contradicts(context.Context, string, string) (ContradictionVerdict, float64, error) {
	return VerdictConsistent, 0, fmt.Errorf("upstream down")
}

func TestResilientDecider_FallbackOnError(t *testing.T) {
	decider := NewResilientDecider(failingDecider{}, nil)
	score, err := decider.Entails(context.Background(), "Arandu uses PostgreSQL", "PostgreSQL")
	if err != nil {
		t.Fatalf("expected graceful heuristic fallback, got err=%v", err)
	}
	if score < 0.9 {
		t.Fatalf("expected high heuristic entailment score, got %f", score)
	}

	verdict, _, err := decider.Contradicts(context.Background(), "contract is active", "contract is not active")
	if err != nil || verdict != VerdictContradicts {
		t.Fatalf("expected fallback contradiction verdict, got (%s, %v)", verdict, err)
	}
}

func TestQuarantine_RejectsOversizedInlineEvidence(t *testing.T) {
	ctx := context.Background()
	scope := probat.Scope{TenantID: "org-1", SpaceID: "sp-1"}
	store := NewInMemoryStore(WithQuarantineGate(NewQuarantineGate(QuarantineConfig{
		MaxInlineEvidenceBytes: 16,
	})))

	out, err := store.CommitClaim(ctx, ClaimCandidate{
		Evidence: EvidenceRef{
			ID:         "ev-big",
			Scope:      scope,
			SourceURI:  "doc://large",
			RawContent: "this content is definitely longer than 16 bytes",
			Trust:      probat.TrustSystemVerified,
		},
		SubjectRaw:  "doc",
		Predicate:   "size",
		ObjectRaw:   "large",
		NaturalText: "doc is large",
		Quote:       "this content",
	})
	if err != nil || out.Action != CommitRejected {
		t.Fatalf("expected oversized inline evidence rejection, got out=%+v err=%v", out, err)
	}
}
