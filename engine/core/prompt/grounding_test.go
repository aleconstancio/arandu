package prompt

import (
	"context"
	"slices"
	"testing"
)

func TestGroundingValidatorValidAnchors(t *testing.T) {
	allocatedItems := map[string][]ContextItem{
		"docs": {
			{ID: "doc-1", Content: "the law says..."},
			{ID: "doc-2", Content: "precedent XYZ"},
		},
	}
	rule := GroundingRule{
		AnchorFormat: "source:{layer}:{id}",
		MinAnchors:   1,
	}
	v := NewGroundingValidator(rule, allocatedItems)

	output := "According to source:docs:doc-1, this is correct. See also source:docs:doc-2."
	result := v.Validate(nil, output)

	if !result.Valid {
		t.Errorf("expected valid, got invalid")
	}
	if len(result.AnchorsFound) != 2 {
		t.Errorf("expected 2 anchors found, got %d: %v", len(result.AnchorsFound), result.AnchorsFound)
	}
	if len(result.AnchorsVerified) != 2 {
		t.Errorf("expected 2 anchors verified, got %d: %v", len(result.AnchorsVerified), result.AnchorsVerified)
	}
	if len(result.AnchorsMissing) != 0 {
		t.Errorf("expected 0 anchors missing, got %d: %v", len(result.AnchorsMissing), result.AnchorsMissing)
	}
}

func TestGroundingValidatorFabricatedAnchor(t *testing.T) {
	allocatedItems := map[string][]ContextItem{
		"docs": {{ID: "real-doc", Content: "real content"}},
	}
	rule := GroundingRule{
		AnchorFormat: "source:{layer}:{id}",
		MinAnchors:   1,
	}
	v := NewGroundingValidator(rule, allocatedItems)

	output := "Per source:docs:fake-id, this is fabricated."
	result := v.Validate(nil, output)

	if result.Valid {
		t.Error("expected invalid when anchor references non-existent ID")
	}
	if len(result.AnchorsMissing) == 0 {
		t.Error("expected missing anchors list to be non-empty")
	}
}

func TestGroundingValidatorMinAnchors(t *testing.T) {
	allocatedItems := map[string][]ContextItem{
		"docs": {
			{ID: "doc-1", Content: "content 1"},
			{ID: "doc-2", Content: "content 2"},
		},
	}
	rule := GroundingRule{
		AnchorFormat: "source:{layer}:{id}",
		MinAnchors:   2,
	}
	v := NewGroundingValidator(rule, allocatedItems)

	output := "Only one citation: source:docs:doc-1."
	result := v.Validate(nil, output)

	if result.Valid {
		t.Error("expected invalid when below min anchors")
	}
	// 1 found, 1 verified, 0 missing IDs, but below min
}

func TestGroundingValidatorRequiredAnchors(t *testing.T) {
	allocatedItems := map[string][]ContextItem{
		"docs":   {{ID: "d1", Content: "doc"}},
		"memory": {{ID: "m1", Content: "memory"}},
	}
	rule := GroundingRule{
		AnchorFormat:    "source:{layer}:{id}",
		RequiredAnchors: []string{"docs", "memory"},
		MinAnchors:      1,
	}
	v := NewGroundingValidator(rule, allocatedItems)

	output := "Only references docs: source:docs:d1."
	result := v.Validate(nil, output)

	if result.Valid {
		t.Error("expected invalid when required layer 'memory' is missing")
	}
}

func TestGroundingValidatorRequiredAnchorsAllPresent(t *testing.T) {
	allocatedItems := map[string][]ContextItem{
		"docs":   {{ID: "d1", Content: "doc"}},
		"memory": {{ID: "m1", Content: "memory"}},
	}
	rule := GroundingRule{
		AnchorFormat:    "source:{layer}:{id}",
		RequiredAnchors: []string{"docs", "memory"},
		MinAnchors:      1,
	}
	v := NewGroundingValidator(rule, allocatedItems)

	output := "I checked source:docs:d1 and source:memory:m1."
	result := v.Validate(nil, output)

	if !result.Valid {
		t.Errorf("expected valid when all required layers are cited, got invalid: missing=%v", result.AnchorsMissing)
	}
}

