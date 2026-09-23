/*
 * Copyright (c) 2026 Arandu Engine
 * Licensed under the MIT License. See LICENSE in the project root for license information.
 */
package correspondence

import "time"

// Domain represents a knowledge domain.
type Domain string

const (
	DomainBiology    Domain = "biology"
	DomainPsychology Domain = "psychology"
	DomainTechnology Domain = "technology"
	DomainPolitics   Domain = "politics"
	DomainEsoteric   Domain = "esotericism"
)

// Scale represents the level of analysis.
type Scale string

const (
	ScaleIndividual Scale = "individual"
	ScaleCollective Scale = "collective"
	ScaleSystemic   Scale = "systemic"
)

// RelationshipType describes how two nodes correspond.
type RelationshipType string

const (
	RelationshipAnalogy    RelationshipType = "analogy"
	RelationshipIsomorphism RelationshipType = "isomorphism"
	RelationshipMetaphor   RelationshipType = "metaphor"
	RelationshipHomology   RelationshipType = "homology"
)

// Node represents a concept in the knowledge graph.
type Node struct {
	ID        string            `json:"id"`
	Domain    Domain            `json:"domain"`
	Scale     Scale             `json:"scale"`
	Content   string            `json:"content"`
	Structure map[string]any    `json:"structure"`
	Metadata  map[string]string `json:"metadata"`
}

// Correspondence represents a cross-domain connection.
type Correspondence struct {
	SourceID             string           `json:"source_id"`
	TargetID             string           `json:"target_id"`
	StructuralSimilarity float64          `json:"structural_similarity"`
	Domain               Domain           `json:"domain"`
	Scale                Scale            `json:"scale"`
	RelationshipType     RelationshipType `json:"relationship_type"`
	Confidence           float64          `json:"confidence"`
	Explanation          string           `json:"explanation"`
}

// Graph is the knowledge graph with correspondences.
type Graph struct {
	Nodes          []Node                    `json:"nodes"`
	Correspondences map[string][]Correspondence `json:"correspondences"`
	LastUpdated    time.Time                 `json:"last_updated"`
}
