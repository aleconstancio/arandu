package prompt

import (
	"strings"
	"testing"
)

func TestXMLRendererRenderPreambleFull(t *testing.T) {
	r := &XMLRenderer{}
	p := Preamble{
		Role:     "Expert",
		Audience: "Lawyers",
		Style:    "Precise",
		Instructions: []string{
			"Always cite sources.",
			"Be concise.",
		},
		Constraints: []string{
			"No speculation.",
		},
	}

	output := r.RenderPreamble(p, "CITATION REQUIRED: source:{layer}:{id}")

	if !strings.Contains(output, "<PREAMBLE>") {
		t.Error("output should contain <PREAMBLE> tag")
	}
	if !strings.Contains(output, "</PREAMBLE>") {
		t.Error("output should contain </PREAMBLE> closing tag")
	}
	if !strings.Contains(output, "Expert") {
		t.Error("output should contain Role")
	}
	if !strings.Contains(output, "Lawyers") {
		t.Error("output should contain Audience")
	}
	if !strings.Contains(output, "Precise") {
		t.Error("output should contain Style")
	}
	if !strings.Contains(output, "Always cite sources") {
		t.Error("output should contain instructions")
	}
	if !strings.Contains(output, "No speculation") {
		t.Error("output should contain constraints")
	}
	if !strings.Contains(output, "CITATION REQUIRED") {
		t.Error("output should contain grounding instructions")
	}
}

func TestXMLRendererRenderPreambleMinimal(t *testing.T) {
	r := &XMLRenderer{}
	p := Preamble{}

	output := r.RenderPreamble(p, "")

	if !strings.Contains(output, "<PREAMBLE>") {
		t.Error("even minimal preamble should have opening tag")
	}
	if !strings.Contains(output, "</PREAMBLE>") {
		t.Error("even minimal preamble should have closing tag")
	}
}

func TestXMLRendererRenderPreambleNoGrounding(t *testing.T) {
	r := &XMLRenderer{}
	p := Preamble{Role: "Bot"}

	output := r.RenderPreamble(p, "")

	if strings.Contains(output, "Grounding:") {
		t.Error("no Grounding section should appear when grounding is empty")
	}
}

func TestXMLRendererRenderPreambleEscapesHTML(t *testing.T) {
	r := &XMLRenderer{}
	p := Preamble{
		Role:         "<malicious>",
		Instructions: []string{"<script>alert(1)</script>"},
	}

	output := r.RenderPreamble(p, "")

	if strings.Contains(output, "<malicious>") {
		t.Error("HTML should be escaped in role")
	}
	if strings.Contains(output, "<script>") {
		t.Error("HTML tags in instructions should be escaped")
	}
}

func TestXMLRendererRenderContextWithItems(t *testing.T) {
	r := &XMLRenderer{}
	items := map[string][]ContextItem{
		"DOCUMENTS": {
			{ID: "doc-1", Content: "Some legal text", Relevance: 1.0, TokenCount: 100},
			{ID: "doc-2", Content: "More context", Relevance: 0.8, TokenCount: 80},
		},
	}
	layers := []Layer{
		{Name: "DOCUMENTS", Priority: 100, Usage: "Legal documents for analysis"},
	}
	tokenUsage := map[string]int{"DOCUMENTS": 180}
	report := &BudgetReport{Total: 1000, Used: 180, Remaining: 820}

	output := r.RenderContext(items, layers, tokenUsage, nil, report)

	if !strings.Contains(output, "<DOCUMENTS") {
		t.Error("output should contain layer tag with sanitized name")
	}
	if !strings.Contains(output, "</DOCUMENTS>") {
		t.Error("output should contain closing layer tag")
	}
	if !strings.Contains(output, "[id=doc-1]") {
		t.Error("output should contain item ID")
	}
	if !strings.Contains(output, "Some legal text") {
		t.Error("output should contain item content")
	}
	if !strings.Contains(output, `items="2"`) {
		t.Error("output should contain item count")
	}
	if !strings.Contains(output, `tokens="180"`) {
		t.Error("output should contain token count")
	}
	if !strings.Contains(output, `<RUNTIME`) {
		t.Error("output should contain runtime budget report")
	}
}

