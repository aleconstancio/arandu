// Package legal provides legal-domain extensions for the Arandu framework.
//
// Deprecated: legal-domain code belongs to Vico's pack, not the Arandu core.
// This package remains for v2.x compatibility and will be removed in v3. Do
// not add new legal logic here.
//
// It implements the context.WithValue pattern for passing legal-domain metadata
// (tenant, item, jurisdiction, process number) through the pipeline without
// modifying core Arandu interfaces.
//
// Usage:
//
//	lc := &legal.LegalContext{
//	    TenantID:      "tenant-123",
//	    ItemID:        "item-456",
//	    Jurisdiction:  "TJSP",
//	    ProcessNumber: "0001234-56.2024.8.26.0001",
//	}
//	ctx = legal.ContextWithLegal(ctx, lc)
//
// In tools/handlers:
//
//	lc, ok := legal.LegalFromContext(ctx)
//	if !ok {
//	    return error("legal context required")
//	}
//	// Use lc.TenantID, lc.ItemID, etc.
package legal
