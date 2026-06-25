/*
 * Copyright (c) 2026 Maze Project
 * Licensed under the MIT License. See LICENSE in the project root for license information.
 */
package intelligence

import (
	"sort"
	"strings"
)

type Classification struct {
	Primary    Category `json:"primary"`
	Categories []Category `json:"categories"`
	Scores     map[Category]int `json:"scores"`
	Tone       ToneProfile `json:"tone"`
}

// Classify performs keyword-based semantic analysis on message content, including fuzzy matching for typos.
func Classify(content string) Category {
	return ClassifyDetailed(content).Primary
}

// ClassifyDetailed returns the primary category plus supplementary labels and raw score data.
func ClassifyDetailed(content string) Classification {
	c := strings.ToLower(content)
	tokens := Tokenize(c)

	if isDiscordEmoji(c) {
		return emojiClassification()
	}

	scores := scoreAgainstPillars(c, tokens, pillars)
	return buildClassification(c, content, scores)
}

func isDiscordEmoji(c string) bool {
	return (strings.HasPrefix(c, "<:") || strings.HasPrefix(c, "<a:")) && strings.HasSuffix(c, ">") && !strings.Contains(c, " ")
}

func emojiClassification() Classification {
	return Classification{
		Primary:    InternetCulture,
		Categories: []Category{InternetCulture},
		Scores:     map[Category]int{InternetCulture: 1},
	}
}

func scoreAgainstPillars(c string, tokens []string, kwds map[Category]weightedKeywords) map[Category]int {
	scores := make(map[Category]int)
	for cat, kwds := range kwds {
		for _, kw := range kwds.Primary {
			if strings.Contains(c, kw) {
				scores[cat] += 5
				continue
			}
			if len(kw) >= 4 && !strings.Contains(kw, " ") {
				for _, token := range tokens {
					if FuzzyMatchToken(token, kw) {
						scores[cat] += 5
						break
					}
				}
			}
		}
		for _, kw := range kwds.Secondary {
			if strings.Contains(c, kw) {
				scores[cat] += 1
				continue
			}
			if len(kw) >= 4 && !strings.Contains(kw, " ") {
				for _, token := range tokens {
					if FuzzyMatchToken(token, kw) {
						scores[cat] += 1
						break
					}
				}
			}
		}
	}
	return scores
}

func buildClassification(c, raw string, scores map[Category]int) Classification {
	for cat, score := range scores {
		if score < 5 {
			delete(scores, cat)
		}
	}
	return finalizeClassification(Unknown, 0, c, raw, scores)
}

func finalizeClassification(bestCat Category, maxScore int, c, raw string, scores map[Category]int) Classification {
	if bestCat == "" {
		bestCat = Unknown
	}
	if maxScore == 0 {
		maxScore = scores[bestCat]
	}

	if scores[Theology] > 0 || scores[Ontology] > 0 || scores[Spiritualism] > 0 {
		scores[Theology]++
		scores[Ontology]++
	}
	if scores[Geopolitics] > 0 || scores[InstitutionalPolitics] > 0 {
		scores[InstitutionalPolitics]++
	}
	if scores[Conflict] > 0 {
		scores[Conflict] += 2
	}
	if scores[Inquiry] > 0 {
		scores[Inquiry] += 2
	}

	if bestCat == Unknown {
		bestCat, maxScore = resolvePrimaryCategory(scores)
	}

	if maxScore == 0 && len(c) < 15 {
		if strings.Contains(c, "oi") || strings.Contains(c, "ola") || strings.Contains(c, "hey") {
			return Classification{
				Primary:    Greetings,
				Categories: []Category{Greetings},
				Scores:     map[Category]int{Greetings: 1},
			}
		}
	}

	if maxScore == 0 && len(c) > 120 {
		deep := Category("Exploração Profunda")
		return Classification{
			Primary:    deep,
			Categories: []Category{deep},
			Scores:     map[Category]int{deep: 1},
		}
	}

	if bestCat == Inquiry {
		if len(strings.Fields(c)) <= 2 && strings.Contains(c, "?") {
			bestCat = QuickInquiry
		}
		if bestCat == Inquiry && hasDenseScore(scores) {
			bestCat = ConceptualInquiry
		}
		if bestCat == Inquiry && (scores[Relationships] > 0 || scores[Humor] > 0) {
			bestCat = SocialInquiry
		}
	}

	if bestCat == Debate {
		if len(strings.Fields(c)) <= 2 {
			bestCat = QuickDebate
		}
		if bestCat == Debate && hasDenseScore(scores) {
			bestCat = DeepDebate
		}
		if bestCat == Debate && (scores[Relationships] > 0 || scores[Humor] > 0) {
			bestCat = SocialDebate
		}
	}

	return Classification{
		Primary:    bestCat,
		Categories: deriveCategories(bestCat, scores),
		Scores:     enrichScores(bestCat, scores),
		Tone:       AnalyzeTone(c, raw),
	}
}

