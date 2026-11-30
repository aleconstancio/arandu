package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/aleconstancio/probat"
	"github.com/aleconstancio/probat/engine"
	"github.com/aleconstancio/probat/guard"
	"github.com/aleconstancio/probat/ledger"
)

func runDemo() error {
	ctx := context.Background()
	vault := guard.NewKeyringVault()
	eng, err := engine.New(engine.WithVault(vault))
	if err != nil {
		return err
	}

	agentScope := probat.Scope{TenantID: "tenant_acme", SpaceID: "legal", ActorID: "agent_drafter"}
	partnerScope := probat.Scope{TenantID: "tenant_acme", SpaceID: "legal", ActorID: "partner_silva"}

	fmt.Println("=== Probat Verifiable Artifact & Confirmation Demo (zero API keys) ===")

	// 1. Register untrusted external evidence anchored by SHA-256.
	ev, err := eng.RegisterEvidence(ctx, probat.Evidence{
		Scope:      agentScope,
		SourceURI:  "mailto:client@example.com",
		RawContent: "Client CPF 123.456.789-09 requests urgent filing under Art. 300 CPC.",
		Trust:      probat.TrustUntrustedExternal,
	})
	if err != nil {
		return err
	}
	fmt.Printf("1. Evidence registered: id=%s sha256=%s trust=%s\n", ev.ID, ev.ContentSHA256[:12], ev.Trust)

	// 2. Commit deliverable artifact -> verifies citations, masks & seals PII under subject key.
	res, err := eng.CommitArtifact(ctx, agentScope, engine.CommitArtifactRequest{
		WorkID:       "matter-2026-01",
		Name:         "petition.md",
		Content:      fmt.Sprintf("Urgent filing for CPF 123.456.789-09 grounded in [%s].", ev.ID),
		EvidenceIDs:  []string{ev.ID},
		MinCitations: 1,
		SubjectID:    "subj-cpf-123",
	})
	if err != nil {
		return err
	}
	fmt.Printf("2. Artifact verified & sealed: id=%s v%d masked=%q\n", res.Artifact.ID, res.Artifact.Version, res.MaskedContent)

	// 3. Propose privileged filing -> IFCGate escalates due to untrusted evidence.
	dec, err := eng.Propose(ctx, agentScope, probat.Proposal{
		WorkID:      "matter-2026-01",
		Action:      "file_petition",
		Privilege:   probat.PrivilegePrivileged,
		Args:        json.RawMessage(`{"court":"TJSP","urgent":true}`),
		Artifact:    &res.Artifact,
		EvidenceIDs: []string{ev.ID},
	})
	if err != nil {
		return err
	}
	fmt.Printf("3. Proposal adjudicated: decision=%s status=%s challenge=%s\n", dec.ID, dec.Status, dec.ChallengeHash[:12])

	// 4. Separation of duties: agent cannot approve its own proposal.
	if _, selfErr := eng.Approve(ctx, agentScope, engine.ApprovalInput{
		DecisionID: dec.ID,
		Approved:   true,
	}); errors.Is(selfErr, probat.ErrSelfApproval) {
		fmt.Println("4. Self-approval blocked (proposer != approver invariant)")
	}

	// 5. Partner approves bound to exact ChallengeHash -> Ed25519-signed ledger.
	approved, err := eng.Approve(ctx, partnerScope, engine.ApprovalInput{
		DecisionID:            dec.ID,
		Approved:              true,
		ExpectedChallengeHash: dec.ChallengeHash,
		Reason:                "Verified primary email and statutory basis.",
	})
	if err != nil {
		return err
	}
	fmt.Printf("5. Partner confirmed: decision=%s status=%s by=%s\n", approved.ID, approved.Status, approved.DecidedBy)

	// 6. Export offline-verifiable AuditBundle + demonstrate LGPD crypto-shredding.
	bundle, err := eng.ExportBundle(ctx, partnerScope, "matter-2026-01")
	if err != nil {
		return err
	}
	pub := eng.Signer().(*ledger.Ed25519Signer).PublicKey()
	if err := ledger.VerifyBundle(bundle, pub); err != nil {
		return err
	}
	vault.Shred("tenant_acme", "subj-cpf-123")
	fmt.Printf("6. Offline JCS/Ed25519 bundle verified (%d entries); LGPD subject key shredded while chain stays valid!\n",
		len(bundle.Entries))
	return nil
}
