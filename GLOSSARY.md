# Arandu Glossary

> Vocabulary of the agent framework. Implementation detail lives in
> `docs/specs/`; this file is only the shared language.

| Term | Definition |
|---|---|
| **Agent** | An orchestrated pipeline run with input, persona, context, tools and output. Not the daemon and not the HTTP server. |
| **Pipeline** | The deterministic 7-stage chain `ingest → classify → retrieve → persona → gate → generate → validate`. |
| **Stage** | One pipeline step implementing an interface (`Ingester`, `Classifier`, `ContextAssembler`, `PersonaSelector`, `Gater`, `Generator`, `Validator`). |
| **Pipeline State** | The typed state passed between stages; checkpointable and replayable. |
| **Persona** | The identity plus overlays that shape generation, resolved by the `PersonaSelector`. |
| **Gate** | The decision whether to proceed (policy, budget or safety), returning `GateResult` / `Gated`. |
| **Context Engineering** | Retrieval, deduplication, budget allocation, gating, anonymization and rendering before generation. |
| **Memory Tier** | Working → Episodic → Semantic → Procedural. Units are compiled, decayed and recalled across tiers. |
| **Memory Unit** | The atomic memory record with segment, compile and decay metadata. |
| **Structural Retrieval** | Memory search by structural similarity in addition to semantic similarity; consumes `Correspondence` records. |
| **Correspondence** | A cross-domain structural isomorphism found by the Correspondence Engine (JEV / TypeSafe). |
| **Domain Pack** | Declarative YAML configuration for an agent domain (schema, eval, CLI). It configures behavior; it does not execute arbitrary code. |
| **Provider** | An LLM or social backend implementing a registry interface (Gemini, OpenRouter, Telegram, Bluesky, Twitter). |
| **Gateway** | Structured output plus the multi-round tool-execution loop against an LLM provider. |
| **Tool** | A callable capability exposed to the model through the gateway. |
| **MCP** | Model Context Protocol adapter for external tool servers. |
| **Session** | Persisted conversation state under `behavior/session`. |
| **Learning** | The out-of-band observation → dispatcher → executor flow; it never blocks the response pipeline. |
| **Behavior** | The layer above the engine: identity, session, persona, learning, compaction and sharing. |
| **Domain** | The pure type package at `domain/`; zero project imports. |
| **VCR** | Recorded provider cassettes used for deterministic tests; no real LLM calls in CI. |
| **Agentd** | The production daemon application at `apps/agentd`. |
| **Arandu SDK** | The embeddable HTTP server package at `arandu/`. |
