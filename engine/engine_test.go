package engine_test

import (
	"context"
	"errors"
	"testing"

	"github.com/aleconstancio/probat"
	"github.com/aleconstancio/probat/engine"
	"github.com/aleconstancio/probat/ledger"
)

func TestEngineEndToEndAndAntiTOCTOU(t *testing.T) {
	ctx := context.Background()
	eng, err := engine.New()
	if err != nil {
		t.Fatal(err)
	}
	scope := probat.Scope{TenantID: "t1", SpaceID: "legal", ActorID: "agent-1"}

	ev, err := eng.RegisterEvidence(ctx, probat.Evidence{
		Scope:      scope,
		SourceURI:  "mailto:client@example.com",
		RawContent: "Client CPF 123.456.789-09 requests filing.",
		Trust:      probat.TrustUntrustedExternal,
	})
	if err != nil {
		t.Fatal(err)
	}

	commitRes, err := eng.CommitArtifact(ctx, scope, engine.CommitArtifactRequest{
		WorkID:       "case-1",
		Name:         "petition.md",
		Content:      "Petition for CPF 123.456.789-09 grounded in [" + ev.ID + "].",
		EvidenceIDs:  []string{ev.ID},
		MinCitations: 1,
	})
	if err != nil {
		t.Fatalf("CommitArtifact: %v", err)
	}
	if commitRes.Artifact.Version != 1 {
		t.Fatalf("expected version 1, got %d", commitRes.Artifact.Version)
	}

	// Escalate privileged action due to untrusted evidence.
	dec, err := eng.Propose(ctx, scope, probat.Proposal{
		WorkID:      "case-1",
		ActorID:     "agent-1",
		Action:      "file_petition",
		Privilege:   probat.PrivilegePrivileged,
		Artifact:    &commitRes.Artifact,
		EvidenceIDs: []string{ev.ID},
	})
	if err != nil {
		t.Fatalf("Propose: %v", err)
	}
	if dec.Status != probat.DecisionEscalated {
		t.Fatalf("got status %s, want escalated", dec.Status)
	}

	// Self-approval must fail with ErrSelfApproval.
	if _, selfErr := eng.Approve(ctx, scope, engine.ApprovalInput{
		DecisionID: dec.ID,
		Approved:   true,
	}); !errors.Is(selfErr, probat.ErrSelfApproval) {
		t.Fatalf("expected ErrSelfApproval, got %v", selfErr)
	}

	// Wrong ChallengeHash must fail with ErrStaleApproval.
	partnerScope := probat.Scope{TenantID: "t1", SpaceID: "legal", ActorID: "partner-1"}
	if _, hashErr := eng.Approve(ctx, partnerScope, engine.ApprovalInput{
		DecisionID:            dec.ID,
		Approved:              true,
		ExpectedChallengeHash: "wrong-hash",
	}); !errors.Is(hashErr, probat.ErrStaleApproval) {
		t.Fatalf("expected ErrStaleApproval on hash mismatch, got %v", hashErr)
	}

	// Valid partner approval succeeds.
	approved, err := eng.Approve(ctx, partnerScope, engine.ApprovalInput{
		DecisionID:            dec.ID,
		Approved:              true,
		ExpectedChallengeHash: dec.ChallengeHash,
	})
	if err != nil || approved.Status != probat.DecisionApproved {
		t.Fatalf("Approve failed: dec=%+v err=%v", approved, err)
	}

	bundle, err := eng.ExportBundle(ctx, partnerScope, "case-1")
	if err != nil {
		t.Fatal(err)
	}
	pub := eng.Signer().(*ledger.Ed25519Signer).PublicKey()
	if err := ledger.VerifyBundle(bundle, pub); err != nil {
		t.Fatalf("VerifyBundle: %v", err)
	}
}

func TestEngineRevokedEvidenceInvalidatesPendingApproval(t *testing.T) {
	ctx := context.Background()
	eng, err := engine.New()
	if err != nil {
		t.Fatal(err)
	}
	agentScope := probat.Scope{TenantID: "t1", ActorID: "agent-1"}
	partnerScope := probat.Scope{TenantID: "t1", ActorID: "partner-1"}

	ev, err := eng.RegisterEvidence(ctx, probat.Evidence{
		Scope:      agentScope,
		SourceURI:  "statute://123",
		RawContent: "Statute text",
		Trust:      probat.TrustUntrustedExternal,
	})
	if err != nil {
		t.Fatal(err)
	}
	dec, err := eng.Propose(ctx, agentScope, probat.Proposal{
		WorkID:      "case-2",
		Action:      "wire_transfer",
		Privilege:   probat.PrivilegePrivileged,
		EvidenceIDs: []string{ev.ID},
	})
	if err != nil {
		t.Fatal(err)
	}

	// Evidence gets revoked before human approves -> approval must fail stale.
	if err := eng.RevokeEvidence(ctx, partnerScope, ev.ID, "ev-amendment"); err != nil {
		t.Fatal(err)
	}
	if _, err := eng.Approve(ctx, partnerScope, engine.ApprovalInput{
		DecisionID: dec.ID,
		Approved:   true,
	}); !errors.Is(err, probat.ErrStaleApproval) {
		t.Fatalf("expected ErrStaleApproval when evidence revoked, got %v", err)
	}
}

func TestWrapTool(t *testing.T) {
	ctx := context.Background()
	eng, err := engine.New()
	if err != nil {
		t.Fatal(err)
	}
	wrapped := engine.WrapTool(eng, "read_case", probat.PrivilegeReadOnly, func(_ context.Context, id string) (string, error) {
		return "ok:" + id, nil
	})
	out, dec, err := wrapped(ctx, probat.Scope{TenantID: "t1", ActorID: "agent-1"}, "case-3", nil, "123")
	if err != nil || out != "ok:123" || dec.Status != probat.DecisionApproved {
		t.Fatalf("unexpected WrapTool result: out=%q dec=%+v err=%v", out, dec, err)
	}
}
