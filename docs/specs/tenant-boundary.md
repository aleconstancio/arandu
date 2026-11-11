# Tenant and Boundary Contract

> Status: living. Phase 0 defines the contract; Phase 1 moves consumers.

## Audit findings (2026-11-06)

- `arandu/config.go:42-43` defines `DefaultOrganizationID = "default"`.
- `arandu/server.go`, `stream.go` and `cost_handler.go` use that constant in
  every handler, so HTTP requests are effectively single-tenant.
- `domain.MemoryUnit` had no organization field and `MemoryProvider` had no
  tenant parameter. Memory, vectors and recall were global.
- `extensions/legal/` contains ~964 LOC of Vico-specific context, personas,
  gates and tools.
- `extensions/compliance/rules.go` exposes `VicoProfile()`.
- `arandu/wire.go:259-260` switches on the literal `"vico"` compliance profile.
- Vico and Hub use Arandu in two different modes: `arandu.NewServer` (Vico) and
  internal packages (Hub). Twenty-plus subpackages are de facto public API.
- The streaming contract in `contracts/mycelium.md` is unresolved: `memory_ref`,
  `reasoning`, `usage`, SSE `id` and `seq` are not emitted.

## Contract added in Phase 0

`domain.MemoryUnit` now carries an optional `OrganizationID`.
`domain.TenantMemoryProvider` defines the tenant-scoped read/write contract:

```go
StoreForTenant(ctx, organizationID, unit)
RecallForTenant(ctx, organizationID, query, opts)
GetByTierForTenant(ctx, organizationID, tier, opts)
DeleteByIDForTenant(ctx, organizationID, id)
CountForTenant(ctx, organizationID)
```

Existing `MemoryProvider` implementations remain valid for single-tenant use.
The new interface is additive; no v2 consumer breaks.

## Remaining Phase 1 work

1. Add tenant resolution to the HTTP façade: read `X-Organization-ID` or a
   verified JWT claim, reject requests without it in multi-tenant mode.
2. Replace `DefaultOrganizationID` uses with the resolved organization; keep
   the constant only as an explicit single-tenant fallback.
3. Make session store, memory and cost/budget APIs tenant-scoped end to end.
4. Move legal context, personas, gates and tools to Vico's pack. Arandu core
   keeps only generic contracts.
5. Replace the `"vico"` compliance switch with a product-registered profile.
6. Define one public façade for hosts. Mark every other package as internal or
   freeze it under a compatibility policy.
7. Emit the streaming contract (`id`, `seq`, `usage`, `reasoning`, `memory_ref`)
   or explicitly remove those promises from Mycelium's contract.

## Rules

- Arandu core never names a vertical product.
- A request without a resolved organization is invalid in multi-tenant mode.
- Memory, sessions and budgets are always scoped by organization.
- Hosts may import the façade and documented domain types only; deep imports
  are removed in v3.
- Vico and Hub migrate at their own pace; Arandu keeps compatibility until both
  are on the façade.

## Verification

- Unit tests for tenant resolution and memory scoping.
- A two-tenant test that writes and recalls memory for both and proves isolation.
- VCR replay for providers; no real LLM calls.
- Streaming contract test with `id`/`seq` monotonicity.
