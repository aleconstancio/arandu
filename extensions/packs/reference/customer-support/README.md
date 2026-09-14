# Customer Support Domain Pack

The reference pack for Arandu's customer support vertical. Demonstrates that
a new domain can be shipped entirely as data — no Go code required for the
persona, tool specs, blueprint, or evals.

## Layout

```
customer-support/
├── pack.yaml
├── personas/triage-agent.yaml         # 1 identity, 3 overlays (friendly/escalation/abusive)
├── tools/{ticket-lookup,kb-search,escalate}.yaml
├── blueprints/maat/support.yaml        # system/persona/ticket/kb/account layers + grounding
├── prompts/system-base.md
└── evals/fixtures/{triage,escalation}.jsonl
```

## Use

```go
p, err := pack.LoadFromDir(ctx, "domains/customer-support")
if err != nil { log.Fatal(err) }

p.DefaultPersona()  // triage-agent (core identity)
p.DefaultBlueprint() // support-triage (with grounding rule)
p.Tools             // ticket-lookup, kb-search, escalate
```

## Design Notes

- **Grounding is strict.** Every reply must cite `[kb:id]` or `[ticket:id]`.
  This is enforced in the blueprint's `grounding` rule and asserted in
  every eval fixture.
- **Three overlays for tone.** `friendly` (default), `escalation` (handoff
  to human), `abusive` (de-escalation when the customer is hostile).
- **Refund threshold.** The system prompt requires human escalation for
  refunds over $100. This is a policy, not a tool call — implement in
  the consumer's `EscalateHandler`.
