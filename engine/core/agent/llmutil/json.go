package llmutil

import (
	"encoding/json"
	"regexp"
	"strings"
)

var (
	reTrailingCommaObject = regexp.MustCompile(`,\s*}`)
	reTrailingCommaArray  = regexp.MustCompile(`,\s*]`)
)

// CleanLLMJSON cleans JSON output from LLMs.
// It removes trailing commas, extracts JSON from markdown, and fixes common issues.
func CleanLLMJSON(s string) string {
	cleaned := strings.TrimSpace(s)

	if strings.HasPrefix(cleaned, "```json") {
		cleaned = strings.TrimPrefix(cleaned, "```json")
		cleaned = strings.TrimSuffix(cleaned, "```")
	} else if strings.HasPrefix(cleaned, "```") {
		cleaned = strings.TrimPrefix(cleaned, "```")
		cleaned = strings.TrimSuffix(cleaned, "```")
	}
	cleaned = strings.TrimSpace(cleaned)

	if leftBrace := strings.Index(cleaned, "{"); leftBrace != -1 {
		if rightBrace := strings.LastIndex(cleaned, "}"); rightBrace > leftBrace {
			cleaned = cleaned[leftBrace : rightBrace+1]
		}
	} else if leftBracket := strings.Index(cleaned, "["); leftBracket != -1 {
		if rightBracket := strings.LastIndex(cleaned, "]"); rightBracket > leftBracket {
			cleaned = cleaned[leftBracket : rightBracket+1]
		}
	}

	cleaned = reTrailingCommaObject.ReplaceAllString(cleaned, "}")
	cleaned = reTrailingCommaArray.ReplaceAllString(cleaned, "]")

	return strings.TrimSpace(cleaned)
}

// ParseJSON parses JSON with cleaning.
func ParseJSON(s string, v any) error {
	cleaned := CleanLLMJSON(s)
	if err := json.Unmarshal([]byte(cleaned), v); err != nil {
		return err
	}
	return nil
}
