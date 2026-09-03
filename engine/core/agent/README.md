# agent — Pipeline Orchestrator

Package `agent` (`github.com/aleconstancio/arandu/engine/core/agent`) orchestrates the
full LLM agent pipeline with pluggable stages and concrete types.

**Pipeline**: ingest → classify → retrieve → select persona → gate → generate → validate

Learning is handled separately via `LearningDispatcher` as a post-pipeline background process.

## Usage

```go
import "github.com/aleconstancio/arandu/engine/core/agent"

a := agent.NewAgent(
    agent.WithIngester(myIngester),
    agent.WithClassifier(myClassifier),
    agent.WithContextAssembler(myAssembler),
    agent.WithPersonaSelector(mySelector),
    agent.WithGater(myGater),
    agent.WithGenerator(myGenerator),
    agent.WithValidator(myValidator),
)

result, err := a.Run(ctx, rawEvent)
```

Each stage is optional — pass nil implementations or omit stages.

## Pipeline Steps

| Step | Interface | Input | Output |
|------|-----------|-------|--------|
| Ingest | `Ingester` | `any` (raw event) | `*PipelineInput` |
| Classify | `Classifier` | `*PipelineInput` | `domain.Classification` |
| Retrieve | `ContextAssembler` | `*PipelineInput` | `*prompt.AssembledContext` |
| Select persona | `PersonaSelector` | `*PipelineInput` | `*domain.ResolvedPersona` |
| Gate | `Gater` | input + context + persona | `*GaterResult` |
| Generate | `Generator` | input + context + persona + gate | `*GatewayTurnResult` |
| Validate | `Validator` | output + context | `*prompt.GroundingResult` |

## Sub-packages

| Package | Purpose |
|---------|---------|
| `agent/streaming/` | Pipeline stage events and emitters |
| `agent/metrics/` | Metrics collection interfaces |
| `agent/backlog/` | Backlog store for pending turns |
| `agent/adapters/` | Bridges between agent interfaces and implementations |
| `agent/orchestrate/` | Multi-agent orchestration (fanout, swarm, supervisor, chain) |
| `agent/tools/` | Built-in tools (file, shell, web, todo) |
| `agent/debate/` | Multi-agent debate protocol |
| `agent/mode/` | Agent mode management |
| `agent/policy/` | Policy evaluation |
| `agent/skill/` | Skill management |
| `agent/question/` | Question/answer |
| `agent/reference/` | Reference management |
