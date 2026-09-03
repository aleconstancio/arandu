package legal

import (
	"context"
	"testing"

	"github.com/aleconstancio/arandu/v2/engine/core/prompt/promptcore"
)

func TestConflictGate_NoFalsePositives(t *testing.T) {
	gate := &ConflictOfInterestGate{}

	// Normal legal document should pass without false positives
	lc := &LegalContext{
		TenantID: "tenant-123",
		ItemID:   "item-456",
	}
	ctx := ContextWithLegal(context.Background(), lc)

	items := map[string][]promptcore.ContextItem{
		"statute_knowledge": {
			{Content: "O Código de Processo Civil estabelece as normas processuais civis."},
		},
		"jurisprudência": {
			{Content: "O Tribunal de Justiça decidiu que a parte autora tem razão."},
		},
	}

	result, err := gate.Check(ctx, items)
	if err != nil {
		t.Fatalf("Check() error = %v", err)
	}
	if result.Status != promptcore.GatePass {
		t.Errorf("Status = %q, want %q (false positive on normal legal text)", result.Status, promptcore.GatePass)
	}
}

func TestConflictGate_DetectsExplicitConflict(t *testing.T) {
	gate := &ConflictOfInterestGate{}

	lc := &LegalContext{
		TenantID: "tenant-123",
		ItemID:   "item-456",
	}
	ctx := ContextWithLegal(context.Background(), lc)

	items := map[string][]promptcore.ContextItem{
		"client_context": {
			{Content: "Advogado representa autor e réu no mesmo processo. Mesmo advogado para ambas as partes."},
		},
	}

	result, err := gate.Check(ctx, items)
	if err != nil {
		t.Fatalf("Check() error = %v", err)
	}
	if result.Status != promptcore.GateModify {
		t.Errorf("Status = %q, want %q (should detect explicit conflict)", result.Status, promptcore.GateModify)
	}
}

func TestLGPDGate_DetectsPII(t *testing.T) {
	// With nil checker, PII detection still works but passes with warning
	gate := NewLGPDConsentGate(nil)

	lc := &LegalContext{
		TenantID:       "tenant-123",
		OrganizationID: "org-456",
	}
	ctx := ContextWithLegal(context.Background(), lc)

	items := map[string][]promptcore.ContextItem{
		"client_context": {
			{Content: "O CPF do cliente é 123.456.789-00 e o email é cliente@exemplo.com.br."},
		},
	}

	result, err := gate.Check(ctx, items)
	if err != nil {
		t.Fatalf("Check() error = %v", err)
	}
	// With nil checker, PII is detected but passes with warning (no consent check possible)
	if result.Status != promptcore.GatePass {
		t.Errorf("Status = %q, want %q (PII detected but no checker = pass with warning)", result.Status, promptcore.GatePass)
	}
	if result.Reason == "" {
		t.Error("Reason should not be empty when PII is detected")
	}
}

func TestLGPDGate_NoOrganization(t *testing.T) {
	// Without organization ID, PII detection triggers modify
	gate := NewLGPDConsentGate(nil)

	lc := &LegalContext{
		TenantID: "tenant-123",
		// No OrganizationID
	}
	ctx := ContextWithLegal(context.Background(), lc)

	items := map[string][]promptcore.ContextItem{
		"client_context": {
			{Content: "O CPF do cliente é 123.456.789-00."},
		},
	}

	result, err := gate.Check(ctx, items)
	if err != nil {
		t.Fatalf("Check() error = %v", err)
	}
	// Without organization, consent cannot be verified
	if result.Status != promptcore.GateModify {
		t.Errorf("Status = %q, want %q (PII without org = modify)", result.Status, promptcore.GateModify)
	}
}

func TestLGPDGate_PassesWithNoPII(t *testing.T) {
	gate := NewLGPDConsentGate(nil)

	lc := &LegalContext{
		TenantID:       "tenant-123",
		OrganizationID: "org-456",
	}
	ctx := ContextWithLegal(context.Background(), lc)

	items := map[string][]promptcore.ContextItem{
		"statute_knowledge": {
			{Content: "A LGPD regulamenta o tratamento de dados pessoais no Brasil."},
		},
	}

	result, err := gate.Check(ctx, items)
	if err != nil {
		t.Fatalf("Check() error = %v", err)
	}
	if result.Status != promptcore.GatePass {
		t.Errorf("Status = %q, want %q (no PII should pass)", result.Status, promptcore.GatePass)
	}
}

func TestJurisdictionGate_KnownTribunal(t *testing.T) {
	gate := &JurisdictionGate{}

	lc := &LegalContext{
		TenantID:     "tenant-123",
		Jurisdiction: "TJSP",
	}
	ctx := ContextWithLegal(context.Background(), lc)

	result, err := gate.Check(ctx, nil)
	if err != nil {
		t.Fatalf("Check() error = %v", err)
	}
	if result.Status != promptcore.GatePass {
		t.Errorf("Status = %q, want %q (known tribunal should pass)", result.Status, promptcore.GatePass)
	}
}

func TestJurisdictionGate_UnknownTribunal(t *testing.T) {
	gate := &JurisdictionGate{}

	lc := &LegalContext{
		TenantID:     "tenant-123",
		Jurisdiction: "TRIBUNAL_DESCONHECIDO",
	}
	ctx := ContextWithLegal(context.Background(), lc)

	result, err := gate.Check(ctx, nil)
	if err != nil {
		t.Fatalf("Check() error = %v", err)
	}
	if result.Status != promptcore.GateModify {
		t.Errorf("Status = %q, want %q (unknown tribunal should modify)", result.Status, promptcore.GateModify)
	}
}

func TestJurisdictionGate_EmptyJurisdiction(t *testing.T) {
	gate := &JurisdictionGate{}

	lc := &LegalContext{
		TenantID: "tenant-123",
	}
	ctx := ContextWithLegal(context.Background(), lc)

	result, err := gate.Check(ctx, nil)
	if err != nil {
		t.Fatalf("Check() error = %v", err)
	}
	if result.Status != promptcore.GatePass {
		t.Errorf("Status = %q, want %q (empty jurisdiction should pass)", result.Status, promptcore.GatePass)
	}
}
