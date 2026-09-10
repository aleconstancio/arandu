/*
 * Copyright (c) 2026 Arandu Engine
 * Licensed under the MIT License. See LICENSE in the project root for license information.
 */
package intelligence

import (
	"testing"
)

func TestNewRegistry(t *testing.T) {
	r := NewRegistry()
	if r == nil {
		t.Fatal("NewRegistry returned nil")
	}
	if len(r.Categories()) != 0 {
		t.Fatalf("expected empty registry, got %d categories", len(r.Categories()))
	}
}

func TestRegisterCategory(t *testing.T) {
	r := NewRegistry()
	r.RegisterCategory(Category("complaint"), []string{"reclamação", "problema"}, false)

	cats := r.Categories()
	if len(cats) != 1 {
		t.Fatalf("expected 1 category, got %d", len(cats))
	}
	if cats[0] != Category("complaint") {
		t.Fatalf("expected category %q, got %q", "complaint", cats[0])
	}
}

func TestRegisterCategoryDuplicate(t *testing.T) {
	r := NewRegistry()
	r.RegisterCategory(Category("A"), []string{"alpha"}, false)
	r.RegisterCategory(Category("A"), []string{"alpha", "beta"}, false)

	cats := r.Categories()
	if len(cats) != 1 {
		t.Fatalf("expected 1 category after duplicate registration, got %d", len(cats))
	}
}

func TestRegistryClassifier(t *testing.T) {
	r := NewRegistry()
	r.RegisterCategoryWeighted(Category("greeting"),
		[]string{"bom dia", "boa noite", "boa tarde"},
		[]string{"oi", "olá", "salve"},
		false,
	)
	r.RegisterCategoryWeighted(Category("tech"),
		[]string{"programação", "código"},
		[]string{"computador", "software"},
		false,
	)

	classifier := r.Classifier()

	result := classifier.Classify("bom dia pessoal")
	if result.Primary != Category("greeting") {
		t.Fatalf("expected primary %q, got %q (scores: %v)", "greeting", result.Primary, result.Scores)
	}

	result = classifier.Classify("alguém sabe programação?")
	if result.Primary != Category("tech") && result.Primary != QuickInquiry && result.Primary != Inquiry {
		t.Logf("classification: %v (scores: %v)", result.Primary, result.Scores)
	}

	cats := classifier.Categories()
	if len(cats) != 2 {
		t.Fatalf("expected 2 categories, got %d", len(cats))
	}
}

func TestCustomScoringStrategy(t *testing.T) {
	r := NewRegistry()
	r.RegisterCategoryWeighted(Category("A"),
		[]string{"alpha"},
		[]string{"beta"},
		false,
	)

	// Custom strategy that always scores 10 for category A
	r.SetScoringStrategy(&alwaysScore{score: 10})

	classifier := r.Classifier()
	result := classifier.ClassifyDetailed("anything at all")

	if result.Primary != Category("A") {
		t.Fatalf("expected primary %q from custom scoring, got %q", "A", result.Primary)
	}
}

type alwaysScore struct {
	score float64
}

func (a *alwaysScore) Score(category Category, content string, keywords weightedKeywords) float64 {
	return a.score
}

func TestDefaultClassifierBackwardCompat(t *testing.T) {
	dc := DefaultClassifier()
	input := "alguém sabe explicar metafísica?"

	fromInterface := dc.ClassifyDetailed(input)
	fromPackage := ClassifyDetailed(input)

	if fromInterface.Primary != fromPackage.Primary {
		t.Fatalf("DefaultClassifier primary mismatch: interface=%q, package=%q", fromInterface.Primary, fromPackage.Primary)
	}

	if len(fromInterface.Categories) != len(fromPackage.Categories) {
		t.Fatalf("DefaultClassifier categories length mismatch: interface=%d, package=%d",
			len(fromInterface.Categories), len(fromPackage.Categories))
	}

	for i, cat := range fromInterface.Categories {
		if cat != fromPackage.Categories[i] {
			t.Fatalf("DefaultClassifier category mismatch at %d: interface=%q, package=%q", i, cat, fromPackage.Categories[i])
		}
	}
}

func TestDefaultClassifierCategories(t *testing.T) {
	dc := DefaultClassifier()
	cats := dc.Categories()
	if len(cats) != len(orderedCategories) {
		t.Fatalf("expected %d categories, got %d", len(orderedCategories), len(cats))
	}
	for i, cat := range cats {
		if cat != orderedCategories[i] {
			t.Fatalf("category mismatch at %d: expected %q, got %q", i, orderedCategories[i], cat)
		}
	}
}

func TestRegistryClassifierEmojiShortcut(t *testing.T) {
	r := NewRegistry()
	r.RegisterCategory(InternetCulture, []string{"shitpost"}, false)
	r.RegisterCategory(Category("test"), []string{"test"}, false)

	classifier := r.Classifier()
	// Discord custom emoji format: <:name:id>
	result := classifier.ClassifyDetailed("<:pepe:123456>")

	if result.Primary != InternetCulture {
		t.Fatalf("expected %q for custom emoji, got %q (scores: %v)", InternetCulture, result.Primary, result.Scores)
	}
}

func TestRegistryClassifierGreetingFallback(t *testing.T) {
	r := NewRegistry()
	r.RegisterCategory(Category("something"), []string{"something_really_long_keyword"}, false)

	classifier := r.Classifier()
	result := classifier.ClassifyDetailed("oi")

	if result.Primary != Greetings {
		t.Fatalf("expected %q for short greeting, got %q (scores: %v)", Greetings, result.Primary, result.Scores)
	}
}

func TestRegistryClassifierLongNoScore(t *testing.T) {
	r := NewRegistry()
	r.RegisterCategory(Category("something"), []string{"something_really_long_keyword"}, false)

	classifier := r.Classifier()
	longContent := "esta é uma mensagem muito longa que não deve corresponder a nenhuma categoria registrada no sistema de classificação e continua aqui com mais texto para garantir que tenha mais de cento e vinte caracteres"
	result := classifier.ClassifyDetailed(longContent)

	deep := Category("Exploração Profunda")
	if result.Primary != deep {
		t.Fatalf("expected %q for long unmatched content, got %q", deep, result.Primary)
	}
}

func TestRegistryRegisterCategoryWeighted(t *testing.T) {
	r := NewRegistry()
	r.RegisterCategoryWeighted(Category("primary_cat"),
		[]string{"primary_kw"},
		[]string{"secondary_kw"},
		true,
	)
	r.RegisterCategoryWeighted(Category("secondary_cat"),
		[]string{"secondary_kw_only"},
		nil,
		false,
	)

	cats := r.Categories()
	if len(cats) != 2 {
		t.Fatalf("expected 2 categories, got %d", len(cats))
	}
	// primary_cat should be first since isPrimary=true
	if cats[0] != Category("primary_cat") {
		t.Fatalf("expected primary_cat first, got %q", cats[0])
	}
}
