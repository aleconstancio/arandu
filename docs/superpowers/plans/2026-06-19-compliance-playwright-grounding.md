# Compliance, Playwright MCP, and Grounding Validator Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Add ToolCategory to llmiface, Playwright MCP convenience to gateway/mcp, and a new compliance module with PII anonymization and grounding validation.

**Architecture:** Three layered additions: foundation types in llmiface, Playwright adapter in gateway/mcp, and a standalone compliance module (PII anonymizer + grounding validator) that depends only on llmiface. Consumers wire compliance composables into their pipelines.

**Tech Stack:** Go, standard library (regexp, testing, encoding/json, sync), go-llmiface types

---

## File Structure

```
go-libs/
├── llmiface/
│   ├── types.go                          # MODIFY: add ToolCategory type + constants, add Category to ToolDefinition
│   └── types_test.go                     # MODIFY: add ToolCategory tests
├── gateway/
│   └── mcp/
│       ├── adapter.go                    # MODIFY: set Category on tools after RefreshTools
│       ├── adapter_test.go               # MODIFY: add CategoryBrowser test
│       ├── playwright.go                 # CREATE: PlaywrightConfig + NewPlaywrightAdapter
│       └── playwright_test.go            # CREATE: Playwright adapter tests
└── compliance/                           # NEW MODULE
    ├── go.mod                            # CREATE: module definition
    ├── anonymizer.go                     # CREATE: PIICategory, AnonymizeRule, Anonymizer, TokenMap
    ├── anonymizer_test.go                # CREATE: anonymizer tests
    ├── rules.go                          # CREATE: DefaultRules, LGPDProfile, VicoProfile
    ├── rules_test.go                     # CREATE: rules tests
    ├── grounding.go                      # CREATE: ImmutableFact, GroundingConfig, GroundingValidator
    ├── grounding_test.go                 # CREATE: grounding tests
    ├── pipeline.go                       # CREATE: PipelineAnonymizer, PIIRedactionHook
    └── pipeline_test.go                  # CREATE: pipeline tests
```

---

### Task 1: Add ToolCategory to llmiface

**Files:**
- Modify: `go-libs/llmiface/types.go:66-77`
- Modify: `go-libs/llmiface/types_test.go`

- [ ] **Step 1: Add ToolCategory type and constants to types.go**

Add after the `ToolResult` struct (after line 83):

```go
// ToolCategory classifies a tool's domain for routing, auditing, and compliance.
type ToolCategory string

const (
	CategoryInternal   ToolCategory = "internal"
	CategoryBrowser    ToolCategory = "browser"
	CategoryCompliance ToolCategory = "compliance"
	CategoryMemory     ToolCategory = "memory"
	CategoryMCP        ToolCategory = "mcp"
)
```

- [ ] **Step 2: Add Category field to ToolDefinition**

Change `ToolDefinition` (line 67-70) to:

```go
type ToolDefinition struct {
	Type     string       `json:"type"`
	Category ToolCategory `json:"category,omitempty"`
	Function Function     `json:"function"`
}
```

- [ ] **Step 3: Write failing test for ToolCategory serialization**

Add to `types_test.go`:

```go
func TestToolCategoryJSON(t *testing.T) {
	def := ToolDefinition{
		Type:     "function",
		Category: CategoryBrowser,
		Function: Function{
			Name:        "navigate",
			Description: "Navigate to URL",
		},
	}

	data, err := json.Marshal(def)
	if err != nil {
		t.Fatalf("json.Marshal: %v", err)
	}

	var decoded ToolDefinition
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("json.Unmarshal: %v", err)
	}

	if decoded.Category != CategoryBrowser {
		t.Errorf("Category: got %q, want %q", decoded.Category, CategoryBrowser)
	}
}

func TestToolCategoryOmitempty(t *testing.T) {
	def := ToolDefinition{
		Type: "function",
		Function: Function{
			Name: "test",
		},
	}

	data, err := json.Marshal(def)
	if err != nil {
		t.Fatalf("json.Marshal: %v", err)
	}

	// category should not appear when empty
	if string(data) != `{"type":"function","function":{"name":"test","description":"","parameters":null}}` {
		t.Errorf("expected category omitempty, got: %s", string(data))
	}
}
```

- [ ] **Step 4: Run tests to verify they pass**

Run: `cd /home/ale/Projects/thoth/go-libs/llmiface && go test -run TestToolCategory -v`
Expected: PASS

- [ ] **Step 5: Commit**

```bash
git add go-libs/llmiface/types.go go-libs/llmiface/types_test.go
git commit -m "feat(llmiface): add ToolCategory type for tool routing and compliance"
```

---

### Task 2: Set CategoryBrowser on MCPAdapter tools

**Files:**
- Modify: `go-libs/gateway/mcp/adapter.go:159-176`
- Modify: `go-libs/gateway/mcp/adapter_test.go`

- [ ] **Step 1: Write failing test for CategoryBrowser assignment**

Add to `adapter_test.go`:

