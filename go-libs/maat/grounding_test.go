package maat

import (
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
