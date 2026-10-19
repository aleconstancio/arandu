/*
 * Copyright (c) 2026 Arandu Engine
 * Licensed under the MIT License. See LICENSE in the project root for license information.
 */

package correspondence_test

import (
	"strings"
	"testing"

	"github.com/urupedev/arandu/v2/engine/correspondence"
)

// Explanations are templated in Go from node structure — deterministic and
// containing the shared keys — never produced by the decision model.
func TestEngine_ExplanationTemplatedDeterministically(t *testing.T) {
	engine := correspondence.NewEngine(&correspondence.Graph{})

	bio := correspondence.Node{
		ID:      "node-bio-1",
		Domain:  correspondence.DomainBiology,
		Content: "Mycelial Network",
		Structure: map[string]any{
			"decentralized": true,
			"resilient":     true,
		},
	}
	tech := correspondence.Node{
		ID:      "node-tech-1",
		Domain:  correspondence.DomainTechnology,
		Content: "Peer-to-Peer Network",
		Structure: map[string]any{
			"decentralized": true,
			"resilient":     true,
		},
	}
	engine.AddNode(bio)
	engine.AddNode(tech)

	corrs := engine.FindCorrespondences(bio, 10)
	if len(corrs) != 1 {
		t.Fatalf("expected 1 correspondence, got %d", len(corrs))
	}

	expl := corrs[0].Explanation
	if expl == "" {
		t.Fatal("explanation must not be empty")
	}
	if strings.Contains(expl, "Mock") {
		t.Errorf("explanation must not carry mock prose: %q", expl)
	}
	for _, want := range []string{"decentralized", "resilient", "Mycelial Network", "Peer-to-Peer Network"} {
		if !strings.Contains(expl, want) {
			t.Errorf("explanation %q missing %q", expl, want)
		}
	}

	// Determinism: identical inputs produce identical output.
	again := engine.FindCorrespondences(bio, 10)
	if again[0].Explanation != expl {
		t.Errorf("explanation not deterministic:\n1: %q\n2: %q", expl, again[0].Explanation)
	}
}

// Nodes without shared structure still receive a usable, honest explanation.
func TestEngine_ExplanationWithoutSharedStructure(t *testing.T) {
	engine := correspondence.NewEngine(&correspondence.Graph{})

	a := correspondence.Node{ID: "a", Domain: correspondence.DomainBiology, Content: "Cell Division"}
	b := correspondence.Node{ID: "b", Domain: correspondence.DomainPolitics, Content: "Class Consciousness"}
	engine.AddNode(a)
	engine.AddNode(b)

	corrs := engine.FindCorrespondences(a, 10)
	if len(corrs) != 1 {
		t.Fatalf("expected 1 correspondence, got %d", len(corrs))
	}
	if !strings.Contains(corrs[0].Explanation, "cross-domain analogy") {
		t.Errorf("explanation = %q; want cross-domain fallback", corrs[0].Explanation)
	}
}