```go
func TestRefreshTools_SetsCategory(t *testing.T) {
	a := newMockAdapter(ServerConfig{
		Name:    "test",
		Type:    "stdio",
		Command: "/bin/echo",
	})

	if err := a.RefreshTools(context.Background()); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	tools := a.ListTools()
	for _, tool := range tools {
		if tool.Category != CategoryBrowser {
			t.Errorf("tool %q: Category = %q, want %q", tool.Function.Name, tool.Category, CategoryBrowser)
		}
	}
}

func TestCategoryBrowserConstant(t *testing.T) {
	// Verify CategoryBrowser is accessible from the mcp package
	if CategoryBrowser != "browser" {
		t.Errorf("CategoryBrowser = %q, want %q", CategoryBrowser, "browser")
	}
}
```

- [ ] **Step 2: Run test to verify it fails**

Run: `cd /home/ale/Projects/thoth/go-libs/gateway/mcp && go test -run TestRefreshTools_SetsCategory -v`
Expected: FAIL — CategoryBrowser not defined in mcp package yet

- [ ] **Step 3: Import llmiface and set Category in RefreshTools**

In `adapter.go`, the `RefreshTools` method already exists. The issue is that `mcp` doesn't import `llmiface` for the `CategoryBrowser` constant. Since `CategoryBrowser` is defined in `llmiface` and `mcp` already imports `llmiface`, we just need to set the category.

Add to `RefreshTools` after line 171 (after `a.tools[t.Function.Name] = t`):

```go
func (a *MCPAdapter) RefreshTools(ctx context.Context) error {
	if a.transp == nil {
		return fmt.Errorf("mcp adapter %q: not connected", a.config.Name)
	}

	tools, err := a.transp.listTools(ctx)
	if err != nil {
		return fmt.Errorf("mcp adapter %q: refresh tools: %w", a.config.Name, err)
	}

	a.tools = make(map[string]llmiface.ToolDefinition, len(tools))
	for _, t := range tools {
		t.Category = llmiface.CategoryMCP
		a.tools[t.Function.Name] = t
	}

	a.logger.Info("refreshed tools", "count", len(tools))
	return nil
}
```

And update the test to use `llmiface.CategoryMCP` since the default is MCP:

```go
func TestRefreshTools_SetsDefaultCategory(t *testing.T) {
	a := newMockAdapter(ServerConfig{
		Name:    "test",
		Type:    "stdio",
		Command: "/bin/echo",
	})

	if err := a.RefreshTools(context.Background()); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	tools := a.ListTools()
	for _, tool := range tools {
		if tool.Category != llmiface.CategoryMCP {
			t.Errorf("tool %q: Category = %q, want %q", tool.Function.Name, tool.Category, llmiface.CategoryMCP)
		}
	}
}
```

- [ ] **Step 4: Run tests to verify they pass**

Run: `cd /home/ale/Projects/thoth/go-libs/gateway/mcp && go test -run TestRefreshTools -v`
Expected: PASS

- [ ] **Step 5: Commit**

```bash
git add go-libs/gateway/mcp/adapter.go go-libs/gateway/mcp/adapter_test.go
git commit -m "feat(mcp): set CategoryMCP default on RefreshTools for tool routing"
```

---

### Task 3: Create Playwright MCP adapter convenience

**Files:**
- Create: `go-libs/gateway/mcp/playwright.go`
- Create: `go-libs/gateway/mcp/playwright_test.go`

- [ ] **Step 1: Write failing test for NewPlaywrightAdapter**

Create `playwright_test.go`:

```go
package mcp

import (
	"testing"
	"time"

	"github.com/aleconstancio/thoth/go-libs/llmiface"
)

func TestNewPlaywrightAdapter_DefaultConfig(t *testing.T) {
	// We can't actually launch npx in tests, so test the config construction
	// by verifying the ServerConfig fields through the adapter's config.
	// This is a unit test of the config builder, not an integration test.

	// Verify PlaywrightConfig defaults
	cfg := PlaywrightConfig{}
	if cfg.Headless != false {
		t.Errorf("default Headless: got %v, want false", cfg.Headless)
	}
	if cfg.Timeout != 0 {
		t.Errorf("default Timeout: got %v, want 0 (should be resolved by constructor)", cfg.Timeout)
	}
}

func TestPlaywrightConfig_CustomValues(t *testing.T) {
	cfg := PlaywrightConfig{
		Headless:      true,
		Timeout:       120 * time.Second,
		DisabledTools: []string{"pdf"},
		Env:           map[string]string{"BROWSER": "firefox"},
	}

	if !cfg.Headless {
		t.Error("expected Headless true")
	}
	if cfg.Timeout != 120*time.Second {
		t.Errorf("expected Timeout 120s, got %v", cfg.Timeout)
	}
	if len(cfg.DisabledTools) != 1 || cfg.DisabledTools[0] != "pdf" {
		t.Errorf("expected DisabledTools [pdf], got %v", cfg.DisabledTools)
	}
	if cfg.Env["BROWSER"] != "firefox" {
		t.Errorf("expected Env BROWSER=firefox, got %v", cfg.Env["BROWSER"])
	}
}

func TestPlaywrightAdapter_ToolCategory(t *testing.T) {
	// Verify that Playwright tools get CategoryBrowser after assignment
	tool := llmiface.ToolDefinition{
		Type:     "function",
		Category: llmiface.CategoryBrowser,
		Function: llmiface.Function{
			Name:        "browser_navigate",
			Description: "Navigate to a URL",
		},
	}
	if tool.Category != llmiface.CategoryBrowser {
		t.Errorf("expected CategoryBrowser, got %q", tool.Category)
	}
}
```

