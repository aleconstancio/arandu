package shared

import (
	"encoding/json"
	"fmt"
	"regexp"
	"strings"
)

var (
	trailingCommaObject = regexp.MustCompile(`,\s*}`)
	trailingCommaArray  = regexp.MustCompile(`,\s*]`)
)

// ParseLLMJSON attempts to parse JSON from LLM output, handling common issues:
// - Markdown code block wrapping (```json ... ```)
// - Trailing commas before closing braces/brackets
// - JSON embedded in conversational text
// - Leading/trailing whitespace
func ParseLLMJSON(s string, v any) error {
	cleaned := CleanLLMJSON(s)
	if err := json.Unmarshal([]byte(cleaned), v); err != nil {
		return fmt.Errorf("json parse failed on cleaned content: %w (cleaned: %s)", err, cleaned)
	}
	return nil
}

// CleanLLMJSON cleans LLM JSON output by removing markdown wrapping,
// fixing trailing commas, and extracting JSON from conversational text.
func CleanLLMJSON(s string) string {
	cleaned := strings.TrimSpace(s)

	// Strip markdown block formatting
	if strings.HasPrefix(cleaned, "```json") {
		cleaned = strings.TrimPrefix(cleaned, "```json")
		cleaned = strings.TrimSuffix(cleaned, "```")
	} else if strings.HasPrefix(cleaned, "```") {
		cleaned = strings.TrimPrefix(cleaned, "```")
		cleaned = strings.TrimSuffix(cleaned, "```")
	}
	cleaned = strings.TrimSpace(cleaned)

	// Extract JSON object/array from conversational text
	if leftBrace := strings.Index(cleaned, "{"); leftBrace != -1 {
		if rightBrace := strings.LastIndex(cleaned, "}"); rightBrace > leftBrace {
			cleaned = cleaned[leftBrace : rightBrace+1]
		}
	} else if leftBracket := strings.Index(cleaned, "["); leftBracket != -1 {
		if rightBracket := strings.LastIndex(cleaned, "]"); rightBracket > leftBracket {
			cleaned = cleaned[leftBracket : rightBracket+1]
		}
	}

	// Fix trailing commas
	cleaned = trailingCommaObject.ReplaceAllString(cleaned, "}")
	cleaned = trailingCommaArray.ReplaceAllString(cleaned, "]")

	return strings.TrimSpace(cleaned)
}
