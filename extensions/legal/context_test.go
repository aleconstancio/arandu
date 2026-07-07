package legal

import (
	"context"
	"testing"
)

func TestLegalContextRoundTrip(t *testing.T) {
	lc := &LegalContext{
		TenantID:       "tenant-123",
		ItemID:         "item-456",
		OrganizationID: "org-789",
		Jurisdiction:   "TJSP",
		ProcessNumber:  "0001234-56.2024.8.26.0001",
	}

	ctx := ContextWithLegal(context.Background(), lc)

	got, ok := LegalFromContext(ctx)
	if !ok {
		t.Fatal("LegalFromContext returned false, want true")
	}
	if got.TenantID != lc.TenantID {
		t.Errorf("TenantID = %q, want %q", got.TenantID, lc.TenantID)
	}
	if got.ItemID != lc.ItemID {
		t.Errorf("ItemID = %q, want %q", got.ItemID, lc.ItemID)
	}
	if got.Jurisdiction != lc.Jurisdiction {
		t.Errorf("Jurisdiction = %q, want %q", got.Jurisdiction, lc.Jurisdiction)
	}
}

func TestLegalFromContext_Missing(t *testing.T) {
	got, ok := LegalFromContext(context.Background())
	if ok {
		t.Fatal("LegalFromContext returned true, want false")
	}
	if got != nil {
		t.Errorf("got = %v, want nil", got)
	}
}

func TestMustLegalFromContext_Panics(t *testing.T) {
	defer func() {
		if r := recover(); r == nil {
			t.Fatal("MustLegalFromContext did not panic")
		}
	}()
	MustLegalFromContext(context.Background())
}