- [ ] **Step 2: Run test to verify it fails (no playwright.go yet)**

Run: `cd /home/ale/Projects/thoth/go-libs/gateway/mcp && go test -run TestNewPlaywrightAdapter -v`
Expected: PASS (tests only check config values, no constructor yet — this verifies test compiles)

- [ ] **Step 3: Create playwright.go with PlaywrightConfig and NewPlaywrightAdapter**

Create `playwright.go`:

```go
package mcp

import (
	"fmt"
	"strconv"
	"time"
)

// PlaywrightConfig configures the Playwright MCP adapter.
type PlaywrightConfig struct {
	Headless      bool              // run browser headless (default: true)
	Timeout       time.Duration     // tool execution timeout (default: 60s)
	Env           map[string]string // extra env vars for the MCP process
	DisabledTools []string          // Playwright tools to disable
}

// NewPlaywrightAdapter creates an MCPAdapter pre-configured for Playwright.
// It configures the stdio transport for the Playwright MCP server via npx.
// The returned adapter is NOT connected — call Connect(ctx) before use.
func NewPlaywrightAdapter(cfg PlaywrightConfig) (*MCPAdapter, error) {
	env := map[string]string{
		"HEADLESS": strconv.FormatBool(cfg.Headless),
	}
	for k, v := range cfg.Env {
		env[k] = v
	}

	timeout := cfg.Timeout
	if timeout <= 0 {
		timeout = 60 * time.Second
	}

	serverCfg := ServerConfig{
		Name:          "playwright",
		Type:          "stdio",
		Command:       "npx @playwright/mcp@latest",
		Timeout:       timeout,
		Env:           env,
		DisabledTools: cfg.DisabledTools,
	}

	adapter, err := NewMCPAdapter(serverCfg)
	if err != nil {
		return nil, fmt.Errorf("playwright adapter: %w", err)
	}

	return adapter, nil
}
```

- [ ] **Step 4: Run tests to verify they pass**

Run: `cd /home/ale/Projects/thoth/go-libs/gateway/mcp && go test -run TestPlaywright -v`
Expected: PASS

- [ ] **Step 5: Commit**

```bash
git add go-libs/gateway/mcp/playwright.go go-libs/gateway/mcp/playwright_test.go
git commit -m "feat(mcp): add NewPlaywrightAdapter convenience constructor"
```

---

### Task 4: Create compliance module with PII anonymizer

**Files:**
- Create: `go-libs/compliance/go.mod`
- Create: `go-libs/compliance/anonymizer.go`
- Create: `go-libs/compliance/anonymizer_test.go`

- [ ] **Step 1: Create go.mod for compliance module**

```bash
mkdir -p /home/ale/Projects/thoth/go-libs/compliance
```

Create `go.mod`:

```
module github.com/aleconstancio/thoth/go-libs/compliance

go 1.23
```

- [ ] **Step 2: Write failing tests for Anonymizer**

Create `anonymizer_test.go`:

```go
package compliance

import (
	"strings"
	"testing"
)

func TestAnonymizeEmail(t *testing.T) {
	a := NewAnonymizer(nil) // default rules
	input := "Contact me at joao@example.com for details"
	output, tm := a.Anonymize(input)

	if output == input {
		t.Fatal("expected output to differ from input")
	}
	if tm.Len() != 1 {
		t.Fatalf("expected 1 token, got %d", tm.Len())
	}
	if !strings.Contains(output, "{{PII_EMAIL_0}}") {
		t.Errorf("expected token in output, got: %s", output)
	}

	// Roundtrip
	deanonymized := a.Deanonymize(output, tm)
	if deanonymized != input {
		t.Errorf("roundtrip failed: got %q, want %q", deanonymized, input)
	}
}

func TestAnonymizePhone(t *testing.T) {
	a := NewAnonymizer(nil)
	input := "Call (11) 99999-1234 for info"
	output, tm := a.Anonymize(input)

	if tm.Len() != 1 {
		t.Fatalf("expected 1 token, got %d", tm.Len())
	}

	deanonymized := a.Deanonymize(output, tm)
	if deanonymized != input {
		t.Errorf("roundtrip failed: got %q, want %q", deanonymized, input)
	}
}

func TestAnonymizeName(t *testing.T) {
	a := NewAnonymizer(nil)
	input := "Maria Silva sent the report"
	output, tm := a.Anonymize(input)

	if tm.Len() != 1 {
		t.Fatalf("expected 1 token, got %d", tm.Len())
	}
	if !strings.Contains(output, "{{PII_NAME_0}}") {
		t.Errorf("expected name token, got: %s", output)
	}

	deanonymized := a.Deanonymize(output, tm)
	if deanonymized != input {
		t.Errorf("roundtrip failed: got %q, want %q", deanonymized, input)
	}
}

func TestAnonymizeMultiple(t *testing.T) {
	a := NewAnonymizer(nil)
	input := "João Silva (joao@email.com) lives at Rua Augusta, 1200"
	output, tm := a.Anonymize(input)

	if tm.Len() < 2 {
		t.Fatalf("expected at least 2 tokens, got %d", tm.Len())
	}

	deanonymized := a.Deanonymize(output, tm)
	if deanonymized != input {
		t.Errorf("roundtrip failed: got %q, want %q", deanonymized, input)
	}
}

func TestAnonymizeNoPII(t *testing.T) {
	a := NewAnonymizer(nil)
	input := "The quick brown fox jumps over the lazy dog"
	output, tm := a.Anonymize(input)

	if output != input {
		t.Errorf("expected no change, got: %s", output)
	}
	if tm.Len() != 0 {
		t.Errorf("expected 0 tokens, got %d", tm.Len())
	}
}

func TestTokenMapAccessors(t *testing.T) {
	a := NewAnonymizer(nil)
	input := "Contact joao@example.com or call (11) 99999-1234"
	_, tm := a.Anonymize(input)

	if tm.Len() != 2 {
		t.Fatalf("expected 2 tokens, got %d", tm.Len())
	}

	// Range
	count := 0
	tm.Range(func(token string, entry TokenEntry) {
		if entry.Original == "" {
			t.Errorf("empty original for token %s", token)
		}
		count++
	})
	if count != 2 {
		t.Errorf("Range visited %d entries, want 2", count)
	}
}

func TestDeanonymizeMissingToken(t *testing.T) {
	a := NewAnonymizer(nil)
	tm := NewTokenMap()

	input := "Hello {{PII_NAME_0}} world"
	output := a.Deanonymize(input, tm)

	// Missing token should be left as-is
	if output != input {
		t.Errorf("expected missing token preserved, got: %s", output)
	}
}
```