func TestGroundingValidatorStrictMode(t *testing.T) {
	allocatedItems := map[string][]ContextItem{
		"docs": {
			{ID: "real", Content: "real content"},
			{ID: "also-real", Content: "more real"},
		},
	}
	rule := GroundingRule{
		AnchorFormat: "source:{layer}:{id}",
		Strict:       true,
		MinAnchors:   1,
	}
	v := NewGroundingValidator(rule, allocatedItems)

	output := "source:docs:real is real, but source:docs:fake is made up."
	result := v.Validate(nil, output)

	if result.Valid {
		t.Error("expected invalid in strict mode when any anchor is unverified")
	}
}

func TestGroundingValidatorNoAnchorsInOutput(t *testing.T) {
	allocatedItems := map[string][]ContextItem{
		"docs": {{ID: "d1", Content: "something"}},
	}
	rule := GroundingRule{
		AnchorFormat: "source:{layer}:{id}",
		MinAnchors:   1,
	}
	v := NewGroundingValidator(rule, allocatedItems)

	result := v.Validate(nil, "No citations at all in this output.")

	if result.Valid {
		t.Error("expected invalid with zero citations when MinAnchors=1")
	}
}

func TestGroundingValidatorMaxFabricatedWithinLimit(t *testing.T) {
	allocatedItems := map[string][]ContextItem{
		"docs": {
			{ID: "real-1", Content: "real content"},
			{ID: "real-2", Content: "more real"},
		},
	}
	rule := GroundingRule{
		AnchorFormat:  "source:{layer}:{id}",
		MinAnchors:    1,
		MaxFabricated: 2,
	}
	v := NewGroundingValidator(rule, allocatedItems)

	// 2 verified + 1 fabricated = fabricatedCount 1, within MaxFabricated=2
	output := "source:docs:real-1 and source:docs:real-2 and source:docs:fabricated."
	result := v.Validate(nil, output)

	if !result.Valid {
		t.Errorf("expected valid when fabricatedCount (1) <= MaxFabricated (2), got invalid: missing=%v", result.AnchorsMissing)
	}
	if result.FabricatedCount != 1 {
		t.Errorf("expected FabricatedCount=1, got %d", result.FabricatedCount)
	}
}

func TestGroundingValidatorMaxFabricatedExceedsLimit(t *testing.T) {
	allocatedItems := map[string][]ContextItem{
		"docs": {
			{ID: "real-1", Content: "real content"},
		},
	}
	rule := GroundingRule{
		AnchorFormat:  "source:{layer}:{id}",
		MinAnchors:    1,
		MaxFabricated: 1,
	}
	v := NewGroundingValidator(rule, allocatedItems)

	// 1 verified + 2 fabricated = fabricatedCount 2, exceeds MaxFabricated=1
	output := "source:docs:real-1 and source:docs:fake1 and source:docs:fake2."
	result := v.Validate(nil, output)

	if result.Valid {
		t.Error("expected invalid when fabricatedCount (2) > MaxFabricated (1)")
	}
	if result.FabricatedCount != 2 {
		t.Errorf("expected FabricatedCount=2, got %d", result.FabricatedCount)
	}
	if len(result.AnchorsMissing) == 0 {
		t.Error("expected AnchorsMissing to contain the fabricated anchors")
	}
}

