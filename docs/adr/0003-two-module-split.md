# ADR 0003 — Two modules: the façade and the engine

- **Status:** accepted
- **Date:** 2026-11-11
- **Decision-Ref:** D2

## Context

ADR 0002 chose an import-boundary test instead of a module split, on cost
grounds: a split would churn 26 deep imports in Vico and require coordinating
two releases for a single real consumer.

That reasoning optimised effort, not leverage. A test **detects** a violation;
the compiler **prevents** it. More importantly, with one module, the engine's
release cadence and the façade's are the same thing: Vico cannot take a façade
fix without also taking every engine change, and the engine cannot move without
threatening its only consumer.

The boundary test stays — it becomes a regression guard for the rules a module
split cannot express (no product import, no `extensions/legal` leak).

## Decision

Split into **two** modules, not five:

- `github.com/urupedev/arandu/v2` — the façade (`arandu/`), `domain/`, and the
  documented extension points. The contract.
- `github.com/urupedev/arandu/v2/engine` — pipeline, gateway, prompt, memory,
  providers, behaviour, infrastructure. The implementation.

Rules:

- Consumers import the root module and `domain/`. Deep engine imports require an
  explicit dependency on the `engine` module, which is visible in `go.mod` and
  therefore reviewable.
- `extensions/legal` moves out of the engine entirely (ADR 0002); it does not
  become a third module.
- No `go.work` in production checkouts. Local development may use one, and CI
  must run with `GOWORK=off` to prove the published modules resolve.
- Both modules share one tag series (`v2.x.y`), released together. Version skew
  between the two is a bug, not a feature.

## Consequences

- A façade fix ships without forcing engine adoption, and vice versa.
- The 26 deep imports in Vico become an explicit `engine` module requirement —
  a visible, greppable decision rather than an implicit one.
- Release automation must tag two modules; the stack manifest (ADR 0009) pins
  them as one set so products never see the seam.

## Kill criterion

If two modules force consumers to upgrade both anyway on every release — that
is, if no façade-only release ever ships — the split adds ceremony without
leverage. In that case collapse back to one module and keep the boundary test.
