# Compliance, Playwright MCP, and Grounding Validator Design

> **Date:** 2026-06-19
> **Status:** Approved

## Overview

Three interconnected additions to thoth's go-libs:

1. **ToolCategory** — typed category field on `ToolDefinition` in `llmiface` for routing, auditing, and compliance filtering
2. **Playwright MCP convenience** — pre-configured adapter constructor in `gateway/mcp/`
3. **`go-libs/compliance/`** — standalone composable module with PII anonymization (reversible token map) and grounding validator (ApplyPilot immutable-facts pattern)

## Architecture

```
llmiface (foundation: ToolCategory type + constants)
  ↑
gateway/mcp (Playwright convenience constructor, uses ToolCategory)
  ↑
compliance (PII anonymizer + grounding validator, depends on llmiface only)
  ↑
agent/maat (consumers wire compliance composables into pipeline)
```

## 1. ToolCategory in `llmiface/types.go`

### Type Definition

```go
type ToolCategory string

const (
    CategoryInternal   ToolCategory = "internal"
    CategoryBrowser    ToolCategory = "browser"
    CategoryCompliance ToolCategory = "compliance"
    CategoryMemory     ToolCategory = "memory"
    CategoryMCP        ToolCategory = "mcp"
)
```

### Modified Type

```go
type ToolDefinition struct {
    Type     string       `json:"type"`
    Category ToolCategory `json:"category,omitempty"`
    Function Function     `json:"function"`
}
```

### Rationale

- `CategoryBrowser` tools (Playwright) touch external sites — compliance module filters these for PII guards
- `CategoryCompliance` tools audit which categories were invoked
- `CategoryMCP` is the default for generic MCP-proxied tools
- `omitempty` preserves backward compatibility with existing consumers

## 2. Playwright MCP Convenience in `gateway/mcp/`

### Config Struct

```go
type PlaywrightConfig struct {
    Headless      bool
    Timeout       time.Duration
    Env           map[string]string
    DisabledTools []string
}
```

### Constructor

```go
func NewPlaywrightAdapter(cfg PlaywrightConfig) (*MCPAdapter, error)
```

- Pre-configures `ServerConfig` with `Type: "stdio"`, `Command: "npx @playwright/mcp@latest"`
- Merges env vars (HEADLESS, custom)
- Default timeout: 60s
- Returns connected `*MCPAdapter` ready for `registry.AddAdapter()`

### Tool Category Assignment

After `Connect()`, the adapter iterates `ListTools()` and sets `Category: CategoryBrowser` on each `ToolDefinition`. This ensures Playwright tools are tagged for compliance filtering.

## 3. `go-libs/compliance/` Module

### 3a. PII Anonymizer

**Package:** `compliance`

**Core types:**

```go
type PIICategory string

const (
    PIIName    PIICategory = "name"
    PIIEmail   PIICategory = "email"
    PIIPhone   PIICategory = "phone"
    PIIAddress PIICategory = "address"
    PIIURL     PIICategory = "url"
)

type TokenEntry struct {
    Original string     `json:"original"`
    Category PIICategory `json:"category"`
    Token    string     `json:"token"`
}

type TokenMap struct {
    entries map[string]TokenEntry
    counter int
}

// Accessor methods on TokenMap:
func (tm *TokenMap) Get(token string) (TokenEntry, bool) // lookup by token
func (tm *TokenMap) Len() int                            // number of entries
func (tm *TokenMap) Range(fn func(token string, entry TokenEntry)) // iterate all entries

type AnonymizeRule struct {
    Category  PIICategory
    Pattern   *regexp.Regexp
    TokenFunc func(original string, index int) string // if nil, uses default: {{PII_<CATEGORY>_<N>}}
}

type Anonymizer struct {
    rules []AnonymizeRule
}
```

**API:**

```go
func DefaultRules() []AnonymizeRule
func NewAnonymizer(rules []AnonymizeRule) *Anonymizer
func (a *Anonymizer) Anonymize(text string) (string, *TokenMap)
func (a *Anonymizer) Deanonymize(text string, tm *TokenMap) string
```

**Token format:** `{{PII_<CATEGORY>_<N>}}` — e.g. `{{PII_NAME_0}}`, `{{PII_EMAIL_1}}`

**Default rules (regex patterns):**

| Category | Pattern | Example |
|----------|---------|---------|
| name | Proper capitalized words in common name positions | `João Silva` |
| email | Standard email regex | `user@example.com` |
| phone | Brazilian formats: (XX) XXXXX-XXXX, (XX) XXXX-XXXX, +55XX... | `(11) 99999-1234` |
| address | Brazilian address patterns: street + number + neighborhood | `Rua Augusta, 1200` |
| url | Full URL regex | `https://example.com/path` |

**Design decisions:**

- Token map is a separate return value, not stored on the anonymizer — allows scoping to a single request
- `Deanonymize` is pure function (takes text + token map) — no state on the anonymizer
- Rules are configurable — Vico can add domain-specific patterns, LGPD profile strips more aggressively

