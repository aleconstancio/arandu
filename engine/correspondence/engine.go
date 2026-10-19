/*
 * Copyright (c) 2026 Arandu Engine
 * Licensed under the MIT License. See LICENSE in the project root for license information.
 */
package correspondence

import (
	"fmt"
	"sort"
	"strings"
)

// Engine finds cross-domain structural correspondences.
type Engine struct {
	graph *Graph
	jev   JEVClassifier
}

// Option configures an Engine.
type Option func(*Engine)

// WithJEVClassifier sets a custom JEV classifier model for the engine.
func WithJEVClassifier(classifier JEVClassifier) Option {
	return func(e *Engine) {
		e.jev = classifier
	}
}

// NewEngine creates a new correspondence engine.
func NewEngine(graph *Graph, opts ...Option) *Engine {
	e := &Engine{
		graph: graph,
		jev:   NewJEVClient(),
	}
	for _, opt := range opts {
		opt(e)
	}
	return e
}

// FindCorrespondences finds structural matches for a node.
// Returns top-k correspondences sorted by structural similarity.
func (e *Engine) FindCorrespondences(node Node, topK int) []Correspondence {
	var results []Correspondence

	for _, candidate := range e.graph.Nodes {
		if candidate.ID == node.ID {
			continue
		}
		if candidate.Domain == node.Domain {
			continue
		}

		resp, err := e.jev.Classify(JEVRequest{
			SourceNode: node,
			TargetNode: candidate,
		})
		if err != nil {
			continue
		}

		results = append(results, Correspondence{
			SourceID:             node.ID,
			TargetID:             candidate.ID,
			StructuralSimilarity: resp.StructuralSimilarity,
			Domain:               candidate.Domain,
			Scale:                candidate.Scale,
			RelationshipType:     resp.RelationshipType,
			Confidence:           resp.Confidence,
			Explanation:          explainPair(&node, &candidate),
		})
	}

	sort.Slice(results, func(i, j int) bool {
		return results[i].StructuralSimilarity > results[j].StructuralSimilarity
	})

	if topK > 0 && len(results) > topK {
		results = results[:topK]
	}

	return results
}

// AddNode adds a node to the graph.
func (e *Engine) AddNode(node Node) {
	e.graph.Nodes = append(e.graph.Nodes, node)
}

// UpdateGraph rebuilds the correspondence graph for all nodes.
func (e *Engine) UpdateGraph() {
	e.graph.Correspondences = make(map[string][]Correspondence)

	for _, node := range e.graph.Nodes {
		corrs := e.FindCorrespondences(node, 0)
		if len(corrs) > 0 {
			e.graph.Correspondences[node.ID] = corrs
		}
	}

	e.graph.LastUpdated = timeNow()
}

// explainPair templates a deterministic explanation from the two nodes' structure.
// The decision model classifies; it never writes prose — the framework explains.
// Output is stable for identical inputs (sorted keys), so it is testable and
// auditable, unlike a generated rationale.
func explainPair(source, target *Node) string {
	shared := sharedStructuralKeys(source, target)
	if len(shared) == 0 {
		return fmt.Sprintf("cross-domain analogy: %s (%q) ↔ %s (%q)",
			source.Domain, source.Content, target.Domain, target.Content)
	}
	return fmt.Sprintf("shared structure [%s]: %q (%s) ↔ %q (%s)",
		strings.Join(shared, ", "), source.Content, source.Domain, target.Content, target.Domain)
}

// sharedStructuralKeys returns the sorted keys present in both nodes' Structure maps.
func sharedStructuralKeys(source, target *Node) []string {
	seen := make(map[string]bool)
	for k := range source.Structure {
		if _, ok := target.Structure[k]; ok {
			seen[k] = true
		}
	}
	keys := make([]string, 0, len(seen))
	for k := range seen {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}
