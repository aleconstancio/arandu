// Package cli provides shared types and helpers for the pack CLI commands.
//
// Used by both "talos pack" (cobra subcommands) and the standalone "talos-pack" binary.
package cli

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"sort"
	"strings"

	"github.com/aleconstancio/talos/behavior/persona"
	"github.com/aleconstancio/talos/engine/core/prompt"
	"github.com/aleconstancio/talos/extensions/packs"
	evalpkg "github.com/aleconstancio/talos/extensions/packs/eval"
)

// Dump types used by the JSON summary output.

type personaDump struct {
	ID          string   `json:"id"`
	Name        string   `json:"name"`
	DisplayName string   `json:"display_name"`
	Overlays    []string `json:"overlays"`
}

type blueprintDump struct {
	Name         string   `json:"name"`
	RendererName string   `json:"renderer"`
	Layers       []string `json:"layers"`
}

type evalDump struct {
	Name     string `json:"name"`
	Fixtures int    `json:"fixtures"`
}

type promptDump struct {
	Name string `json:"name"`
	Size int    `json:"size"`
}

// RunValidate loads a pack from dir and prints a validation summary.
func RunValidate(ctx context.Context, dir string) error {
	p, err := pack.LoadFromDir(ctx, dir)
	if err != nil {
		return err
	}
	fmt.Printf("✓ %s@%s (%s)\n", p.Manifest.ID, p.Manifest.Version, p.Manifest.Domain)
	fmt.Printf("  personas:   %d\n", len(p.Personas))
	fmt.Printf("  tools:      %d\n", len(p.Tools))
	fmt.Printf("  blueprints: %d\n", len(p.Blueprints))
	fmt.Printf("  prompts:    %d\n", len(p.Prompts))
	fmt.Printf("  evals:      %d (%d fixtures)\n", len(p.Evals), TotalFixtures(p.Evals))
	return nil
}

// RunDump loads a pack from dir and prints a structured JSON summary.
func RunDump(ctx context.Context, dir string) error {
	p, err := pack.LoadFromDir(ctx, dir)
	if err != nil {
		return err
	}
	out := struct {
		Manifest   pack.Manifest   `json:"manifest"`
		Personas   []personaDump   `json:"personas"`
		Tools      []pack.Tool     `json:"tools"`
		Blueprints []blueprintDump `json:"blueprints"`
		Evals      []evalDump      `json:"evals"`
		Prompts    []promptDump    `json:"prompts"`
	}{
		Manifest: p.Manifest,
	}
	for _, ps := range p.Personas {
		out.Personas = append(out.Personas, personaDump{
			ID:          ps.CoreIdentityProfile.ID,
			Name:        ps.CoreIdentityProfile.Name,
			DisplayName: ps.CoreIdentityProfile.DisplayName,
			Overlays:    OverlayNames(ps.Overlays),
		})
	}
	for _, t := range p.Tools {
		out.Tools = append(out.Tools, t)
	}
	for _, bp := range p.Blueprints {
		out.Blueprints = append(out.Blueprints, blueprintDump{
			Name:         bp.Name,
			RendererName: bp.RendererName,
			Layers:       LayerNames(bp.Layers),
		})
	}
	for _, e := range p.Evals {
		out.Evals = append(out.Evals, evalDump{
			Name:     e.Name,
			Fixtures: len(e.Fixtures),
		})
	}
	for _, pr := range p.Prompts {
		out.Prompts = append(out.Prompts, promptDump{
			Name: pr.Name,
			Size: len(pr.Content),
		})
	}
	sort.Slice(out.Personas, func(i, j int) bool { return out.Personas[i].ID < out.Personas[j].ID })
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	return enc.Encode(out)
}

// RunEval loads a pack from dir, runs all eval fixtures, and prints results.
func RunEval(ctx context.Context, dir string) error {
	p, err := pack.LoadFromDir(ctx, dir)
	if err != nil {
		return err
	}
	report, err := evalpkg.RunAll(ctx, p)
	if err != nil {
		return err
	}
	for _, r := range report.Results {
		marker := "✓"
		if !r.Pass {
			marker = "✗"
		}
		fmt.Printf("%s %s[%d] %s\n", marker, r.EvalName, r.Index, r.Input)
		for _, f := range r.Failures {
			fmt.Printf("    %s\n", f)
		}
	}
	fmt.Printf("\n%s@%s: %d/%d passed (%d failed)\n",
		report.PackID, "v?", report.Passed, report.Total, report.Failed)
	if report.Failed > 0 {
		return fmt.Errorf("%d fixture(s) failed", report.Failed)
	}
	return nil
}

// RunSchema prints the pack.yaml JSON Schema.
func RunSchema() error {
	schema := `{
  "$schema": "https://json-schema.org/draft-07/schema#",
  "title": "Talos Domain Pack",
  "type": "object",
  "required": ["id", "version", "domain", "maintainer"],
  "properties": {
    "id":          { "type": "string", "description": "Unique pack id, e.g. discord-cognitive" },
    "version":     { "type": "string", "pattern": "^[0-9]+\\.[0-9]+\\.[0-9]+$" },
    "domain":      { "type": "string", "description": "Vertical: discord, legal, support, marketing, sales" },
    "description": { "type": "string" },
    "maintainer":  { "type": "string" },
    "personas":    { "type": "array", "items": { "type": "object", "required": ["file"], "properties": { "file": {"type":"string"}, "default": {"type":"boolean"} } } },
    "tools":       { "type": "array", "items": { "type": "object", "required": ["file"], "properties": { "file": {"type":"string"} } } },
    "blueprints":  { "type": "array", "items": { "type": "object", "required": ["file"], "properties": { "file": {"type":"string"}, "default": {"type":"boolean"} } } },
    "prompts":     { "type": "array", "items": { "type": "object", "required": ["file"], "properties": { "file": {"type":"string"} } } },
    "evals":       { "type": "array", "items": { "type": "object", "required": ["file"], "properties": { "file": {"type":"string"} } } }
  }
}`
	fmt.Println(strings.TrimSpace(schema))
	return nil
}

// requireDir returns the first element of args, or an error if args is empty.
func requireDir(args []string) (string, error) {
	if len(args) < 1 {
		return "", fmt.Errorf("missing pack directory argument")
	}
	return args[0], nil
}

// OverlayNames extracts overlay IDs from a slice of PersonaOverlay.
func OverlayNames(os []persona.PersonaOverlay) []string {
	out := make([]string, 0, len(os))
	for _, o := range os {
		out = append(out, o.ID)
	}
	return out
}

// LayerNames extracts layer names from a slice of prompt.Layer.
func LayerNames(ls []prompt.Layer) []string {
	out := make([]string, 0, len(ls))
	for _, l := range ls {
		out = append(out, l.Name)
	}
	return out
}

// TotalFixtures sums the number of fixtures across all evals.
func TotalFixtures(es []pack.Eval) int {
	n := 0
	for _, e := range es {
		n += len(e.Fixtures)
	}
	return n
}
