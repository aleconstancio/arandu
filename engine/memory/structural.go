/*
 * Copyright (c) 2026 Arandu Engine
 * Licensed under the MIT License. See LICENSE in the project root for license information.
 */
package memory

import (
	"sort"
	"strings"

	"github.com/urupedev/arandu/v2/domain"
	"github.com/urupedev/arandu/v2/engine/correspondence"
)

// SearchQuery represents a memory search request with optional structural retrieval.
type SearchQuery struct {
	Text         string              `json:"text"`
	Domain       *correspondence.Domain `json:"domain,omitempty"`
	Scale        *correspondence.Scale  `json:"scale,omitempty"`
	MaxResults   int                 `json:"max_results"`
	MinScore     float64             `json:"min_score"`
	UseStructural bool              `json:"use_structural"`
}

// SearchResult represents a single search result with scoring metadata.
type SearchResult struct {
	Memory domain.MemoryUnit `json:"memory"`
	Score  float64           `json:"score"`
	Type   string            `json:"type"`
	Reason string            `json:"reason"`
}

// StructuralRetriever combines semantic and structural search across memory domains.
type StructuralRetriever struct {
	memories        []domain.MemoryUnit
	correspondences map[string][]correspondence.Correspondence
	domainMap       map[string]correspondence.Domain
	scaleMap        map[string]correspondence.Scale
}

// NewStructuralRetriever creates a new structural retriever.
func NewStructuralRetriever() *StructuralRetriever {
	return &StructuralRetriever{
		memories:        make([]domain.MemoryUnit, 0),
		correspondences: make(map[string][]correspondence.Correspondence),
		domainMap:       make(map[string]correspondence.Domain),
		scaleMap:        make(map[string]correspondence.Scale),
	}
}

// Index adds a memory to the retriever with optional domain/scale annotations.
func (sr *StructuralRetriever) Index(mem domain.MemoryUnit, dom correspondence.Domain, scale correspondence.Scale) {
	sr.memories = append(sr.memories, mem)
	sr.domainMap[mem.ID] = dom
	sr.scaleMap[mem.ID] = scale
}

// AddCorrespondence adds a cross-domain connection to the retriever.
func (sr *StructuralRetriever) AddCorrespondence(c correspondence.Correspondence) {
	sr.correspondences[c.SourceID] = append(sr.correspondences[c.SourceID], c)
	sr.correspondences[c.TargetID] = append(sr.correspondences[c.TargetID], c)
}

// Search finds memories matching the query using semantic, structural, and correspondence search.
func (sr *StructuralRetriever) Search(query SearchQuery) []SearchResult {
	results := make([]SearchResult, 0)

	// Phase 1: Semantic search (keyword matching).
	for _, mem := range sr.memories {
		score := sr.semanticScore(query.Text, mem)
		if score >= query.MinScore {
			results = append(results, SearchResult{
				Memory: mem,
				Score:  score,
				Type:   "semantic",
				Reason: "Content matches query",
			})
		}
	}

	// Phase 2: Structural search (cross-domain pattern matching).
	if query.UseStructural {
		results = append(results, sr.structuralSearch(query)...)
	}

	// Phase 3: Correspondence search (indirect cross-domain connections).
	if query.UseStructural {
		results = append(results, sr.correspondenceSearch(query)...)
	}

	results = sr.deduplicate(results)
	results = sr.rank(results, query.MaxResults)
	return results
}

// semanticScore computes keyword-based similarity between query and memory.
func (sr *StructuralRetriever) semanticScore(query string, mem domain.MemoryUnit) float64 {
	queryWords := splitWords(query)
	memWords := splitWords(mem.Content)
	topicWords := splitWords(mem.MainTopic)

	overlap := 0
	for _, qw := range queryWords {
		lower := strings.ToLower(qw)
		for _, mw := range memWords {
			if strings.ToLower(mw) == lower {
				overlap++
				break
			}
		}
		if overlap > 0 {
			continue
		}
		for _, tw := range topicWords {
			if strings.ToLower(tw) == lower {
				overlap++
				break
			}
		}
	}

	if len(queryWords) == 0 {
		return 0
	}
	return float64(overlap) / float64(len(queryWords))
}