func (c Classification) CategoryStrings() []string {
	if len(c.Categories) == 0 {
		if c.Primary == "" {
			return nil
		}
		return []string{string(c.Primary)}
	}

	out := make([]string, 0, len(c.Categories))
	for _, category := range c.Categories {
		if category == "" {
			continue
		}
		out = append(out, string(category))
	}
	return out
}

func (c Classification) ScoreStrings() map[string]int {
	if len(c.Scores) == 0 {
		if c.Primary == "" {
			return nil
		}
		return map[string]int{string(c.Primary): 1}
	}

	out := make(map[string]int, len(c.Scores))
	for category, score := range c.Scores {
		if category == "" || score <= 0 {
			continue
		}
		out[string(category)] = score
	}
	if len(out) == 0 && c.Primary != "" {
		out[string(c.Primary)] = 1
	}
	return out
}

func hasDenseScore(scores map[Category]int) bool {
	return scores[Theology] > 0 || scores[Ontology] > 0 || scores[Spiritualism] > 0 ||
		scores[Geopolitics] > 0 || scores[InstitutionalPolitics] > 0 || scores[Socioeconomics] > 0 ||
		scores[Logic] > 0 || scores[ScienceMethod] > 0 ||
		scores[VirtueEthics] > 0 || scores[MoralSystems] > 0
}

func resolvePrimaryCategory(scores map[Category]int) (Category, int) {
	bestCat := Unknown
	maxScore := 0

	for _, category := range orderedCategories {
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

func deriveCategories(primary Category, scores map[Category]int) []Category {
	var categories []Category
	seen := map[Category]bool{}

	add := func(category Category) {
		if category == "" || seen[category] {
			return
		}
		seen[category] = true
		categories = append(categories, category)
	}

	if primary == "" {
		primary = Unknown
	}
	add(primary)

	type scoredCategory struct {
		category Category
		score    int
	}

	var supplementary []scoredCategory
	for _, category := range orderedCategories {
		score := scores[category]
		if score <= 0 || category == primary || category == Unknown {
			continue
		}
		if shouldSkipSupplementaryCategory(primary, category) {
			continue
		}
		supplementary = append(supplementary, scoredCategory{category: category, score: score})
	}

	sort.SliceStable(supplementary, func(i, j int) bool {
		if supplementary[i].score != supplementary[j].score {
			return supplementary[i].score > supplementary[j].score
		}
		if categorySupplementaryPriority(supplementary[i].category) != categorySupplementaryPriority(supplementary[j].category) {
			return categorySupplementaryPriority(supplementary[i].category) < categorySupplementaryPriority(supplementary[j].category)
		}
		return categoryIndex(supplementary[i].category) < categoryIndex(supplementary[j].category)
	})

	for _, item := range supplementary {
		add(item.category)
	}

	return categories
}

func enrichScores(primary Category, scores map[Category]int) map[Category]int {
	out := make(map[Category]int, len(scores)+1)
	for category, score := range scores {
		if score <= 0 {
			continue
		}
		out[category] = score
	}

	if primary != "" && out[primary] == 0 {
		switch primary {
		case QuickInquiry, ConceptualInquiry, SocialInquiry:
			if scores[Inquiry] > 0 {
				out[primary] = scores[Inquiry]
			}
		case QuickDebate, DeepDebate, SocialDebate:
			if scores[Debate] > 0 {
				out[primary] = scores[Debate]
			}
		}
	}
	if primary != "" && out[primary] == 0 {
		out[primary] = 1
	}

	return out
}

func shouldSkipSupplementaryCategory(primary, candidate Category) bool {
	switch primary {
	case QuickInquiry, ConceptualInquiry, SocialInquiry:
		return candidate == Inquiry
	case QuickDebate, DeepDebate, SocialDebate:
		return candidate == Debate
	default:
		return false
	}
}

// IsStopword returns true if the token is a common word with low semantic value.
func IsStopword(token string) bool {
	return stopwords[token]
}

// defaultClassifier wraps the existing package-level functions in the Classifier interface.
type defaultClassifier struct{}

// DefaultClassifier returns the current behavior as a pre-configured Classifier instance.
// This preserves backward compatibility — existing classification logic is unchanged.
func DefaultClassifier() Classifier {
	return defaultClassifier{}
}

// Classify returns the primary category for the given content.
func (d defaultClassifier) Classify(content string) Classification {
	return ClassifyDetailed(content)
}

// ClassifyDetailed returns the primary category, supplementary categories, and raw score data.
func (d defaultClassifier) ClassifyDetailed(content string) DetailedClassification {
	return ClassifyDetailed(content)
}

// Categories returns the default list of PT-BR categories.
func (d defaultClassifier) Categories() []Category {
	out := make([]Category, len(orderedCategories))
	copy(out, orderedCategories)
	return out
}
