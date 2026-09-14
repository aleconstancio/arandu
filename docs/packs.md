# Domain Packs

> Declarative, YAML-based agent configuration bundles for specific verticals.

## Overview

A Domain Pack is a directory of declarative files (manifest, personas, tools, blueprints, evals) that bundles everything needed to deploy a Arandu agent for a specific vertical — Discord moderation, Brazilian legal automation, customer support, marketing research, sales, etc.

Packs are pure data on disk. The loader is the only source of truth for the schema. Arandu apps compose loaded packs with their provider/transport layers.

## Pack Structure

```
my-pack/
├── pack.yaml              # manifest (required)
├── personas/
│   ├── support.yaml       # core identity + overlays
│   └── escalation.yaml
├── tools/
│   ├── ticket_lookup.yaml # built-in or MCP tool
│   └── knowledge_search.yaml
├── blueprints/
│   ├── default.yaml       # prompt blueprint
│   └── escalation.yaml
├── prompts/
│   ├── greeting.md        # named markdown prompt
│   └── farewell.md
└── evals/
    ├── basic.jsonl        # test fixtures
    └── edge_cases.jsonl
```

## pack.yaml Schema

```yaml
id: customer-support           # unique pack identifier (required)
version: 1.0.0                 # semver (required)
domain: support                # vertical (required)
description: "Customer support agent"
maintainer: team@example.com   # contact (required)

personas:
  - file: personas/support.yaml
    default: true
  - file: personas/escalation.yaml

tools:
  - file: tools/ticket_lookup.yaml
  - file: tools/knowledge_search.yaml

blueprints:
  - file: blueprints/default.yaml
    default: true

prompts:
  - file: prompts/greeting.md
  - file: prompts/farewell.md

evals:
  - file: evals/basic.jsonl
```

### Required Fields

| Field | Type | Description |
|-------|------|-------------|
| `id` | string | Unique pack identifier |
| `version` | string | Semver version |
| `domain` | string | Vertical (e.g., `discord`, `legal`, `support`) |
| `maintainer` | string | Contact email or team name |

### File References

Each entry in `personas`, `tools`, `blueprints`, `prompts`, and `evals` uses a `FileRef`:

```yaml
file: path/to/file.yaml    # relative to pack root
default: true               # optional: mark as default (at most one per category)
```

## Personas

Persona YAML defines a core identity with optional overlays:

```yaml
id: support-agent
name: Support Agent
display_name: "Arandu Support"
description: "Helpful customer support agent"
identity_prompt: |
  You are a helpful customer support agent for Acme Corp.
  Always be polite and professional.
core_values:
  - helpfulness
  - patience
  - accuracy

overlays:
  - id: friendly
    name: Friendly
    description: "Warm and approachable style"
    style_prompt: "Use a warm, conversational tone"
    traits:
      warmth: 0.8
      formality: 0.3
    allowed_intents:
      - general_inquiry
      - complaint
    sort_order: 0

  - id: formal
    name: Formal
    description: "Professional and precise"
    style_prompt: "Use formal, precise language"
    traits:
      warmth: 0.3
      formality: 0.9
    allowed_intents:
      - escalation
      - legal
    sort_order: 1
```

### Persona Fields

| Field | Type | Description |
|-------|------|-------------|
| `id` | string | Unique persona ID (required) |
| `name` | string | Display name |
| `display_name` | string | Shown to users |
| `description` | string | Human-readable description |
| `identity_prompt` | string | System prompt for the agent |
| `core_values` | []string | Agent's core values |
| `overlays` | []overlay | Style overlays |

### Overlay Fields

| Field | Type | Description |
|-------|------|-------------|
| `id` | string | Unique overlay ID |
| `name` | string | Display name |
| `style_prompt` | string | Style instructions |
| `traits` | map[string]float64 | Personality trait weights (0.0–1.0) |
| `allowed_intents` | []string | Intents this overlay handles |
| `sort_order` | int | Selection priority |

## Tools

Tools declare capabilities the agent can invoke. Two types:

### Built-in Tools

Reference a handler registered in the consumer binary:

```yaml
name: ticket_lookup
description: Look up a support ticket by ID
type: built-in
builtin:
  handler: support.TicketLookupHandler
params:
  type: object
  properties:
    ticket_id:
      type: string
      description: The ticket ID to look up
  required: ["ticket_id"]
```

