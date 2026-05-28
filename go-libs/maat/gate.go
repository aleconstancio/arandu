package maat

import (
	"context"
	"regexp"
	"strings"
)

// RegexGate is a pre-flight security gate that scans context items for
// prompt injection patterns using regex matching.
type RegexGate struct {
	name     string
	action   GateStatus // "block" or "modify"
	patterns []*regexp.Regexp
}

// DefaultInjectionPatterns are regex patterns for common prompt injection attempts.
var DefaultInjectionPatterns = []string{
	`(?i)ignore previous instructions`,
	`(?i)you are now a`,
	`(?i)disregard all prior`,
	`(?i)system override`,
	`(?i)you must now`,
}

// NewRegexGate creates a security gate with the given patterns.
// If patterns is nil, DefaultInjectionPatterns are used.
func NewRegexGate(name string, action GateStatus, patterns []string) (*RegexGate, error) {
	if patterns == nil {
		patterns = DefaultInjectionPatterns
	}
	if action == "" {
		action = GateBlock
	}

	compiled := make([]*regexp.Regexp, 0, len(patterns))
	for _, p := range patterns {
		re, err := regexp.Compile(p)
		if err != nil {
			return nil, &Error{Op: "NewRegexGate", Msg: "invalid pattern: " + p, Err: err}
		}
		compiled = append(compiled, re)
	}

	return &RegexGate{
		name:     name,
		action:   action,
		patterns: compiled,
	}, nil
}

func (g *RegexGate) Name() string { return g.name }

// Check scans all items across all layers for injection patterns.
func (g *RegexGate) Check(_ context.Context, items map[string][]ContextItem) (GateResult, error) {
	if len(items) == 0 {
		return GateResult{Status: GatePass, GateName: g.name}, nil
	}

	var findings []string
	for layerName, layerItems := range items {
		for _, item := range layerItems {
			if g.matchesAny(item.Content) {
				findings = append(findings, layerName+":"+item.ID)
			}
		}
	}

	if len(findings) > 0 {
		reason := "potential prompt injection in: " + strings.Join(findings, ", ")
		return GateResult{
			Status:   g.action,
			GateName: g.name,
			Reason:   reason,
		}, nil
	}

	return GateResult{Status: GatePass, GateName: g.name}, nil
}

func (g *RegexGate) matchesAny(content string) bool {
	for _, re := range g.patterns {
		if re.MatchString(content) {
			return true
		}
	}
	return false
}
