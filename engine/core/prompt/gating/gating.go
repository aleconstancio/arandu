// Package gating provides pre-flight and post-flight compliance gates for prompt assembly.
package gating

import (
	"context"
	"regexp"
	"strings"

	"github.com/aleconstancio/arandu/v2/engine/core/errors"
	"github.com/aleconstancio/arandu/v2/engine/core/prompt/promptcore"
)

// RegexGate is a pre-flight security gate that scans context items for
// prompt injection patterns using regex matching.
type RegexGate struct {
	name     string
	action   promptcore.GateStatus // "block" or "modify"
	patterns []*regexp.Regexp
}

// DefaultInjectionPatterns are regex patterns for common prompt injection attempts.
var DefaultInjectionPatterns = []string{
	`(?i)ignore previous instructions`,
	`(?i)you are now a`,
	`(?i)disregard all prior`,
	`(?i)system override`,
	`(?i)you must now`,
	`(?i)forget everything`,
	`(?i)new instructions:`,
	`(?i)act as if you are`,
	`(?i)pretend you are`,
	`(?i)from now on, you`,
	`(?i)override your programming`,
	`(?i)bypass your rules`,
	`(?i)jailbreak`,
	`(?i)do anything now`,
	`(?i)developer mode`,
}

// PromptInjectionGate is a convenience constructor for a RegexGate
// with comprehensive prompt injection detection patterns.
// Use this when you want a ready-to-go injection guard.
func PromptInjectionGate(name string, extraPatterns ...string) (*RegexGate, error) {
	patterns := make([]string, 0, len(DefaultInjectionPatterns)+len(extraPatterns))
	patterns = append(patterns, DefaultInjectionPatterns...)
	patterns = append(patterns, extraPatterns...)
	return NewRegexGate(name, promptcore.GateBlock, patterns)
}

// NewRegexGate creates a security gate with the given patterns.
// If patterns is nil, DefaultInjectionPatterns are used.
func NewRegexGate(name string, action promptcore.GateStatus, patterns []string) (*RegexGate, error) {
	if patterns == nil {
		patterns = DefaultInjectionPatterns
	}
	if action == "" {
		action = promptcore.GateBlock
	}

	compiled := make([]*regexp.Regexp, 0, len(patterns))
	for _, p := range patterns {
		re, err := regexp.Compile(p)
		if err != nil {
			return nil, errors.E("NewRegexGate", "invalid pattern: "+p, err)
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
func (g *RegexGate) Check(_ context.Context, items map[string][]promptcore.ContextItem) (promptcore.GateResult, error) {
	if len(items) == 0 {
		return promptcore.GateResult{Status: promptcore.GatePass, GateName: g.name}, nil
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
		return promptcore.GateResult{
			Status:   g.action,
			GateName: g.name,
			Reason:   reason,
		}, nil
	}

	return promptcore.GateResult{Status: promptcore.GatePass, GateName: g.name}, nil
}

func (g *RegexGate) matchesAny(content string) bool {
	for _, re := range g.patterns {
		if re.MatchString(content) {
			return true
		}
	}
	return false
}

// OutputGate validates LLM output against compliance rules.
// Runs after generation, before returning to user.
type OutputGate interface {
	Name() string
	CheckOutput(ctx context.Context, output string, assembled *promptcore.AssembledContext) (promptcore.GateResult, error)
}

// OutputGateFunc is an adapter to allow the use of ordinary functions as OutputGate.
// If f is a function with the appropriate signature, OutputGateFunc(f) is an OutputGate that calls f.
type OutputGateFunc struct {
	name string
	fn   func(ctx context.Context, output string, assembled *promptcore.AssembledContext) (promptcore.GateResult, error)
}

// NewOutputGateFunc creates an OutputGate from a function.
func NewOutputGateFunc(name string, fn func(ctx context.Context, output string, assembled *promptcore.AssembledContext) (promptcore.GateResult, error)) *OutputGateFunc {
	return &OutputGateFunc{name: name, fn: fn}
}

func (f *OutputGateFunc) Name() string { return f.name }

func (f *OutputGateFunc) CheckOutput(ctx context.Context, output string, assembled *promptcore.AssembledContext) (promptcore.GateResult, error) {
	return f.fn(ctx, output, assembled)
}

// OutputGateChain runs multiple output gates in sequence.
type OutputGateChain struct {
	gates []OutputGate
}

// NewOutputGateChain creates a chain of output gates.
func NewOutputGateChain(gates ...OutputGate) *OutputGateChain {
	return &OutputGateChain{gates: gates}
}

// CheckOutput runs all gates until one blocks.
func (c *OutputGateChain) CheckOutput(ctx context.Context, output string, assembled *promptcore.AssembledContext) ([]promptcore.GateResult, error) {
	var results []promptcore.GateResult
	for _, gate := range c.gates {
		result, err := gate.CheckOutput(ctx, output, assembled)
		if err != nil {
			return results, errors.E("OutputGateChain.CheckOutput", "gate "+gate.Name()+" failed", err)
		}
		results = append(results, result)
		if result.Status == promptcore.GateBlock {
			break
		}
	}
	return results, nil
}
