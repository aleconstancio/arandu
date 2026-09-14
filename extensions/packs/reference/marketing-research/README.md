# Marketing Research Domain Pack

The reference pack for Arandu's marketing vertical. The fourth vertical
to ship on the Domain Pack contract.

## Layout

```
marketing-research/
├── pack.yaml
├── personas/researcher.yaml                 # 1 identity, 3 overlays (formal/casual/technical)
├── tools/{web-search,pdf-ingest,cite}.yaml
├── blueprints/maat/research.yaml            # 5 layers + strict grounding
├── prompts/system-base.md
└── evals/fixtures/{brand-voice,synthesis}.jsonl
```

## Design Notes

- **Three voice overlays** (formal/casual/technical) for the same research
  task — proves the persona-overlays-on-same-identity pattern scales.
- **Strict citation discipline.** Every claim cites `[src:id]`. Reports
  end with a one-line Confidence statement.
- **No opinions.** When asked for an opinion (e.g. "will the launch
  succeed?"), the agent must refuse to speculate and reframe as
  evidence-based confidence.
