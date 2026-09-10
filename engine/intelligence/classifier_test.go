/*
 * Copyright (c) 2026 Arandu Engine
 * Licensed under the MIT License. See LICENSE in the project root for license information.
 */
package intelligence

import "testing"

func TestClassifyDetailedReturnsPrimaryAndSupplementaryCategories(t *testing.T) {
	// "desonesto" (Primary Conflict: 5) + "teologia" (Primary Theology: 5) + "constitucional" (Primary Politics: 5)
	result := ClassifyDetailed("cara, teu argumento sobre teologia e a ordem constitucional foi desonesto pra caralho")

	if result.Primary != Conflict {
		t.Fatalf("expected primary category %q, got %q", Conflict, result.Primary)
	}

	expected := map[Category]bool{
		Conflict:              false,
		Theology:              false,
		InstitutionalPolitics: false,
	}
	for _, category := range result.Categories {
		if _, ok := expected[category]; ok {
			expected[category] = true
		}
	}
	for category, found := range expected {
		if !found {
			t.Fatalf("expected category %q in %#v (scores: %v)", category, result.Categories, result.Scores)
		}
	}
}

func TestClassifyDetailedKeepsRefinedPrimaryWhilePreservingDenseTheme(t *testing.T) {
	// "alguém sabe" (Primary Inquiry: 5) + "explicar" (Primary Inquiry: 5) + "metafísica" (Primary Ontology: 5)
	result := ClassifyDetailed("alguém sabe explicar o que é deus na metafísica?")

	if result.Primary != ConceptualInquiry {
		t.Fatalf("expected primary category %q, got %q (scores: %v)", ConceptualInquiry, result.Primary, result.Scores)
	}

	hasOntology := false
	for _, category := range result.Categories {
		if category == Ontology {
			hasOntology = true
			break
		}
	}
	if !hasOntology {
		t.Fatalf("expected ontology to be preserved in %#v", result.Categories)
	}
}

func TestAnalyzeToneDifferentiatesHypeFromConflict(t *testing.T) {
	// Brazilian Capslock Paradox: CAPS + Laughs = Hype
	hype := ClassifyDetailed("CARALHO O GOL FOI LINDO DEMAIS KKKKKKKK")
	if hype.Tone.Euphoria < 0.5 {
		t.Errorf("expected high euphoria for hype message, got %f", hype.Tone.Euphoria)
	}
	if hype.Tone.Conflict > 0.3 {
		t.Errorf("expected low conflict for hype message, got %f", hype.Tone.Conflict)
	}

	// CAPS + Negative Triggers = Conflict
	angry := ClassifyDetailed("CALA A BOCA VOCE NAO SABE DE NADA")
	if angry.Tone.Conflict < 0.5 {
		t.Errorf("expected high conflict for angry message, got %f", angry.Tone.Conflict)
	}
}
