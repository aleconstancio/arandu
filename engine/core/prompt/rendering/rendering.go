// Package rendering provides context rendering implementations for prompt assembly.
package rendering

import (
	"fmt"
	"html"
	"regexp"
	"strings"

	"github.com/aleconstancio/arandu/v2/engine/core/prompt/promptcore"
)

var tagSanitizeRe = regexp.MustCompile(`[^a-zA-Z0-9_-]`)

// XMLRenderer renders assembled context as XML-tagged sections with proper escaping.
type XMLRenderer struct{}

// RenderPreamble renders the preamble section as XML-tagged output with proper HTML escaping.
// It includes role, audience, style, instructions, constraints, and grounding instructions.
func (r *XMLRenderer) RenderPreamble(preamble promptcore.Preamble, groundingInstructions string) string {
	var b strings.Builder
	b.WriteString("<PREAMBLE>\n")
	if preamble.Role != "" {
		fmt.Fprintf(&b, "  Role: %s\n", html.EscapeString(preamble.Role))
	}
	if preamble.Audience != "" {
		fmt.Fprintf(&b, "  Audience: %s\n", html.EscapeString(preamble.Audience))
	}
	if preamble.Style != "" {
		fmt.Fprintf(&b, "  Style: %s\n", html.EscapeString(preamble.Style))
	}
	if len(preamble.Instructions) > 0 {
		b.WriteString("  Instructions:\n")
		for _, inst := range preamble.Instructions {
			fmt.Fprintf(&b, "    - %s\n", html.EscapeString(inst))
		}
	}
	if len(preamble.Constraints) > 0 {
		b.WriteString("  Constraints:\n")
		for _, c := range preamble.Constraints {
			fmt.Fprintf(&b, "    - %s\n", html.EscapeString(c))
		}
	}
	if groundingInstructions != "" {
		b.WriteString("  Grounding:\n")
		for _, line := range strings.Split(groundingInstructions, "\n") {
			trimmed := strings.TrimSpace(line)
			if trimmed != "" {
				fmt.Fprintf(&b, "    %s\n", html.EscapeString(trimmed))
			}
		}
	}
	b.WriteString("</PREAMBLE>")
	return b.String()
}

// RenderContext renders the allocated context items as XML-tagged layer sections.
// It includes runtime budget metadata, per-layer token usage, truncation flags,
// and HTML-escaped item content with anchor IDs.
func (r *XMLRenderer) RenderContext(
	items map[string][]promptcore.ContextItem,
	layers []promptcore.Layer,
	tokenUsage map[string]int,
	truncated []string,
	report *promptcore.BudgetReport,
) string {
	var b strings.Builder

	if report != nil {
		fmt.Fprintf(&b, `<RUNTIME total_budget="%d" used_tokens="%d" remaining_tokens="%d" />`+"\n",
			report.Total, report.Used, report.Remaining)
	}

	for _, layer := range layers {
		layerItems := items[layer.Name]
		isTruncated := promptcore.ContainsStr(truncated, layer.Name)
		if len(layerItems) == 0 && !isTruncated {
			continue
		}

		tokens := tokenUsage[layer.Name]
		tag := sanitizeTag(layer.Name)
		safeUsage := html.EscapeString(layer.Usage)

		fmt.Fprintf(&b, `<%s usage="%s" items="%d" tokens="%d"`, tag, safeUsage, len(layerItems), tokens)
		if isTruncated {
			b.WriteString(` truncated="true"`)
		}
		b.WriteString(">\n")

		for _, item := range layerItems {
			safeContent := html.EscapeString(item.Content)
			safeID := html.EscapeString(item.ID)
			fmt.Fprintf(&b, "  - [id=%s] %s\n", safeID, safeContent)
		}

		fmt.Fprintf(&b, "</%s>\n\n", tag)
	}

	return b.String()
}

func sanitizeTag(name string) string {
	return SanitizeTag(name)
}

// SanitizeTag converts a layer name into a valid XML tag.
func SanitizeTag(name string) string {
	tag := tagSanitizeRe.ReplaceAllString(strings.ToUpper(name), "_")
	if len(tag) > 0 && tag[0] >= '0' && tag[0] <= '9' {
		tag = "_" + tag
	}
	if tag == "" {
		tag = "LAYER"
	}
	return tag
}
