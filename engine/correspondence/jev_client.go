/*
 * Copyright (c) 2026 Arandu Engine
 * Licensed under the MIT License. See LICENSE in the project root for license information.
 */
package correspondence

import "time"

// timeNow is a testable alias for time.Now.
var timeNow = func() time.Time { return time.Now() }

// JEVClassifier defines the interface for cross-domain structural classification models.
type JEVClassifier interface {
	Classify(req JEVRequest) (JEVResponse, error)
}

// JEVClient interfaces with TypeSafe AI's JEV model (mock implementation for v1).
type JEVClient struct{}

// NewJEVClient creates a new JEV client.
func NewJEVClient() *JEVClient {
	return &JEVClient{}
}

// JEVRequest is the input to JEV.
type JEVRequest struct {
	SourceNode Node `json:"source_node"`
	TargetNode Node `json:"target_node"`
}

// JEVResponse is the output from JEV.
// Deliberately carries no explanation field: Jev is a decision-only model and
// cannot write prose (docs.typesafe.ai — "Jev doesn't return text, reasoning, or
// explanations"). Explanations are templated deterministically in Go by the engine.
type JEVResponse struct {
	StructuralSimilarity float64          `json:"structural_similarity"`
	RelationshipType     RelationshipType `json:"relationship_type"`
	Confidence           float64          `json:"confidence"`
}

// Classify decides if two nodes correspond.
// Returns mock results for v1 — replace with actual JEV API call.
func (c *JEVClient) Classify(req JEVRequest) (JEVResponse, error) {
	return JEVResponse{
		StructuralSimilarity: 0.5,
		RelationshipType:     RelationshipAnalogy,
		Confidence:           0.5,
	}, nil
}
