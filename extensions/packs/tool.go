package pack

import (
	"fmt"
	"os"

	"github.com/aleconstancio/talos/engine/providers/llmiface"
	"gopkg.in/yaml.v3"
)

func loadTool(path string) (Tool, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return Tool{}, fmt.Errorf("read: %w", err)
	}
	var t Tool
	if err := yaml.Unmarshal(data, &t); err != nil {
		return Tool{}, fmt.Errorf("parse: %w", err)
	}
	if t.Name == "" {
		return Tool{}, fmt.Errorf("tool name is required")
	}
	if t.Type == "" {
		return Tool{}, fmt.Errorf("tool %q: type is required (built-in or mcp)", t.Name)
	}
	switch t.Type {
	case "built-in", "builtin":
		if t.BuiltIn == nil || t.BuiltIn.Handler == "" {
			return Tool{}, fmt.Errorf("tool %q: built-in tools require builtin.handler", t.Name)
		}
	case "mcp":
		if t.MCP == nil || t.MCP.Server == "" {
			return Tool{}, fmt.Errorf("tool %q: mcp tools require mcp.server", t.Name)
		}
	default:
		return Tool{}, fmt.Errorf("tool %q: unknown type %q (expected built-in or mcp)", t.Name, t.Type)
	}
	return t, nil
}

// ToolToDefinition converts a pack Tool into an llmiface.ToolDefinition.
// This is used to present pack-declared tools to the LLM without requiring
// a database or registry.
func ToolToDefinition(t Tool) llmiface.ToolDefinition {
	params := t.Params
	if params == nil {
		params = map[string]any{
			"type":       "object",
			"properties": map[string]any{},
		}
	}
	return llmiface.ToolDefinition{
		Type: "function",
		Function: llmiface.Function{
			Name:        t.Name,
			Description: t.Description,
			Parameters:  params,
		},
	}
}

// ToolDefinitions converts all tools in a pack to llmiface.ToolDefinitions.
func ToolDefinitions(p *Pack) []llmiface.ToolDefinition {
	defs := make([]llmiface.ToolDefinition, 0, len(p.Tools))
	for _, t := range p.Tools {
		defs = append(defs, ToolToDefinition(t))
	}
	return defs
}