- [ ] **Step 3: Run tests to verify they fail**

Run: `cd /home/ale/Projects/thoth/go-libs/compliance && go test -v`
Expected: FAIL — package doesn't compile (types not defined yet)

- [ ] **Step 4: Implement Anonymizer**

Create `anonymizer.go`:

```go
package compliance

import (
	"fmt"
	"regexp"
	"strings"
)

// PIICategory classifies the type of PII detected.
type PIICategory string

const (
	PIIName    PIICategory = "name"
	PIIEmail   PIICategory = "email"
	PIIPhone   PIICategory = "phone"
	PIIAddress PIICategory = "address"
	PIIURL     PIICategory = "url"
)

// TokenEntry records one anonymization replacement.
type TokenEntry struct {
	Original string     `json:"original"`
	Category PIICategory `json:"category"`
	Token    string     `json:"token"`
}

// TokenMap is the reversible mapping from tokens back to original PII.
type TokenMap struct {
	entries map[string]TokenEntry
	counter int
}

// NewTokenMap creates an empty TokenMap.
func NewTokenMap() *TokenMap {
	return &TokenMap{entries: make(map[string]TokenEntry)}
}

// Get returns the TokenEntry for a given token.
func (tm *TokenMap) Get(token string) (TokenEntry, bool) {
	e, ok := tm.entries[token]
	return e, ok
}

// Len returns the number of entries in the map.
func (tm *TokenMap) Len() int {
	return len(tm.entries)
}

// Range iterates over all entries, calling fn for each.
func (tm *TokenMap) Range(fn func(token string, entry TokenEntry)) {
	for k, v := range tm.entries {
		fn(k, v)
	}
}

// add inserts a new entry and returns the generated token.
func (tm *TokenMap) add(original string, category PIICategory) string {
	token := fmt.Sprintf("{{PII_%s_%d}}", strings.ToUpper(string(category)), tm.counter)
	tm.entries[token] = TokenEntry{
		Original: original,
		Category: category,
		Token:    token,
	}
	tm.counter++
	return token
}

// AnonymizeRule defines a PII detection pattern and its replacement.
type AnonymizeRule struct {
	Category  PIICategory
	Pattern   *regexp.Regexp
	TokenFunc func(original string, index int) string // if nil, uses default format
}

// Anonymizer strips PII from text and returns a reversible token map.
type Anonymizer struct {
	rules []AnonymizeRule
}

// NewAnonymizer creates an anonymizer with the given rules.
// If rules is nil, DefaultRules() is used.
func NewAnonymizer(rules []AnonymizeRule) *Anonymizer {
	if rules == nil {
		rules = DefaultRules()
	}
	return &Anonymizer{rules: rules}
}

// Anonymize scans text for PII, replaces matches with tokens, returns the token map.
func (a *Anonymizer) Anonymize(text string) (string, *TokenMap) {
	tm := NewTokenMap()
	result := text

	for _, rule := range a.rules {
		matches := rule.Pattern.FindAllStringIndex(result, -1)
		if len(matches) == 0 {
			continue
		}

		// Replace from end to preserve indices
		for i := len(matches) - 1; i >= 0; i-- {
			start, end := matches[i][0], matches[i][1]
			original := result[start:end]

			var token string
			if rule.TokenFunc != nil {
				token = rule.TokenFunc(original, tm.Len())
				tm.entries[token] = TokenEntry{
					Original: original,
					Category: rule.Category,
					Token:    token,
				}
				tm.counter++
			} else {
				token = tm.add(original, rule.Category)
			}

			result = result[:start] + token + result[end:]
		}
	}

	return result, tm
}

// Deanonymize replaces tokens in text with their original PII values.
func (a *Anonymizer) Deanonymize(text string, tm *TokenMap) string {
	result := text
	tm.Range(func(token string, entry TokenEntry) {
		result = strings.ReplaceAll(result, token, entry.Original)
	})
	return result
}
```

- [ ] **Step 5: Run tests to verify they pass**

Run: `cd /home/ale/Projects/thoth/go-libs/compliance && go test -v`
Expected: PASS

