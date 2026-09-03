package grounding

import (
	"context"
	"testing"

	"github.com/aleconstancio/arandu/v2/engine/core/prompt/promptcore"
)

func TestGroundingValidator_ValidCitations(t *testing.T) {
	v := NewGroundingValidator(
		promptcore.GroundingRule{
			AnchorFormat:    `source:{layer}:{id}`,
			MinAnchors:      1,
			RequiredAnchors: []string{"kb"},
		},
		map[string][]promptcore.ContextItem{
			"kb": {{ID: "doc-1"}, {ID: "doc-2"}},
		},
	)

	result := v.Validate(context.Background(), "According to source:kb:doc-1, the answer is 42.")
	if !result.Valid {
		t.Errorf("expected valid, got invalid: %v", result.AnchorsMissing)
	}
	if len(result.AnchorsFound) != 1 {
		t.Errorf("expected 1 anchor found, got %d", len(result.AnchorsFound))
	}
}

func TestGroundingValidator_MissingRequiredAnchor(t *testing.T) {
	v := NewGroundingValidator(
		promptcore.GroundingRule{
			AnchorFormat:    `source:{layer}:{id}`,
			RequiredAnchors: []string{"kb", "ticket"},
		},
		map[string][]promptcore.ContextItem{
			"kb":     {{ID: "doc-1"}},
			"ticket": {{ID: "t-1"}},
		},
	)

	result := v.Validate(context.Background(), "According to source:kb:doc-1, done.")
	if result.Valid {
		t.Error("expected invalid (missing required anchor 'ticket')")
	}
}

func TestGroundingValidator_FabricatedAnchor(t *testing.T) {
	v := NewGroundingValidator(
		promptcore.GroundingRule{
			AnchorFormat:  `source:{layer}:{id}`,
			MinAnchors:    0,
			MaxFabricated: 0, // disabled: fabricated = missing
		},
		map[string][]promptcore.ContextItem{
			"kb": {{ID: "real-1"}},
		},
	)

	result := v.Validate(context.Background(), "See source:kb:fake-999 for details.")
	if result.Valid {
		t.Error("expected invalid (fabricated anchor)")
	}
}

func TestGroundingValidator_NoAnchorsMinZero(t *testing.T) {
	v := NewGroundingValidator(
		promptcore.GroundingRule{
			AnchorFormat: `source:{layer}:{id}`,
			MinAnchors:   0,
		},
		map[string][]promptcore.ContextItem{},
	)

	result := v.Validate(context.Background(), "No citations here.")
	if !result.Valid {
		t.Errorf("expected valid (min_anchors=0), got invalid: %v", result.AnchorsMissing)
	}
}

func TestGroundingValidator_InvalidAnchorFormat(t *testing.T) {
	v := NewGroundingValidator(
		promptcore.GroundingRule{
			AnchorFormat: `[invalid(`,
		},
		map[string][]promptcore.ContextItem{},
	)

	result := v.Validate(context.Background(), "text")
	if result.Valid {
		t.Error("expected invalid for bad anchor format")
	}
	if result.Error == "" {
		t.Error("expected error message for bad format")
	}
}

func TestGroundingValidator_StrictMode(t *testing.T) {
	v := NewGroundingValidator(
		promptcore.GroundingRule{
			AnchorFormat: `source:{layer}:{id}`,
			MinAnchors:   0,
			Strict:       true,
		},
		map[string][]promptcore.ContextItem{
			"kb": {{ID: "real-1"}},
		},
	)

	// Fabricated anchor should fail in strict mode
	result := v.Validate(context.Background(), "See source:kb:fake-999.")
	if result.Valid {
		t.Error("expected invalid in strict mode with fabricated anchor")
	}
}
