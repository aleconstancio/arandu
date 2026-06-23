package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"sort"
	"strings"

	maat "github.com/aleconstancio/talos/engine/core/context"
	evalpkg "github.com/aleconstancio/talos/extensions/packs/eval"
	"github.com/aleconstancio/talos/extensions/packs"
	minotaur "github.com/aleconstancio/talos/behavior/persona"
)

func runValidate(dir string) error {
	p, err := pack.LoadFromDir(context.Background(), dir)
	if err != nil {
		return err
	}
	fmt.Printf("✓ %s@%s (%s)\n", p.Manifest.ID, p.Manifest.Version, p.Manifest.Domain)
	fmt.Printf("  personas:   %d\n", len(p.Personas))
	fmt.Printf("  tools:      %d\n", len(p.Tools))
	fmt.Printf("  blueprints: %d\n", len(p.Blueprints))
	fmt.Printf("  prompts:    %d\n", len(p.Prompts))
	fmt.Printf("  evals:      %d (%d fixtures)\n", len(p.Evals), totalFixtures(p.Evals))
	return nil
}

func runDump(dir string) error {
	p, err := pack.LoadFromDir(context.Background(), dir)
	if err != nil {
		return err
	}
	out := struct {
		Manifest   pack.Manifest  `json:"manifest"`
		Personas   []personaDump  `json:"personas"`
		Tools      []pack.Tool    `json:"tools"`
		Blueprints []bpDump       `json:"blueprints"`
		Evals      []evalDump     `json:"evals"`
		Prompts    []promptDump   `json:"prompts"`
	}{
		Manifest: p.Manifest,
	}
	for _, ps := range p.Personas {
		out.Personas = append(out.Personas, personaDump{
			ID:          ps.CoreIdentityProfile.ID,
			Name:        ps.CoreIdentityProfile.Name,
			DisplayName: ps.CoreIdentityProfile.DisplayName,
			Overlays:    overlayNames(ps.Overlays),
		})
	}
	for _, t := range p.Tools {
		out.Tools = append(out.Tools, t)
	}
	for _, bp := range p.Blueprints {
		out.Blueprints = append(out.Blueprints, bpDump{
			Name:         bp.Name,
			RendererName: bp.RendererName,
			Layers:       layerNames(bp.Layers),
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

func runEval(dir string) error {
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

func runSchema() error {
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

type personaDump struct {
	ID          string   `json:"id"`
	Name        string   `json:"name"`
	DisplayName string   `json:"display_name"`
	Overlays    []string `json:"overlays"`
}

type bpDump struct {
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

func overlayNames(os []minotaur.PersonaOverlay) []string {
	out := make([]string, 0, len(os))
	for _, o := range os {
		out = append(out, o.ID)
	}
	return out
}

func layerNames(ls []maat.Layer) []string {
	out := make([]string, 0, len(ls))
	for _, l := range ls {
		out = append(out, l.Name)
	}
	return out
}

func totalFixtures(es []pack.Eval) int {
	n := 0
	for _, e := range es {
		n += len(e.Fixtures)
	}
	return n
}
