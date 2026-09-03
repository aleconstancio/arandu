# prompt — Context Engineering Engine

Package `prompt` (`github.com/aleconstancio/arandu/engine/core/prompt`) is the Memory Management Unit
for LLM prompts. It assembles budgeted, grounded context from multiple sources.

**Pipeline**: retrieve → deduplicate → allocate → gate → render

## Quick Start

```go
import "github.com/aleconstancio/arandu/engine/core/prompt"

engine := prompt.NewEngine()
bp := prompt.Blueprint{
    Name: "analysis",
    Preamble: prompt.Preamble{Role: "Expert", Style: "precise"},
    Layers: []prompt.Layer{{
        Name: "documents", Priority: 100, MaxTokens: 8000,
        Retriever: &prompt.StaticRetriever{Items: []prompt.ContextItem{{
            ID: "doc-1", Content: "Case file content", Relevance: 1.0,
        }}},
    }},
    Gates: []prompt.Gate{regexGate},
}
ctx, err := engine.Assemble(context.Background(), bp, params, opts)
```

## Key Types

- `Engine` — coordinates the assembly pipeline
- `Blueprint` — declarative layer/gate/grounding config
- `Layer` — named context tier with priority, budget, retriever
- `ContextItem` — atomic unit of context with token count and relevance
- `AssembledContext` — final rendered prompt + grounding envelope

## Sub-packages

| Package | Purpose |
|---------|---------|
| `prompt/promptcore/` | Shared types (ContextItem, Layer, Blueprint, etc.) |
| `prompt/tokenizer/` | Token counting (word-count, tiktoken, cached) |
| `prompt/dedup/` | Deduplication (exact, hash, Jaccard similarity) |
| `prompt/budget/` | Token budget allocation |
| `prompt/gating/` | Injection detection and output validation |
| `prompt/rendering/` | XML renderer |
| `prompt/grounding/` | Citation verification |
| `prompt/steps/` | Assembly step chain |

## Retrievers

- `StaticRetriever` — fixed items (static knowledge, rules)
- `PostgresRetriever` — parameterized SQL queries
- `MemoryRetriever` — bridges `domain.MemoryProvider` into prompt for historical recall
- `SearchRetriever` — hybrid BM25 + keyword extraction
