/*
 * Copyright (c) 2026 Arandu Engine
 * Licensed under the MIT License. See LICENSE in the project root for license information.
 */
package intelligence

import (
	"context"
	"strings"
)

// Config controls classifier behavior.
type Config struct {
	// Categories maps category names to their primary keywords.
	Categories map[string][]string
	// MinScore is the minimum raw score a category must reach to be included.
	MinScore float64
	// MaxCategories limits the number of supplementary categories returned.
	MaxCategories int
}

// DefaultConfig returns the default classifier configuration.
func DefaultConfig() *Config {
	return &Config{
		Categories:    buildDefaultCategories(),
		MinScore:      0.3,
		MaxCategories: 3,
	}
}

func buildDefaultCategories() map[string][]string {
	cats := make(map[string][]string, len(pillars))
	for cat, kw := range pillars {
		cats[string(cat)] = kw.Primary
	}
	return cats
}

// ClassifyDetailedWithConfig performs classification using the given configuration.
// The context parameter is reserved for future use (e.g., async scoring, LLM-based classification).
func ClassifyDetailedWithConfig(_ context.Context, content string, config *Config) Classification {
	if config == nil {
		config = DefaultConfig()
	}

	c := strings.ToLower(content)
	tokens := Tokenize(c)

	if isDiscordEmoji(c) {
		return emojiClassification()
	}

	customPillars := buildCustomPillars(config)
	scores := scoreAgainstPillars(c, tokens, customPillars)

	minScore := int(config.MinScore)
	if minScore < 1 {
		minScore = 1
	}
	for cat, score := range scores {
		if score < minScore {
			delete(scores, cat)
		}
	}

	result := finalizeClassification(Unknown, 0, c, content, scores)

	if config.MaxCategories > 0 && len(result.Categories) > config.MaxCategories {
		result.Categories = result.Categories[:config.MaxCategories]
	}

	return result
}

func buildCustomPillars(config *Config) map[Category]weightedKeywords {
	out := make(map[Category]weightedKeywords, len(config.Categories))
	for name, keywords := range config.Categories {
		out[Category(name)] = weightedKeywords{
			Primary: keywords,
		}
	}
	return out
}