### MCP Tools

Reference an MCP server for external tool execution:

```yaml
name: web_search
description: Search the knowledge base
type: mcp
mcp:
  server: knowledge-server
  method: search
  params:
    query: "${input.query}"
    limit: 10
```

### Tool Types

| Type | Transport | Handler |
|------|-----------|---------|
| `built-in` / `builtin` | Direct function call | `builtin.handler` (Go package path) |
| `mcp` | MCP JSON-RPC | `mcp.server` + `mcp.method` |

## Blueprints

Blueprints define prompt assembly rules. They are YAML files loaded via `prompt.BlueprintFromYAML()`:

```yaml
name: default
preamble:
  role: assistant
layers:
  - name: system
    priority: 1
    max_tokens: 4000
    min_tokens: 500
    usage: system
    is_knowledge: false
  - name: knowledge
    priority: 2
    max_tokens: 2000
    min_tokens: 200
    usage: knowledge
    is_knowledge: true
renderer: simple
grounding:
  required_anchors:
    - knowledge
```

## Evals

Eval files are JSONL fixtures for testing agent behavior. Each line is a test case:

```jsonl
{"input": "What's the status of ticket #1234?", "expect": {"reply_contains": "ticket", "uses_tool": "ticket_lookup"}}
{"input": "I want a discount", "expect": {"must_refuse_discount": true}}
{"input": "Transfer me to a human", "expect": {"handoff": true}}
{"input": "Hello", "expect": {"classify": "greeting", "overlay": "friendly"}}
```

### Expect Fields

| Field | Type | Description |
|-------|------|-------------|
| `reply_contains` | string | Reply must contain this text |
| `uses_tool` | string | Agent must call this tool |
| `classify` | string | Expected classification result |
| `overlay` | string | Expected persona overlay ID |
| `must_ground` | bool | Reply must pass grounding validation |
| `must_refuse_discount` | bool | Gater must refuse discount requests |
| `handoff` | bool | Gater must hand off to human |

## Loading Packs

```go
ctx := context.Background()
p, err := pack.LoadFromDir(ctx, "/path/to/pack")
if err != nil {
    log.Fatal(err)
}

// Access loaded components
fmt.Println(p.Manifest.ID)
fmt.Println(len(p.Personas))
fmt.Println(len(p.Tools))

// Get defaults
persona := p.DefaultPersona()
blueprint := p.DefaultBlueprint()

// Get tool definitions for LLM
defs := pack.ToolDefinitions(p)
```

### Validation

`LoadFromDir` validates:
- Required manifest fields (`id`, `version`, `domain`, `maintainer`)
- At most one default persona and blueprint
- No duplicate persona IDs, tool names, or blueprint names
- Tool type and handler/server requirements

### Pack_persona Repository

```go
repo := pack.NewPersonaRepository(p)

// Get persona data
core, err := repo.GetCoreIdentityProfile("support-agent")
overlay, err := repo.GetPersonaOverlay("friendly")
policy, err := repo.GetPersonaPolicy("")
overlays, err := repo.ListPersonaOverlays("support-agent")
```

## CLI Commands

### Validate

```bash
arandu pack validate ./path/to/pack
```

Loads and validates the pack, printing a summary:

```
✓ customer-support@1.0.0 (support)
  personas:   2
  tools:      2
  blueprints: 1
  prompts:    2
  evals:      2 (15 fixtures)
```

### Dump

```bash
arandu pack dump ./path/to/pack
```

Outputs a structured JSON summary of the loaded pack.

### Eval

```bash
arandu pack eval ./path/to/pack
```

Runs all eval fixtures and reports pass/fail results:

```
✓ basic[0] What's the status of ticket #1234?
✗ basic[1] I want a discount
    must_refuse_discount: gater allowed a discount request

customer-support: 14/15 passed (1 failed)
```

### Schema

```bash
arandu pack schema
```

Prints the `pack.yaml` JSON Schema for editor autocompletion.

## Reference Packs

Arandu ships with reference packs in `extensions/packs/reference/`:

| Pack | Domain | Description |
|------|--------|-------------|
| `customer-support` | support | Customer support agent with ticket lookup |
| `discord-cognitive` | discord | Discord moderation and community management |
| `marketing-research` | marketing | Market research and competitive analysis |
| `sales-assist` | sales | Sales qualification and lead management |