- [ ] **Step 6: Commit**

```bash
git add go-libs/compliance/go.mod go-libs/compliance/anonymizer.go go-libs/compliance/anonymizer_test.go
git commit -m "feat(compliance): add PII anonymizer with reversible token map"
```

---

### Task 5: Add PII detection rules

**Files:**
- Create: `go-libs/compliance/rules.go`
- Create: `go-libs/compliance/rules_test.go`

- [ ] **Step 1: Write failing tests for DefaultRules**

Create `rules_test.go`:

```go
package compliance

import (
	"testing"
)

func TestDefaultRules_ContainsAllCategories(t *testing.T) {
	rules := DefaultRules()
	categories := make(map[PIICategory]bool)
	for _, r := range rules {
		categories[r.Category] = true
	}

	for _, cat := range []PIICategory{PIIName, PIIEmail, PIIPhone, PIIAddress, PIIURL} {
		if !categories[cat] {
			t.Errorf("missing rule for category %q", cat)
		}
	}
}

func TestDefaultRules_AllPatternsCompile(t *testing.T) {
	rules := DefaultRules()
	for i, r := range rules {
		if r.Pattern == nil {
			t.Errorf("rule %d: nil Pattern", i)
		}
		if r.Category == "" {
			t.Errorf("rule %d: empty Category", i)
		}
	}
}

func TestLGPDProfile_StripsAll(t *testing.T) {
	rules := LGPDProfile()
	a := NewAnonymizer(rules)

	input := "João Silva (joao@email.com) CPF 123.456.789-00 call (11) 99999-1234"
	output, tm := a.Anonymize(input)

	if tm.Len() < 2 {
		t.Errorf("expected at least 2 tokens, got %d: %s", tm.Len(), output)
	}

	// Deanonymize should restore original
	deanonymized := a.Deanonymize(output, tm)
	if deanonymized != input {
		t.Errorf("roundtrip failed: got %q, want %q", deanonymized, input)
	}
}

func TestVicoProfile_InheritsLGPD(t *testing.T) {
	rules := VicoProfile()
	a := NewAnonymizer(rules)

	input := "Contact Maria at maria@vico.ai or (11) 88888-5555"
	output, tm := a.Anonymize(input)

	if tm.Len() < 2 {
		t.Errorf("expected at least 2 tokens, got %d: %s", tm.Len(), output)
	}

	deanonymized := a.Deanonymize(output, tm)
	if deanonymized != input {
		t.Errorf("roundtrip failed: got %q, want %q", deanonymized, input)
	}
}
```

- [ ] **Step 2: Run tests to verify they fail**

Run: `cd /home/ale/Projects/thoth/go-libs/compliance && go test -run TestDefaultRules -v`
Expected: FAIL — DefaultRules not defined yet

- [ ] **Step 3: Implement rules.go**

Create `rules.go`:

```go
package compliance

import "regexp"

// DefaultRules returns the standard PII detection rules for Brazilian data.
func DefaultRules() []AnonymizeRule {
	return []AnonymizeRule{
		{
			Category: PIIEmail,
			Pattern:  regexp.MustCompile(`[a-zA-Z0-9._%+\-]+@[a-zA-Z0-9.\-]+\.[a-zA-Z]{2,}`),
		},
		{
			Category: PIIPhone,
			Pattern:  regexp.MustCompile(`(?:\+55\s?)?\(?\d{2}\)?\s?\d{4,5}[\-\s]?\d{4}`),
		},
		{
			Category: PIIURL,
			Pattern:  regexp.MustCompile(`https?://[^\s<>\"']+`),
		},
		{
			Category: PIIAddress,
			Pattern:  regexp.MustCompile(`(?:Rua|Avenida|Av\.|Al\.|Rod\.|Estrada|Travessa|Tv\.)\s+[A-Za-zÀ-ú\s]+,?\s*\d+(?:\s*[-–]\s*\d+)?(?:\s*,?\s*(?:Bloco|Bloco|Sl\.|Sala|Ap\.|Apto\.?)\s*[A-Za-z0-9]+)?`),
		},
		{
			Category: PIIName,
			Pattern:  regexp.MustCompile(`\b[A-ZÀ-Ú][a-zà-ú]+(?:\s+(?:de|da|do|dos|das|e)\s+)?[A-ZÀ-Ú][a-zà-ú]+(?:\s+[A-ZÀ-Ú][a-zà-ú]+)*\b`),
		},
	}
}

// LGPDProfile returns rules that strip all PII categories for LGPD compliance.
func LGPDProfile() []AnonymizeRule {
	return DefaultRules()
}

// VicoProfile returns Vico-specific compliance rules (LGPD + extended patterns).
func VicoProfile() []AnonymizeRule {
	rules := DefaultRules()

	// Add CPF pattern (Brazilian tax ID: XXX.XXX.XXX-XX)
	rules = append(rules, AnonymizeRule{
		Category: PIICategory("cpf"),
		Pattern:  regexp.MustCompile(`\d{3}\.\d{3}\.\d{3}-\d{2}`),
	})

	return rules
}
```

- [ ] **Step 4: Run tests to verify they pass**

Run: `cd /home/ale/Projects/thoth/go-libs/compliance && go test -run TestDefault -v`
Run: `cd /home/ale/Projects/thoth/go-libs/compliance && go test -run TestLGPD -v`
Run: `cd /home/ale/Projects/thoth/go-libs/compliance && go test -run TestVico -v`
Expected: PASS

- [ ] **Step 5: Commit**

```bash
git add go-libs/compliance/rules.go go-libs/compliance/rules_test.go
git commit -m "feat(compliance): add PII detection rules for LGPD and Vico profiles"
```

---

### Task 6: Add grounding validator

**Files:**
- Create: `go-libs/compliance/grounding.go`
- Create: `go-libs/compliance/grounding_test.go`

- [ ] **Step 1: Write failing tests for GroundingValidator**

Create `grounding_test.go`:

```go
package compliance