func TestGroundingValidatorMaxFabricatedZeroDisabled(t *testing.T) {
	allocatedItems := map[string][]ContextItem{
		"docs": {
			{ID: "real-1", Content: "real content"},
		},
	}
	rule := GroundingRule{
		AnchorFormat:  "source:{layer}:{id}",
		MinAnchors:    1,
		MaxFabricated: 0, // disabled
	}
	v := NewGroundingValidator(rule, allocatedItems)

	// MaxFabricated=0: fabricated anchors are treated as missing (existing behavior)
	output := "source:docs:real-1 and source:docs:fake."
	result := v.Validate(nil, output)

	if result.Valid {
		t.Error("expected invalid when MaxFabricated=0 and fabricated anchors present")
	}
	// When MaxFabricated=0, fabricated anchors go to missing directly,
	// so FabricatedCount stays 0 (the separate fabricated slice is unused).
	if result.FabricatedCount != 0 {
		t.Errorf("expected FabricatedCount=0 (disabled), got %d", result.FabricatedCount)
	}
	// Fabricated anchors should appear in AnchorsMissing
	if len(result.AnchorsMissing) == 0 {
		t.Error("expected AnchorsMissing to contain the fabricated anchor")
	}
}

func TestGroundingValidatorEmptyItems(t *testing.T) {
	v := NewGroundingValidator(GroundingRule{
		AnchorFormat: "source:{layer}:{id}",
		MinAnchors:   1,
	}, map[string][]ContextItem{})

	result := v.Validate(nil, "source:docs:anything")
	if result.Valid {
		t.Error("expected invalid — no items allocated, and MinAnchors cannot be met")
	}
}

func TestNewGroundingValidatorBuildsIDMap(t *testing.T) {
	items := map[string][]ContextItem{
		"a": {{ID: "a1"}, {ID: "a2"}},
		"b": {{ID: "b1"}},
	}
	v := NewGroundingValidator(GroundingRule{AnchorFormat: "source:{layer}:{id}"}, items)

	if len(v.AvailableIDs) != 2 {
		t.Errorf("expected 2 layers in AvailableIDs, got %d", len(v.AvailableIDs))
	}
	if len(v.AvailableIDs["a"]) != 2 {
		t.Errorf("expected 2 IDs for layer 'a', got %d", len(v.AvailableIDs["a"]))
	}
	if len(v.AvailableIDs["b"]) != 1 {
		t.Errorf("expected 1 ID for layer 'b', got %d", len(v.AvailableIDs["b"]))
	}
}

// TestGroundingValidator_NonCapturingLayerSkipsAnchors pins the
// contract documented on GroundingValidator.Validate: the regex must
// produce two capturing groups, one for the layer and one for the id.
// Using `(?:...)` (non-capturing) silently skips every anchor and the
// validator reports no required layers as found. This is the bug we
// hit in the customer-support / sales-assist / marketing-research
// reference packs before the eval harness surfaced it.
func TestGroundingValidator_NonCapturingLayerSkipsAnchors(t *testing.T) {
	items := map[string][]ContextItem{
		"kb": {{ID: "42"}},
	}
	// (?:kb|ticket) is the WRONG form — non-capturing alternation.
	rule := GroundingRule{
		RequiredAnchors: []string{"kb"},
		AnchorFormat:    `\[(?:kb|ticket):{id}\]`,
	}
	v := NewGroundingValidator(rule, items)
	res := v.Validate(context.Background(), "[kb:42] hello")
	if res.IsValid() {
		t.Errorf("non-capturing layer should fail validation; got valid with anchors %v", res.Anchors())
	}
	if !slices.Contains(res.MissingAnchors(), "required:kb") {
		t.Errorf("expected required:kb in missing anchors, got %v", res.MissingAnchors())
	}

	// The correct form using {layer} placeholder.
	ruleGood := GroundingRule{
		RequiredAnchors: []string{"kb"},
		AnchorFormat:    `\[{layer}:{id}\]`,
	}
	vGood := NewGroundingValidator(ruleGood, items)
	resGood := vGood.Validate(context.Background(), "[kb:42] hello")
	if !resGood.IsValid() {
		t.Errorf("{layer}/{id} form should validate; got missing %v", resGood.MissingAnchors())
	}
	if len(resGood.Anchors()) != 1 || resGood.Anchors()[0] != "source:kb:42" {
		t.Errorf("expected anchor [source:kb:42], got %v", resGood.Anchors())
	}
}

// contains is a helper function that checks if a string slice contains a value.
// Deprecated: Use slices.Contains() instead.