// structuralSearch finds memories with similar structure in different domains.
func (sr *StructuralRetriever) structuralSearch(query SearchQuery) []SearchResult {
	results := make([]SearchResult, 0)
	queryDomain := classifyDomain(query.Text)
	queryScale := classifyScale(query.Text)

	for _, mem := range sr.memories {
		memDomain := sr.domainMap[mem.ID]
		memScale := sr.scaleMap[mem.ID]

		if memDomain == queryDomain && memScale == queryScale {
			continue
		}

		score := sr.structuralSimilarity(queryDomain, queryScale, memDomain, memScale)
		if score >= query.MinScore {
			results = append(results, SearchResult{
				Memory: mem,
				Score:  score * 0.8,
				Type:   "structural",
				Reason: "Similar structure in different domain",
			})
		}
	}

	return results
}

// correspondenceSearch finds memories via cross-domain connections.
func (sr *StructuralRetriever) correspondenceSearch(query SearchQuery) []SearchResult {
	results := make([]SearchResult, 0)

	for memID, corrs := range sr.correspondences {
		for _, c := range corrs {
			if c.Confidence < 0.7 {
				continue
			}

			otherID := c.SourceID
			if otherID == memID {
				otherID = c.TargetID
			}

			for _, other := range sr.memories {
				if other.ID != otherID {
					continue
				}

				score := sr.semanticScore(query.Text, other) * c.Confidence
				if score >= query.MinScore {
					results = append(results, SearchResult{
						Memory: other,
						Score:  score * 0.6,
						Type:   "correspondence",
						Reason: "Connected via cross-domain correspondence",
					})
				}
			}
		}
	}

	return results
}

// structuralSimilarity computes structural similarity between two domain/scale pairs.
func (sr *StructuralRetriever) structuralSimilarity(
	qDom correspondence.Domain, qScl correspondence.Scale,
	mDom correspondence.Domain, mScl correspondence.Scale,
) float64 {
	score := 0.0
	if mDom != qDom {
		score += 0.5
	}
	if mScl != qScl {
		score += 0.3
	}
	return score
}

// deduplicate removes duplicate results by memory ID.
func (sr *StructuralRetriever) deduplicate(results []SearchResult) []SearchResult {
	seen := make(map[string]bool)
	unique := make([]SearchResult, 0, len(results))

	for _, r := range results {
		if !seen[r.Memory.ID] {
			seen[r.Memory.ID] = true
			unique = append(unique, r)
		}
	}

	return unique
}

// rank sorts by score descending and returns top-k results.
func (sr *StructuralRetriever) rank(results []SearchResult, k int) []SearchResult {
	sort.Slice(results, func(i, j int) bool {
		return results[i].Score > results[j].Score
	})

	if k > 0 && k < len(results) {
		return results[:k]
	}
	return results
}

// classifyDomain infers a domain from text content using keyword heuristics.
func classifyDomain(text string) correspondence.Domain {
	lower := strings.ToLower(text)

	if containsAny(lower, "code", "debug", "algorithm", "software", "programming") {
		return correspondence.DomainTechnology
	}
	if containsAny(lower, "emotion", "feel", "psychology", "anxiety", "therapy") {
		return correspondence.DomainPsychology
	}
	if containsAny(lower, "politic", "class", "social", "power", "inequality") {
		return correspondence.DomainPolitics
	}
	if containsAny(lower, "ritual", "magic", "meditation", "spiritual", "consciousness") {
		return correspondence.DomainEsoteric
	}
	return correspondence.DomainBiology
}

// classifyScale infers a scale from text content using keyword heuristics.
func classifyScale(text string) correspondence.Scale {
	lower := strings.ToLower(text)

	if containsAny(lower, "individual", "personal", "self", "my", "i ") {
		return correspondence.ScaleIndividual
	}
	if containsAny(lower, "community", "group", "collective", "we", "us") {
		return correspondence.ScaleCollective
	}
	return correspondence.ScaleSystemic
}

// containsAny checks if s contains any of the given substrings.
func containsAny(s string, substrs ...string) bool {
	for _, sub := range substrs {
		if strings.Contains(s, sub) {
			return true
		}
	}
	return false
}

// splitWords splits text into words by whitespace.
func splitWords(text string) []string {
	return strings.Fields(text)
}
