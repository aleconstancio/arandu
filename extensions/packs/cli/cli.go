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

	"github.com/aleconstancio/talos/behavior/minotaur"
	"github.com/aleconstancio/talos/engine/core/maat"
	"github.com/aleconstancio/talos/extensions/packs"
	evalpkg "github.com/aleconstancio/talos/extensions/packs/eval"
)

// Dump types used by the JSON summary output.

type PersonaDump struct {
	ID          string   `json:"id"`
	Name        string   `json:"name"`
	DisplayName string   `json:"display_name"`
	Overlays    []string `json:"overlays"`
}

type BlueprintDump struct {
	Name         string   `json:"name"`
	RendererName string   `json:"renderer"`
	Layers       []string `json:"layers"`
}

type EvalDump struct {
	Name     string `json:"name"`
	Fixtures int    `json:"fixtures"`
}

type PromptDump struct {
	Name string `json:"name"`
	Size int    `json:"size"`
}

// RunValidate loads a pack from dir and prints a validation summary.
func RunValidate(dir string) error {
	p, err := pack.LoadFromDir(context.Background(), dir)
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
func RunDump(dir string) error {
	p, err := pack.LoadFromDir(context.Background(), dir)
	if err != nil {
		return err
	}
	out := struct {
		Manifest   pack.Manifest   `json:"manifest"`
		Personas   []PersonaDump   `json:"personas"`
		Tools      []pack.Tool     `json:"tools"`
		Blueprints []BlueprintDump `json:"blueprints"`
		Evals      []EvalDump      `json:"evals"`
		Prompts    []PromptDump    `json:"prompts"`
	}{
		Manifest: p.Manifest,
	}
	for _, ps := range p.Personas {
		out.Personas = append(out.Personas, PersonaDump{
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
		out.Blueprints = append(out.Blueprints, BlueprintDump{
			Name:         bp.Name,
			RendererName: bp.RendererName,
			Layers:       LayerNames(bp.Layers),
		})
	}
	for _, e := range p.Evals {
		out.Evals = append(out.Evals, EvalDump{
			Name:     e.Name,
			Fixtures: len(e.Fixtures),
		})
	}
	for _, pr := range p.Prompts {
		out.Prompts = append(out.Prompts, PromptDump{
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
func RunEval(dir string) error {
	p, err := pack.LoadFromDir(context.Background(), dir)
	if err != nil {
		return err
	}
	report, err := evalpkg.RunAll(context.Background(), p)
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

// RequireDir returns the first element of args, or an error if args is empty.
func RequireDir(args []string) (string, error) {
	if len(args) < 1 {
		return "", fmt.Errorf("missing pack directory argument")
	}
	return args[0], nil
}

// OverlayNames extracts overlay IDs from a slice of PersonaOverlay.
func OverlayNames(os []minotaur.PersonaOverlay) []string {
	out := make([]string, 0, len(os))
	for _, o := range os {
		out = append(out, o.ID)
	}
	return out
}

// LayerNames extracts layer names from a slice of maat.Layer.
func LayerNames(ls []maat.Layer) []string {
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
