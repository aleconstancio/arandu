# maat — MMU / Context Engineering Engine

Package `maat` (github.com/aleconstancio/thoth/go-libs/maat) is the Memory Management Unit.
It assembles budgeted, grounded LLM prompts from relational data.

**Pipeline**: retrieve → deduplicate → allocate → gate → render

## Quick start

```go
import "github.com/aleconstancio/thoth/go-libs/maat"

engine := maat.NewEngine(nil) // nil = word-count tokenizer
bp := maat.Blueprint{
    Name: "analysis",
    Preamble: maat.Preamble{Role: "Expert", Style: "precise"},
    Layers: []maat.Layer{{
        Name: "documents", Priority: 100, MaxTokens: 8000,
        Retriever: &maat.StaticRetriever{Items: []maat.ContextItem{{
            ID: "doc-1", Content: "Case file content", Relevance: 1.0,
        }}},
    }},
    Gates: []maat.Gate{regexGate},
}
ctx, err := engine.Assemble(context.Background(), bp, params, opts)
```

## Key types

- `Engine` — coordinates the pipeline
- `Blueprint` — declarative layer/gate/grounding config
- `Layer` — named context tier with priority, budget, retriever
- `ContextItem` — atomic unit of context with token count and relevance
- `AssembledContext` — final rendered prompt + grounding envelope
- `PreFlightValidator` — deterministic safety checks pre-LLM
- `GroundingValidator` — post-flight citation verification
