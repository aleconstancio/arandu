package packs

import (
	"fmt"
	"sort"
	"strings"
)

const (
	placeholderOpen  = "{{"
	placeholderClose = "}}"
)

// ExtractPlaceholders returns the unique placeholder names in content, in
// order of first appearance. The syntax is {{name}}, with optional whitespace
// inside the braces. Names start with a letter or underscore and continue with
// letters, digits, or underscores.
//
// Closing braces without a matching opener are treated as literal text so
// prompts may contain JSON examples such as {"a":{"b":1}}. Extraction is
// purely syntactic; no templating engine is used.
func ExtractPlaceholders(content string) ([]string, error) {
	var names []string
	seen := make(map[string]struct{})

	offset := 0
	rest := content
	for {
		start := strings.Index(rest, placeholderOpen)
		if start < 0 {
			break
		}

		afterOpen := start + len(placeholderOpen)
		relEnd := strings.Index(rest[afterOpen:], placeholderClose)
		if relEnd < 0 {
			return nil, fmt.Errorf("%w: unclosed %q at byte %d", ErrInvalidPlaceholder, placeholderOpen, offset+start)
		}
		end := afterOpen + relEnd
		name := strings.TrimSpace(rest[afterOpen:end])
		if !validPlaceholderName(name) {
			return nil, fmt.Errorf("%w: %q is not a valid placeholder name", ErrInvalidPlaceholder, name)
		}
		if _, ok := seen[name]; !ok {
			seen[name] = struct{}{}
			names = append(names, name)
		}

		offset += end + len(placeholderClose)
		rest = rest[end+len(placeholderClose):]
	}

	return names, nil
}

// ValidatePlaceholders checks that content has well-formed placeholders and
// that values supplies exactly one entry for every placeholder.
func ValidatePlaceholders(content string, values map[string]string) error {
	names, err := ExtractPlaceholders(content)
	if err != nil {
		return err
	}

	known := make(map[string]struct{}, len(names))
	for _, name := range names {
		known[name] = struct{}{}
	}

	var missing []string
	for _, name := range names {
		if _, ok := values[name]; !ok {
			missing = append(missing, name)
		}
	}

	var unknown []string
	for name := range values {
		if _, ok := known[name]; !ok {
			unknown = append(unknown, name)
		}
	}
	sort.Strings(unknown)

	if len(missing) == 0 && len(unknown) == 0 {
		return nil
	}

	var problems []string
	if len(missing) > 0 {
		problems = append(problems, "missing values for "+strings.Join(missing, ", "))
	}
	if len(unknown) > 0 {
		problems = append(problems, "unknown values for "+strings.Join(unknown, ", "))
	}
	return fmt.Errorf("%w: %s", ErrInvalidPlaceholder, strings.Join(problems, "; "))
}

func validPlaceholderName(name string) bool {
	if name == "" {
		return false
	}
	for i := 0; i < len(name); i++ {
		c := name[i]
		switch {
		case c == '_':
		case c >= 'a' && c <= 'z':
		case c >= 'A' && c <= 'Z':
		case i > 0 && c >= '0' && c <= '9':
		default:
			return false
		}
	}
	return true
}