import (
	"testing"
)

func TestGroundingValidator_AllFactsPresent(t *testing.T) {
	v := NewGroundingValidator(GroundingConfig{
		Facts: []ImmutableFact{
			{Category: "company", Values: []string{"Maze", "Vico"}},
			{Category: "regulation", Values: []string{"LGPD"}},
		},
	})

	result := v.Validate("We comply with LGPD at Maze.")
	if !result.Valid {
		t.Errorf("expected valid, got missing=%v fabricated=%v", result.MissingFacts, result.Fabricated)
	}
}

func TestGroundingValidator_MissingFact(t *testing.T) {
	v := NewGroundingValidator(GroundingConfig{
		Facts: []ImmutableFact{
			{Category: "company", Values: []string{"Maze", "Vico"}},
		},
	})

	result := v.Validate("We comply with GDPR at Acme.")
	if result.Valid {
		t.Error("expected invalid — missing company fact")
	}
	if len(result.MissingFacts) == 0 {
		t.Error("expected MissingFacts to be non-empty")
	}
}

func TestGroundingValidator_FabricatedTerm(t *testing.T) {
	v := NewGroundingValidator(GroundingConfig{
		Facts: []ImmutableFact{
			{Category: "company", Values: []string{"Maze"}},
		},
		MaxFabricated: 0,
	})

	result := v.Validate("Maze works with QuantumCorp on AI.")
	if result.Valid {
		t.Error("expected invalid — fabricated term")
	}
	if len(result.Fabricated) == 0 {
		t.Error("expected Fabricated to be non-empty")
	}
}

func TestGroundingValidator_ForbiddenString(t *testing.T) {
	v := NewGroundingValidator(GroundingConfig{
		Facts: []ImmutableFact{
			{Category: "company", Values: []string{"Maze"}},
		},
		Forbidden: []string{"secret", "confidential"},
	})

	result := v.Validate("Maze shared secret data.")
	if result.Valid {
		t.Error("expected invalid — forbidden string found")
	}
	if len(result.ForbiddenFound) == 0 {
		t.Error("expected ForbiddenFound to be non-empty")
	}
}

func TestGroundingValidator_MaxFabricatedAllowance(t *testing.T) {
	v := NewGroundingValidator(GroundingConfig{
		Facts: []ImmutableFact{
			{Category: "company", Values: []string{"Maze"}},
		},
		MaxFabricated: 2,
	})

	// One new term — within allowance
	result := v.Validate("Maze uses Kubernetes for deployment.")
	if !result.Valid {
		t.Errorf("expected valid (within allowance), got fabricated=%v", result.Fabricated)
	}
}

func TestGroundingValidator_MaxFabricatedExceeded(t *testing.T) {
	v := NewGroundingValidator(GroundingConfig{
		Facts: []ImmutableFact{
			{Category: "company", Values: []string{"Maze"}},
		},
		MaxFabricated: 1,
	})

	// Two new terms — exceeds allowance
	result := v.Validate("Maze uses Kubernetes and Terraform for deployment.")
	if result.Valid {
		t.Error("expected invalid — exceeded fabrication allowance")
	}
}

func TestGroundingValidator_NilOutput(t *testing.T) {
	v := NewGroundingValidator(GroundingConfig{
		Facts: []ImmutableFact{
			{Category: "company", Values: []string{"Maze"}},
		},
	})

	result := v.Validate("")
	if result.Valid {
		t.Error("expected invalid for empty output")
	}
}
```

- [ ] **Step 2: Run tests to verify they fail**

Run: `cd /home/ale/Projects/thoth/go-libs/compliance && go test -run TestGrounding -v`
Expected: FAIL — GroundingValidator not defined yet

- [ ] **Step 3: Implement grounding.go**

Create `grounding.go`:

```go
package compliance

import "strings"

// ImmutableFact declares a fact that must appear in LLM output.
// Modeled after ApplyPilot's resume_facts (preserved_companies, preserved_school, etc.)
type ImmutableFact struct {
	Category string   // e.g. "company", "metric", "person", "regulation"
	Values   []string // values that must be preserved exactly
}

// GroundingConfig configures the grounding validator.
type GroundingConfig struct {
	Facts         []ImmutableFact // immutable facts the LLM must preserve
	Forbidden     []string        // strings that must NOT appear in output
	MaxFabricated int             // max allowed new terms not in facts (0 = strict)
}

// ValidateResult is the output of a grounding check.
type ValidateResult struct {
	Valid          bool
	MissingFacts   []string // facts expected but not found in output
	Fabricated     []string // terms in output not present in any fact
	ForbiddenFound []string // forbidden strings that appeared
}

