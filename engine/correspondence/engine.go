/*
 * Copyright (c) 2026 Arandu Engine
 * Licensed under the MIT License. See LICENSE in the project root for license information.
 */
package correspondence

import "sort"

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
			Explanation:          resp.Explanation,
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
