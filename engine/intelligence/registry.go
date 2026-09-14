/*
 * Copyright (c) 2026 Arandu Engine
 * Licensed under the MIT License. See LICENSE in the project root for license information.
 */
package intelligence

import "strings"

// DetailedClassification is an alias for Classification, returned by the Classifier interface.
type DetailedClassification = Classification

// ToneTrigger associates a tone kind with trigger keywords.
type ToneTrigger struct {
	Kind     string
	Keywords []string
}

// Registry manages categories and keywords for classification.
// It allows consumers to register custom taxonomies and obtain a Classifier.
type Registry struct {
	categories   map[Category]weightedKeywords
	ordered      []Category
	scoring      ScoringStrategy
	toneTriggers []ToneTrigger
}

// NewRegistry creates an empty Registry with default scoring.
func NewRegistry() *Registry {
	return &Registry{
		categories: make(map[Category]weightedKeywords),
		ordered:    make([]Category, 0),
		scoring:    &DefaultScoring{},
	}
}

// RegisterCategory adds or updates a category with primary and secondary keywords.
// If primary is true, the category is added to the front of the ordered list;
// otherwise it is appended to the end.
func (r *Registry) RegisterCategory(cat Category, keywords []string, primary bool) {
	r.categories[cat] = weightedKeywords{
		Primary:   keywords,
		Secondary: nil,
	}

	found := false
	for _, c := range r.ordered {
		if c == cat {
			found = true
			break
		}
	}

	if !found {
		if primary {
			r.ordered = append([]Category{cat}, r.ordered...)
		} else {
			r.ordered = append(r.ordered, cat)
		}
	}
}

// RegisterCategoryWeighted adds or updates a category with separate primary and secondary keywords.
// If isPrimary is true, the category is added to the front of the ordered list.
func (r *Registry) RegisterCategoryWeighted(cat Category, primary, secondary []string, isPrimary bool) {
	r.categories[cat] = weightedKeywords{
		Primary:   primary,
		Secondary: secondary,
	}

	found := false
	for _, c := range r.ordered {
		if c == cat {
			found = true
			break
		}
	}

	if !found {
		if isPrimary {
			r.ordered = append([]Category{cat}, r.ordered...)
		} else {
			r.ordered = append(r.ordered, cat)
		}
	}
}

// RegisterToneTrigger adds tone analysis trigger keywords for a given kind.
func (r *Registry) RegisterToneTrigger(kind string, keywords []string) {
	r.toneTriggers = append(r.toneTriggers, ToneTrigger{
		Kind:     kind,
		Keywords: keywords,
	})
}

// SetScoringStrategy replaces the scoring strategy used by classifiers created from this registry.
func (r *Registry) SetScoringStrategy(strategy ScoringStrategy) {
	r.scoring = strategy
}

// Categories returns the ordered list of registered categories.
func (r *Registry) Categories() []Category {
	out := make([]Category, len(r.ordered))
	copy(out, r.ordered)
	return out
}

// Classifier returns a Classifier that uses this registry's categories and scoring strategy.
func (r *Registry) Classifier() Classifier {
	return &registryClassifier{registry: r}
}

// registryClassifier implements Classifier using a Registry.
type registryClassifier struct {
	registry *Registry
}

// Classify returns the primary category for the given content.
func (rc *registryClassifier) Classify(content string) Classification {
	return rc.ClassifyDetailed(content)
}

// ClassifyDetailed scores content against all registered categories and returns
// the best match along with supplementary categories and tone analysis.
func (rc *registryClassifier) ClassifyDetailed(content string) DetailedClassification {
	c := strings.ToLower(content)

	if isDiscordEmoji(c) {
		return emojiClassification()
	}

	scores := make(map[Category]int)
	for cat, kwds := range rc.registry.categories {
		score := rc.registry.scoring.Score(cat, content, kwds)
		scores[cat] = int(score)
	}

	for cat, score := range scores {
		if score < 5 {
			delete(scores, cat)
		}
	}

	bestCat, maxScore := rc.resolvePrimaryCategory(scores)
	return finalizeClassification(bestCat, maxScore, c, content, scores)
}

// Categories returns the ordered list of categories from the registry.
func (rc *registryClassifier) Categories() []Category {
	return rc.registry.Categories()
}

func (rc *registryClassifier) resolvePrimaryCategory(scores map[Category]int) (Category, int) {
	bestCat := Unknown
	maxScore := 0

	for _, category := range rc.registry.ordered {
		score := scores[category]
		if score > maxScore {
			maxScore = score
			bestCat = category
			continue
		}
		if score == maxScore && score > 0 && isHigherPriorityCategory(category, bestCat) {
			bestCat = category
		}
	}

	return bestCat, maxScore
}

// ensure registryClassifier implements Classifier
var _ Classifier = (*registryClassifier)(nil)