func TestXMLRendererRenderContextTruncatedLayer(t *testing.T) {
	r := &XMLRenderer{}
	items := map[string][]ContextItem{
		"DOCS": {{ID: "d1", Content: "text", Relevance: 1.0, TokenCount: 50}},
	}
	layers := []Layer{
		{Name: "DOCS", Priority: 100, Usage: "docs"},
	}
	tokenUsage := map[string]int{"DOCS": 50}

	output := r.RenderContext(items, layers, tokenUsage, []string{"DOCS"}, nil)

	if !strings.Contains(output, `truncated="true"`) {
		t.Error("truncated layer should have truncated=true attribute")
	}
}

func TestXMLRendererRenderContextEmptyLayerSkipped(t *testing.T) {
	r := &XMLRenderer{}
	items := map[string][]ContextItem{
		"EMPTY":  {},
		"FILLED": {{ID: "f1", Content: "content", Relevance: 1.0, TokenCount: 10}},
	}
	layers := []Layer{
		{Name: "EMPTY", Priority: 100},
		{Name: "FILLED", Priority: 50},
	}
	tokenUsage := map[string]int{"EMPTY": 0, "FILLED": 10}

	output := r.RenderContext(items, layers, tokenUsage, nil, nil)

	if strings.Contains(output, "<EMPTY") {
		t.Error("empty layer without truncation should be skipped")
	}
	if !strings.Contains(output, "<FILLED") {
		t.Error("filled layer should appear")
	}
}

func TestXMLRendererRenderContextEscapesContent(t *testing.T) {
	r := &XMLRenderer{}
	items := map[string][]ContextItem{
		"TEST": {{ID: "x", Content: "<script>evil</script>", Relevance: 1.0, TokenCount: 10}},
	}
	layers := []Layer{{Name: "TEST", Priority: 100}}

	output := r.RenderContext(items, layers, map[string]int{"TEST": 10}, nil, nil)

	if strings.Contains(output, "<script>") {
		t.Error("content HTML should be escaped")
	}
}

func TestSanitizeTagBasic(t *testing.T) {
	tests := []struct {
		input, expected string
	}{
		{"documents", "DOCUMENTS"},
		{"legal-doctrine", "LEGAL-DOCTRINE"},
		{"Case Law", "CASE_LAW"},
		{"123start", "_123START"},
		{"!!!special!!!", "___SPECIAL___"},
		{"", "LAYER"},
		{"a.b@c#d", "A_B_C_D"},
	}

	for _, tt := range tests {
		result := sanitizeTag(tt.input)
		if result != tt.expected {
			t.Errorf("sanitizeTag(%q) = %q, want %q", tt.input, result, tt.expected)
		}
	}
}

func TestXMLRendererRenderContextHonorsLayerOrder(t *testing.T) {
	r := &XMLRenderer{}
	items := map[string][]ContextItem{
		"KNOWLEDGE":    {{ID: "k1", Content: "knowledge", Relevance: 1.0, TokenCount: 10}},
		"CONVERSATION": {{ID: "c1", Content: "chat", Relevance: 0.5, TokenCount: 10}},
	}
	// Layers are sorted by the Engine before RenderContext is called.
	// Knowledge-first ordering: knowledge layers first, then by priority descending.
	layers := []Layer{
		{Name: "KNOWLEDGE", Priority: 50, IsKnowledge: true},
		{Name: "CONVERSATION", Priority: 100, IsKnowledge: false},
	}
	tokenUsage := map[string]int{"KNOWLEDGE": 10, "CONVERSATION": 10}

	output := r.RenderContext(items, layers, tokenUsage, nil, nil)

	knowledgeIdx := strings.Index(output, "<KNOWLEDGE")
	convIdx := strings.Index(output, "<CONVERSATION")

	if knowledgeIdx < 0 || convIdx < 0 {
		t.Fatal("both layers should appear")
	}
	if knowledgeIdx > convIdx {
		t.Error("knowledge layer should appear before non-knowledge layer")
	}
}
