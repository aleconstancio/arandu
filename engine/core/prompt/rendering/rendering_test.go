package rendering

import (
	"strings"
	"testing"

	"github.com/aleconstancio/arandu/v2/engine/core/prompt/promptcore"
)

func TestXMLRenderer_RenderPreamble(t *testing.T) {
	r := &XMLRenderer{}
	p := promptcore.Preamble{
		Role:         "Legal Assistant",
		Audience:     "Lawyers",
		Style:        "Formal",
		Instructions: []string{"Be precise", "Cite sources"},
		Constraints:  []string{"No speculation"},
	}

	result := r.RenderPreamble(p, "Use format [kb:{id}]")

	if !strings.Contains(result, "<PREAMBLE>") {
		t.Error("expected <PREAMBLE> tag")
	}
	if !strings.Contains(result, "Legal Assistant") {
		t.Error("expected role in output")
	}
	if !strings.Contains(result, "Be precise") {
		t.Error("expected instructions in output")
	}
	if !strings.Contains(result, "Use format") {
		t.Error("expected grounding instructions in output")
	}
}

func TestXMLRenderer_RenderPreamble_HTMLEscaping(t *testing.T) {
	r := &XMLRenderer{}
	p := promptcore.Preamble{Role: "Role with <script>alert('xss')</script>"}

	result := r.RenderPreamble(p, "")
	if strings.Contains(result, "<script>") {
		t.Error("expected HTML escaping for role")
	}
	if !strings.Contains(result, "&lt;script&gt;") {
		t.Error("expected escaped tags in output")
	}
}

func TestXMLRenderer_RenderPreamble_EmptySections(t *testing.T) {
	r := &XMLRenderer{}
	result := r.RenderPreamble(promptcore.Preamble{}, "")
	if !strings.Contains(result, "<PREAMBLE>") {
		t.Error("expected PREAMBLE tag even for empty preamble")
	}
}

func TestXMLRenderer_RenderContext(t *testing.T) {
	r := &XMLRenderer{}
	items := map[string][]promptcore.ContextItem{
		"kb": {{ID: "doc-1", Content: "Legal text here", TokenCount: 50}},
	}
	layers := []promptcore.Layer{
		{Name: "kb", Priority: 1, MaxTokens: 1000, Usage: "knowledge base"},
	}

	result := r.RenderContext(items, layers, map[string]int{"kb": 50}, nil, nil)

	if !strings.Contains(result, "doc-1") {
		t.Error("expected item ID in output")
	}
	if !strings.Contains(result, "Legal text here") {
		t.Error("expected item content in output")
	}
	if !strings.Contains(result, `usage="knowledge base"`) {
		t.Error("expected usage attribute")
	}
}

func TestXMLRenderer_RenderContext_Truncated(t *testing.T) {
	r := &XMLRenderer{}
	items := map[string][]promptcore.ContextItem{
		"kb": {{ID: "1", Content: "text"}},
	}
	layers := []promptcore.Layer{
		{Name: "kb", Priority: 1, MaxTokens: 100},
	}

	result := r.RenderContext(items, layers, map[string]int{"kb": 10}, []string{"kb"}, nil)

	if !strings.Contains(result, `truncated="true"`) {
		t.Error("expected truncated attribute")
	}
}

func TestXMLRenderer_RenderContext_WithReport(t *testing.T) {
	r := &XMLRenderer{}
	report := &promptcore.BudgetReport{Total: 1000, Used: 500, Remaining: 500}

	result := r.RenderContext(nil, nil, nil, nil, report)

	if !strings.Contains(result, "total_budget") {
		t.Error("expected total_budget in RUNTIME tag")
	}
}

func TestSanitizeTag(t *testing.T) {
	tests := []struct {
		input string
		want  string
	}{
		{"knowledge-base", "KNOWLEDGE-BASE"},
		{"simple", "SIMPLE"},
		{"123-start", "_123-START"},
		{"", "LAYER"},
		{"a@b#c", "A_B_C"},
	}

	for _, tt := range tests {
		got := SanitizeTag(tt.input)
		if got != tt.want {
			t.Errorf("SanitizeTag(%q) = %q, want %q", tt.input, got, tt.want)
		}
	}
}

func TestXMLRenderer_RenderContext_SkipsEmptyLayers(t *testing.T) {
	r := &XMLRenderer{}
	layers := []promptcore.Layer{
		{Name: "empty", Priority: 1, MaxTokens: 100},
	}

	result := r.RenderContext(nil, layers, nil, nil, nil)

	if strings.Contains(result, "EMPTY") {
		t.Error("expected empty layer to be skipped")
	}
}