### 3b. Grounding Validator (Immutable-Facts Pattern)

Modeled after ApplyPilot's `resume_facts` / `preserved_companies` / `skills_boundary`.

**Core types:**

```go
type ImmutableFact struct {
    Category string
    Values   []string
}

type GroundingConfig struct {
    Facts         []ImmutableFact
    Forbidden     []string
    MaxFabricated int
}

type ValidateResult struct {
    Valid          bool
    MissingFacts   []string
    Fabricated     []string
    ForbiddenFound []string
}

type GroundingValidator struct {
    config    GroundingConfig
    factIndex map[string]map[string]bool
}
```

**API:**

```go
func NewGroundingValidator(cfg GroundingConfig) *GroundingValidator
func (v *GroundingValidator) Validate(llmOutput string) ValidateResult
```

**Validation logic:**

1. For each `ImmutableFact`, check that at least one value from `Values` appears in the LLM output. Missing values → `MissingFacts`
2. Scan output for terms not present in any fact's `Values`. If `MaxFabricated > 0`, allow up to N new terms. Excess → `Fabricated`
3. Check `Forbidden` strings don't appear in output. Found → `ForbiddenFound`
4. `Valid = len(MissingFacts) == 0 && len(Fabricated) == 0 && len(ForbiddenFound) == 0`

**Example — Vico LGPD grounding:**

```go
validator := compliance.NewGroundingValidator(compliance.GroundingConfig{
    Facts: []compliance.ImmutableFact{
        {Category: "company", Values: []string{"Maze", "Vico"}},
        {Category: "regulation", Values: []string{"LGPD", "Lei Geral de Proteção de Dados"}},
        {Category: "data_subject", Values: []string{"titular dos dados", "data subject"}},
    },
    Forbidden: []string{
        "CPF", "RG", "carteira de trabalho",
    },
    MaxFabricated: 0,
})
```

### 3c. Pipeline Integration

```go
type PipelineAnonymizer struct {
    Anonymizer *Anonymizer
}

func (p *PipelineAnonymizer) AnonymizePrompt(text string) (string, *TokenMap)
func (p *PipelineAnonymizer) DeanonymizeResponse(text string, tm *TokenMap) string

func LGPDProfile() []AnonymizeRule    // strips all PII categories
func VicoProfile() []AnonymizeRule    // LGPD + Vico-specific rules
```

**Usage in agent pipeline:**

```go
anonymizer := compliance.NewAnonymizer(compliance.VicoProfile())
pipeline := compliance.NewPipelineAnonymizer(anonymizer)

// Before LLM call
anonymized, tokenMap := pipeline.AnonymizePrompt(userInput)

// After LLM call
response := pipeline.DeanonymizeResponse(llmOutput, tokenMap)
```

**Usage with maat OutputHook:**

```go
hook := compliance.NewPIIRedactionHook(anonymizer)
engine.OutputHooks = append(engine.OutputHooks, hook)
```

## File Structure

```
go-libs/
├── llmiface/
│   └── types.go                          # MODIFIED: add ToolCategory
├── gateway/
│   └── mcp/
│       ├── adapter.go                    # MODIFIED: set Category on tools
│       └── playwright.go                 # NEW: PlaywrightConfig + NewPlaywrightAdapter
└── compliance/                           # NEW MODULE
    ├── go.mod
    ├── anonymizer.go                     # PIICategory, Anonymizer, TokenMap
    ├── anonymizer_test.go
    ├── grounding.go                      # ImmutableFact, GroundingValidator
    ├── grounding_test.go
    ├── rules.go                          # DefaultRules, LGPDProfile, VicoProfile
    ├── rules_test.go
    ├── pipeline.go                       # PipelineAnonymizer, OutputHook adapter
    └── pipeline_test.go
```

## Module Dependencies

```
llmiface (no deps — foundation)
  ↑
gateway/mcp (depends on llmiface + gateway)
  ↑
compliance (depends on llmiface ONLY — NOT on gateway or maat)
  ↑
agent/maat (consumers wire compliance composables)
```

## Testing Strategy

- **Anonymizer:** Table-driven tests for each PII category, roundtrip (anonymize → deanonymize = identity), edge cases (nested PII, partial matches)
- **GroundingValidator:** Tests for missing facts, fabricated terms, forbidden strings, strict vs. lenient modes
- **Playwright adapter:** Unit test that `NewPlaywrightAdapter` produces correct `ServerConfig`, integration test with mock MCP server
- **ToolCategory:** Verify `CategoryBrowser` is set on Playwright tools after `Connect()`
- **Vico LGPD:** End-to-end test using Vico's LGPD profile — anonymize a sample conversation, verify PII stripped, verify grounding validator catches fabricated regulations

## Backward Compatibility

- `ToolDefinition.Category` uses `omitempty` — existing JSON serialization unaffected
- `MCPAdapter` defaults to `CategoryMCP` for non-Playwright adapters
- `compliance` is a new module — no existing code changes required
- `gateway/mcp/` changes are additive (new file + field on existing struct)