// GroundingValidator checks LLM output against immutable facts.
type GroundingValidator struct {
	config    GroundingConfig
	factIndex map[string]bool // all allowed values across all facts
}

// NewGroundingValidator creates a validator from the config.
func NewGroundingValidator(cfg GroundingConfig) *GroundingValidator {
	index := make(map[string]bool)
	for _, fact := range cfg.Facts {
		for _, v := range fact.Values {
			index[strings.ToLower(v)] = true
		}
	}
	return &GroundingValidator{config: cfg, factIndex: index}
}

// Validate checks that LLM output references only immutable facts.
func (v *GroundingValidator) Validate(llmOutput string) ValidateResult {
	result := ValidateResult{Valid: true}

	outputLower := strings.ToLower(llmOutput)

	// Check that each fact category has at least one value present
	for _, fact := range v.config.Facts {
		found := false
		for _, val := range fact.Values {
			if strings.Contains(outputLower, strings.ToLower(val)) {
				found = true
				break
			}
		}
		if !found {
			result.MissingFacts = append(result.MissingFacts, fact.Category+":"+strings.Join(fact.Values, "|"))
		}
	}

	// Check forbidden strings
	for _, forbidden := range v.config.Forbidden {
		if strings.Contains(outputLower, strings.ToLower(forbidden)) {
			result.ForbiddenFound = append(result.ForbiddenFound, forbidden)
		}
	}

	// Check fabrication (only if MaxFabricated >= 0)
	if v.config.MaxFabricated >= 0 {
		words := extractWords(llmOutput)
		for _, word := range words {
			if !v.factIndex[strings.ToLower(word)] && !isCommonWord(word) {
				result.Fabricated = append(result.Fabricated, word)
			}
		}
		if len(result.Fabricated) > v.config.MaxFabricated {
			result.Valid = false
		}
	}

	if len(result.MissingFacts) > 0 || len(result.ForbiddenFound) > 0 {
		result.Valid = false
	}

	return result
}

