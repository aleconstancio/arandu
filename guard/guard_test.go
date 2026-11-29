package guard_test

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/aleconstancio/arandu"
	"github.com/aleconstancio/arandu/guard"
)

func TestIFCGateBlocksOrEscalatesTaintedPrivilegedTool(t *testing.T) {
	req := arandu.GateRequest{
		Action:       "tool.execute",
		SessionTrust: arandu.TrustUntrustedExternal,
		Tool:         &arandu.ToolDefinition{Name: "send_email", Privilege: arandu.PrivilegePrivileged},
	}

	interactive := &guard.IFCGate{Unattended: false}
	dec, err := interactive.Evaluate(context.Background(), req)
	if err != nil {
		t.Fatal(err)
	}
	if dec.Kind != arandu.DecisionRequireHuman {
		t.Fatalf("got %s, want require_human", dec.Kind)
	}

	unattended := &guard.IFCGate{Unattended: true}
	dec, err = unattended.Evaluate(context.Background(), req)
	if err != nil {
		t.Fatal(err)
	}
	if dec.Kind != arandu.DecisionBlock {
		t.Fatalf("got %s, want block", dec.Kind)
	}

	// Read-only tools stay allowed even when tainted.
	req.Tool.Privilege = arandu.PrivilegeReadOnly
	dec, _ = interactive.Evaluate(context.Background(), req)
	if dec.Kind != arandu.DecisionAllow {
		t.Fatalf("got %s, want allow for read-only", dec.Kind)
	}

	// Zero SessionTrust must fail closed on privileged tools.
	zeroReq := arandu.GateRequest{
		Action:       "tool.execute",
		SessionTrust: 0,
		Tool:         &arandu.ToolDefinition{Name: "send_email", Privilege: arandu.PrivilegePrivileged},
	}
	dec, _ = interactive.Evaluate(context.Background(), zeroReq)
	if dec.Kind != arandu.DecisionRequireHuman {
		t.Fatalf("zero trust got %s, want require_human", dec.Kind)
	}
}

func TestChainPrecedenceBlockOverRequireHuman(t *testing.T) {
	chain := &guard.Chain{
		Gates: []arandu.Gate{
			&guard.IFCGate{Unattended: false},
			&guard.PolicyGate{Rules: map[string]guard.RuleAction{"send_email": guard.RuleDeny}},
		},
	}
	dec, err := chain.Evaluate(context.Background(), arandu.GateRequest{
		Action:       "tool.execute",
		SessionTrust: arandu.TrustUntrustedExternal,
		Tool:         &arandu.ToolDefinition{Name: "send_email", Privilege: arandu.PrivilegePrivileged},
	})
	if err != nil {
		t.Fatal(err)
	}
	if dec.Kind != arandu.DecisionBlock {
		t.Fatalf("got %s, want block (Block must beat RequireHuman)", dec.Kind)
	}
}

func TestCatalogA2UIRejectsUnknownAndScriptProps(t *testing.T) {
	cat := guard.NewCatalog(
		guard.ComponentSpec{Type: "Card", AllowedProps: []string{"title"}, RequiredProps: []string{"title"}, AllowChildren: true},
		guard.ComponentSpec{Type: "Button", AllowedProps: []string{"label", "href"}, RequiredProps: []string{"label"}},
	)

	bad := arandu.UISurface{
		SurfaceID: "s1",
		Components: []arandu.UIComponent{
			{
				ID:    "c1",
				Type:  "Card",
				Props: json.RawMessage(`{"title":"Ok"}`),
				Children: []arandu.UIComponent{
					{ID: "b1", Type: "Button", Props: json.RawMessage(`{"label":"Go","href":"javascript:alert(1)"}`)},
					{ID: "x1", Type: "RawHTML"},
				},
			},
		},
	}

	violations := cat.Validate(bad)
	if len(violations) != 2 {
		t.Fatalf("expected 2 violations, got %d: %+v", len(violations), violations)
	}
}

func TestAESGCMTokenVaultSealUnsealAndCrossTenantAAD(t *testing.T) {
	ctx := context.Background()
	key := make([]byte, 32)
	for i := range key {
		key[i] = byte(i + 1)
	}
	vault, err := guard.NewAESGCMTokenVault(key)
	if err != nil {
		t.Fatalf("NewAESGCMTokenVault: %v", err)
	}

	anon := guard.NewAnonymizer(nil)
	masked, tm := anon.AnonymizePII("Client email: alice@example.com, CPF: 123.456.789-00")
	if masked == "Client email: alice@example.com, CPF: 123.456.789-00" {
		t.Fatal("expected PII to be anonymized")
	}

	sealed, err := vault.Seal(ctx, arandu.Scope{TenantID: "t1"}, "run-1", tm)
	if err != nil {
		t.Fatalf("Seal: %v", err)
	}

	unsealed, err := vault.Unseal(ctx, arandu.Scope{TenantID: "t1"}, "run-1", sealed)
	if err != nil {
		t.Fatalf("Unseal: %v", err)
	}
	if got := anon.Deanonymize(masked, unsealed); got != "Client email: alice@example.com, CPF: 123.456.789-00" {
		t.Fatalf("restored mismatch: %q", got)
	}

	// Cross-tenant or cross-run AAD mismatch must fail closed.
	if _, err := vault.Unseal(ctx, arandu.Scope{TenantID: "t2"}, "run-1", sealed); err == nil {
		t.Fatal("expected AAD mismatch error for different tenant")
	}
	if _, err := vault.Unseal(ctx, arandu.Scope{TenantID: "t1"}, "run-2", sealed); err == nil {
		t.Fatal("expected AAD mismatch error for different run")
	}
}

func TestCitationVerifier(t *testing.T) {
	ctx := context.Background()
	v := guard.NewCitationVerifier(guard.CitationConfig{
		AllowedIDs:   map[string]bool{"clm-1": true, "ev-2": true},
		MinCitations: 1,
	})

	vs, err := v.Verify(ctx, "The contract expires on Dec 31 [clm-1] per [ev-2].", nil)
	if err != nil || len(vs) != 0 {
		t.Fatalf("expected valid citations, got vs=%+v err=%v", vs, err)
	}

	vs, err = v.Verify(ctx, "Unsupported claim [clm-999].", nil)
	if err != nil || len(vs) == 0 {
		t.Fatalf("expected violation for ungrounded citation, got vs=%+v err=%v", vs, err)
	}

	vs, err = v.Verify(ctx, "No citations at all.", nil)
	if err != nil || len(vs) == 0 {
		t.Fatalf("expected violation for insufficient citations, got vs=%+v err=%v", vs, err)
	}
}
