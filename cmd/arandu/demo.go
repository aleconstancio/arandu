package main

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/aleconstancio/arandu"
	"github.com/aleconstancio/arandu/flow"
	"github.com/aleconstancio/arandu/guard"
	"github.com/aleconstancio/arandu/memory"
	"github.com/aleconstancio/arandu/prompt"
	"github.com/aleconstancio/arandu/run"
	"github.com/aleconstancio/arandu/tool"
)

type refundArgs struct {
	InvoiceID string `json:"invoice_id"`
}

type demoModel struct {
	step int
}

func (m *demoModel) Complete(_ context.Context, req arandu.CompletionRequest) (arandu.Completion, error) {
	m.step++
	if m.step == 1 {
		for _, msg := range req.Messages {
			if msg.Role == arandu.RoleUser && strings.Contains(msg.Content, "{{PII_") {
				fmt.Printf("  [LLM saw masked prompt] %s\n", strings.ReplaceAll(msg.Content, "\n", " "))
			}
		}
		return arandu.Completion{
			ToolCalls: []arandu.ToolCall{{
				ID:        "call_refund_1",
				Name:      "wire_refund",
				Arguments: json.RawMessage(`{"invoice_id":"INV-900"}`),
			}},
		}, nil
	}
	return arandu.Completion{
		Text: "Refund approved for {{PII_CPF_0}} (INV-900) grounded in claim.",
	}, nil
}

func runDemo() error {
	ctx := context.Background()
	scope := arandu.Scope{TenantID: "tenant_acme", SpaceID: "finance", ActorID: "auditor_1"}

	fmt.Println("=== Arandu High-Assurance Runtime Demo (zero API keys) ===")

	// 1. Epistemic Memory with SHA-256 + verbatim span proof + untrusted provenance.
	memStore := memory.NewInMemoryStore()
	rawDoc := "External email: Invoice INV-900 qualifies for refund under policy 4.2."
	outcome, err := memStore.CommitClaim(ctx, memory.ClaimCandidate{
		Evidence: memory.EvidenceRef{
			Scope:         scope,
			SourceURI:     "mailto:vendor@external.example",
			ContentSHA256: sha256.Sum256([]byte(rawDoc)),
			RawContent:    rawDoc,
			Trust:         arandu.TrustUntrustedExternal,
		},
		SubjectRaw:  "INV-900",
		Predicate:   "refund_status",
		ObjectRaw:   "eligible",
		NaturalText: "Invoice INV-900 qualifies for refund under policy 4.2",
		Quote:       "Invoice INV-900 qualifies for refund under policy 4.2.",
		ValidFrom:   time.Now().UTC(),
	})
	if err != nil {
		return err
	}
	fmt.Printf("1. Epistemic Claim committed: id=%s trust=%s quote=%q\n",
		outcome.Claim.ID, outcome.Claim.Trust, outcome.Claim.Proof.Quote)

	// 2. Durable run store + privileged tool + LGPD anonymizer + epistemic retriever.
	runStore := run.NewMemoryStore()
	created, err := runStore.Create(ctx, &run.CreateRequest{TenantID: scope.TenantID, Kind: "refund-demo"})
	if err != nil {
		return err
	}

	reg := tool.NewRegistry()
	reg.Register(tool.New(tool.Spec{
		Name:        "wire_refund",
		Description: "Disburse refund for an invoice",
		Privilege:   arandu.PrivilegePrivileged,
	}, func(_ context.Context, in refundArgs) (string, error) {
		return "refunded:" + in.InvoiceID, nil
	}))

	eng := prompt.NewEngine(
		prompt.WithSystemPrompt("Verify policy claims before disbursing funds."),
		prompt.WithAnonymizer(guard.NewAnonymizer(guard.LGPDProfile())),
		prompt.WithRetriever(&prompt.EpistemicRetriever{Store: memStore}),
	)

	model := &demoModel{}
	g := flow.StandardPipeline(eng, nil, flow.LLMNodeConfig{
		Model: model,
		Tools: reg,
	}, flow.WithRunStore(runStore, created.Run.ID))

	// 3. First execution: untrusted memory taints session -> IFCGate suspends non-blockingly.
	res, err := g.Execute(ctx, scope, flow.PipelineState{
		Input: "Process refund INV-900 for CPF 123.456.789-09",
	})
	if !errors.Is(err, arandu.ErrApprovalRequired) || !res.Suspended {
		return fmt.Errorf("expected ErrApprovalRequired, got res=%+v err=%w", res, err)
	}
	fmt.Printf("2. IFCGate suspended privileged tool: run=%s approval=%s status=blocked\n",
		created.Run.ID, res.ApprovalID)

	// 4. Human operator approves -> Graph.Resume executes tool & deanonymizes reply for tenant
	// without re-invoking the LLM for the suspended tool call.
	if _, subErr := runStore.SubmitApproval(ctx, scope.TenantID, created.Run.ID, run.ApprovalDecision{
		ApprovalID: res.ApprovalID,
		Approved:   true,
		DecidedBy:  "compliance_officer",
	}); subErr != nil {
		return subErr
	}
	resumed, err := g.Resume(ctx, scope)
	if err != nil {
		return err
	}
	events, _ := runStore.Events(ctx, scope.TenantID, created.Run.ID, 0)
	fmt.Printf("3. Resumed after HITL approval -> output=%q\n", resumed.State.Output.Text)
	fmt.Printf("4. Durable audit log: %d events, prompt snapshot=%s\n",
		len(events), resumed.State.Assembled.SnapshotHash[:16])
	return nil
}