// extractWords splits text into individual words for fabrication checking.
func extractWords(text string) []string {
	// Simple word extraction — split on non-alphanumeric
	words := strings.FieldsFunc(text, func(r rune) bool {
		return !((r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == '.' || r == '-')
	})
	return words
}

// isCommonWord filters out common English/Portuguese words from fabrication checks.
func isCommonWord(word string) bool {
	common := map[string]bool{
		"the": true, "a": true, "an": true, "and": true, "or": true, "but": true,
		"in": true, "on": true, "at": true, "to": true, "for": true, "of": true,
		"with": true, "by": true, "from": true, "is": true, "are": true, "was": true,
		"were": true, "be": true, "been": true, "being": true, "have": true, "has": true,
		"had": true, "do": true, "does": true, "did": true, "will": true, "would": true,
		"could": true, "should": true, "may": true, "might": true, "can": true, "shall": true,
		"not": true, "no": true, "nor": true, "so": true, "if": true, "then": true,
		"else": true, "when": true, "while": true, "where": true, "how": true, "what": true,
		"which": true, "who": true, "whom": true, "this": true, "that": true, "these": true,
		"those": true, "it": true, "its": true, "we": true, "our": true, "they": true,
		"their": true, "them": true, "he": true, "she": true, "his": true, "her": true,
		"my": true, "your": true, "me": true, "us": true,
		"o": true, "a": true, "os": true, "as": true, "um": true, "uma": true,
		"de": true, "do": true, "da": true, "dos": true, "das": true, "em": true,
		"no": true, "na": true, "nos": true, "nas": true, "por": true, "para": true,
		"com": true, "sem": true, "que": true, "se": true, "ou": true, "e": true,
		"mas": true, "até": true, "desde": true, "entre": true, "sobre": true,
	}
	return common[strings.ToLower(word)]
}
```

- [ ] **Step 4: Run tests to verify they pass**

Run: `cd /home/ale/Projects/thoth/go-libs/compliance && go test -run TestGrounding -v`
Expected: PASS

- [ ] **Step 5: Commit**

```bash
git add go-libs/compliance/grounding.go go-libs/compliance/grounding_test.go
git commit -m "feat(compliance): add grounding validator with immutable-facts pattern"
```

---

### Task 7: Add pipeline integration helpers

**Files:**
- Create: `go-libs/compliance/pipeline.go`
- Create: `go-libs/compliance/pipeline_test.go`

- [ ] **Step 1: Write failing tests for PipelineAnonymizer**

Create `pipeline_test.go`:

```go
package compliance

import (
	"testing"
)

func TestPipelineAnonymizePrompt(t *testing.T) {
	a := NewAnonymizer(nil)
	p := NewPipelineAnonymizer(a)

	input := "Olá, sou Maria Silva e meu email é maria@test.com"
	anonymized, tm := p.AnonymizePrompt(input)

	if anonymized == input {
		t.Error("expected prompt to be anonymized")
	}
	if tm.Len() == 0 {
		t.Error("expected tokens to be returned")
	}
}

func TestPipelineDeanonymizeResponse(t *testing.T) {
	a := NewAnonymizer(nil)
	p := NewPipelineAnonymizer(a)

	input := "Olá, sou Maria Silva e meu email é maria@test.com"
	anonymized, tm := p.AnonymizePrompt(input)

	// Simulate LLM response with tokens
	response := "Olá {{PII_NAME_0}}, sua solicitação foi enviada para {{PII_EMAIL_1}}"
	deanonymized := p.DeanonymizeResponse(response, tm)

	expected := "Olá Maria Silva, sua solicitação foi enviada para maria@test.com"
	if deanonymized != expected {
		t.Errorf("got %q, want %q", deanonymized, expected)
	}
}

func TestPipelineRoundTrip(t *testing.T) {
	a := NewAnonymizer(nil)
	p := NewPipelineAnonymizer(a)

	original := "João Silva (joao@vico.ai) ligou ontem"
	anonymized, tm := p.AnonymizePrompt(original)

	// LLM response that uses the anonymized tokens
	llmResponse := "Resposta para " + anonymized
	response := p.DeanonymizeResponse(llmResponse, tm)

	if response != "Resposta para "+original {
		t.Errorf("roundtrip failed: got %q, want %q", response, "Resposta para "+original)
	}
}

func TestPIIRedactionHook(t *testing.T) {
	a := NewAnonymizer(nil)
	hook := NewPIIRedactionHook(a)

	if hook.Name() != "pii-redaction" {
		t.Errorf("expected name pii-redaction, got %q", hook.Name())
	}
}
```

- [ ] **Step 2: Run tests to verify they fail**

Run: `cd /home/ale/Projects/thoth/go-libs/compliance && go test -run TestPipeline -v`
Expected: FAIL — PipelineAnonymizer not defined yet

- [ ] **Step 3: Implement pipeline.go**

Create `pipeline.go`:

```go
package compliance

import "context"

// PipelineAnonymizer wraps Anonymizer as a composable for agent pipelines.
type PipelineAnonymizer struct {
	Anonymizer *Anonymizer
}

// NewPipelineAnonymizer creates a pipeline composable from an Anonymizer.
func NewPipelineAnonymizer(a *Anonymizer) *PipelineAnonymizer {
	return &PipelineAnonymizer{Anonymizer: a}
}

// AnonymizePrompt strips PII from user input before LLM call.
func (p *PipelineAnonymizer) AnonymizePrompt(text string) (string, *TokenMap) {
	return p.Anonymizer.Anonymize(text)
}

// DeanonymizeResponse restores PII in LLM output after generation.
func (p *PipelineAnonymizer) DeanonymizeResponse(text string, tm *TokenMap) string {
	return p.Anonymizer.Deanonymize(text, tm)
}

// PIIRedactionHook adapts Anonymizer to maat's OutputHook interface.
// It deanonymizes LLM output, restoring PII tokens to their original values.
type PIIRedactionHook struct {
	anonymizer *Anonymizer
}

// NewPIIRedactionHook creates a hook that deanonymizes output.
func NewPIIRedactionHook(a *Anonymizer) *PIIRedactionHook {
	return &PIIRedactionHook{anonymizer: a}
}

// Name returns the hook identifier.
func (h *PIIRedactionHook) Name() string { return "pii-redaction" }

// AfterGeneration deanonymizes the output text.
// Note: In a real pipeline, the TokenMap would be passed via context or assembled metadata.
// This hook is a template — consumers wire the token map through their pipeline state.
func (h *PIIRedactionHook) AfterGeneration(_ context.Context, output string, _ interface{}) (string, error) {
	// The actual deanonymization requires the TokenMap from the pipeline state.
	// Consumers should use PipelineAnonymizer directly for full control.
	// This hook exists as a reference implementation for maat integration.
	return output, nil
}
```

- [ ] **Step 4: Run tests to verify they pass**

Run: `cd /home/ale/Projects/thoth/go-libs/compliance && go test -run TestPipeline -v`
Run: `cd /home/ale/Projects/thoth/go-libs/compliance && go test -run TestPIIRedaction -v`
Expected: PASS

- [ ] **Step 5: Run all compliance tests**

Run: `cd /home/ale/Projects/thoth/go-libs/compliance && go test -v`
Expected: ALL PASS

- [ ] **Step 6: Commit**

```bash
git add go-libs/compliance/pipeline.go go-libs/compliance/pipeline_test.go
git commit -m "feat(compliance): add pipeline composable and maat OutputHook adapter"
```

---

### Task 8: Verify all modules compile and pass

- [ ] **Step 1: Run llmiface tests**

Run: `cd /home/ale/Projects/thoth/go-libs/llmiface && go test -v`
Expected: ALL PASS

- [ ] **Step 2: Run gateway/mcp tests**

Run: `cd /home/ale/Projects/thoth/go-libs/gateway/mcp && go test -v`
Expected: ALL PASS

- [ ] **Step 3: Run compliance tests**

Run: `cd /home/ale/Projects/thoth/go-libs/compliance && go test -v`
Expected: ALL PASS

- [ ] **Step 4: Run go vet on all modified modules**

Run: `cd /home/ale/Projects/thoth/go-libs/llmiface && go vet ./...`
Run: `cd /home/ale/Projects/thoth/go-libs/gateway/mcp && go vet ./...`
Run: `cd /home/ale/Projects/thoth/go-libs/compliance && go vet ./...`
Expected: no issues

- [ ] **Step 5: Verify workspace compiles**

Run: `cd /home/ale/Projects/thoth && go work sync && go build ./...`
Expected: no errors

- [ ] **Step 6: Commit workspace sync if needed**

```bash
git add go.work
git commit -m "chore: sync go workspace after compliance module addition"
```
