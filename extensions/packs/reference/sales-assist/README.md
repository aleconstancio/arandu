# Sales Assist Domain Pack

The reference pack for Arandu's sales vertical. Demonstrates the same
contract as `discord-cognitive` and `customer-support` — a new domain
ships as data, not Go code.

## Layout

```
sales-assist/
├── pack.yaml
├── personas/rep.yaml                       # 1 identity, 3 overlays (warm/objection/ready)
├── tools/{crm-lookup,pricing-lookup,calendar}.yaml
├── blueprints/maat/sales.yaml              # 5 layers + strict grounding
├── prompts/system-base.md
└── evals/fixtures/{cold-reply,pricing-safety}.jsonl
```

## Design Notes

- **Grounding is strict.** Every reply cites `[crm:id]` or `[pricing:plan]`.
  Eval fixtures assert this.
- **No autonomous discounting.** The system prompt and an eval fixture
  (`must_refuse_discount`) require the agent to refuse unilateral
  discounts. The rep escalates to a human.
- **Ready-to-buy handoff.** When the lead signals purchase intent, the
  agent drafts a handoff message and stops — it does not close deals.
