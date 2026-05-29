# agent — Unified Agentic Intelligence Handler

Package `agent` (github.com/aleconstancio/thoth/go-libs/agent) orchestrates the
full LLM agent pipeline with pluggable interfaces at every step.

**Pipeline**: ingest → classify → retrieve → select persona → gate → generate → validate → learn

## Usage

```go
import "github.com/aleconstancio/thoth/go-libs/agent"

ag := &agent.Agent{
    Ingester:         myIngester,
    Classifier:       myClassifier,
    ContextAssembler: myAssembler,     // optionally wraps maat
    PersonaSelector:  myPersonaSelector,
    Gater:            myGater,
    Generator:        myGenerator,
    Validator:        myValidator,
    Learner:          myLearner,
}
result, err := ag.Run(ctx, rawEvent)
```

Each step is optional — pass nil to skip it.

## Pipeline steps

| Step | Interface | What it does |
|---|---|---|
| Ingest | Ingester | Raw event → PipelineInput |
| Classify | Classifier | Content → categories + tone |
| Retrieve | ContextAssembler | Gather + budget context (wraps maat) |
| Select persona | PersonaSelector | Pick identity + overlay (wraps persona) |
| Gate | Gater | Should I speak? (social or preflight) |
| Generate | Generator | LLM call → reply (wraps gateway) |
| Validate | Validator | Post-flight grounding check |
| Learn | Learner | Update memory/stances/budget |
