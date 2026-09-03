// Package grounding provides post-flight validation of LLM output against citation anchors.
package grounding

import (
	"context"
	"fmt"
	"regexp"
	"strings"

	"github.com/aleconstancio/arandu/v2/engine/core/prompt/promptcore"
)

// GroundingValidator verifies that LLM output references source context items
// using the anchor format defined in the blueprint's GroundingRule.
type GroundingValidator struct {
	Rule          promptcore.GroundingRule
	AvailableIDs  map[string][]string // layer name → item IDs
}

// NewGroundingValidator creates a validator from a rule and the assembled context's item IDs.
func NewGroundingValidator(rule promptcore.GroundingRule, allocatedItems map[string][]promptcore.ContextItem) *GroundingValidator {
	ids := make(map[string][]string, len(allocatedItems))
	for layer, items := range allocatedItems {
		for _, item := range items {
			ids[layer] = append(ids[layer], item.ID)
		}
	}
	return &GroundingValidator{Rule: rule, AvailableIDs: ids}
}

// Validate checks LLM output for proper citation anchors.
//
// The blueprint's anchor_format must produce a regex with exactly two
// capturing groups: (1) the layer name, (2) the item id. The contract:
//
//	"\\[{layer}:{id}\\]"   -> captures any layer and id, recommended
//	"\\[(kb|ticket):{id}\\]" -> captures the literal layer, also OK
//	"\\[(?:kb|ticket):{id}\\]" -> BROKEN: `(?:...)` is non-capturing,
//	                              so the layer is never extracted
//	                              and the validator finds no anchors
//
// Use the {layer} and {id} placeholders (not raw regex groups) so the
// validator can apply its substitution. Layer names listed in
// RequiredAnchors must match what the first capture group produces.
func (v *GroundingValidator) Validate(_ context.Context, llmOutput string) promptcore.GroundingResult {
	// Build a regex to find anchors in the output based on the anchor format.
	// Default format: "source:{layer}:{id}"
	anchorPattern := v.Rule.AnchorFormat
	anchorPattern = strings.ReplaceAll(anchorPattern, "{layer}", `([\w-]+)`)
	anchorPattern = strings.ReplaceAll(anchorPattern, "{id}", `([\w:-]+)`)

	re, err := regexp.Compile(anchorPattern)
	if err != nil {
		return promptcore.GroundingResult{
			Valid: false,
			Error: fmt.Sprintf("invalid anchor format pattern: %v", err),
		}
	}

	matches := re.FindAllStringSubmatch(llmOutput, -1)

	var found, verified, missing, fabricated []string
	foundLayers := make(map[string]bool)

	for _, match := range matches {
		if len(match) >= 3 {
			layer := match[1]
			id := match[2]
			anchor := fmt.Sprintf("source:%s:%s", layer, id)
			found = append(found, anchor)

			// Check if this ID exists in the allocated items for this layer.
			if promptcore.ContainsStr(v.AvailableIDs[layer], id) {
				verified = append(verified, anchor)
				foundLayers[layer] = true
			} else if v.Rule.MaxFabricated <= 0 {
				// MaxFabricated disabled: fabricated anchors are always missing.
				missing = append(missing, anchor)
			} else {
				fabricated = append(fabricated, anchor)
			}
		}
	}

	// Check required anchors (layers).
	var anchorsMissing []string
	for _, required := range v.Rule.RequiredAnchors {
		if !foundLayers[required] {
			anchorsMissing = append(anchorsMissing, required)
		}
	}

	valid := true
	if len(verified) < v.Rule.MinAnchors {
		valid = false
	}
	if v.Rule.Strict && len(verified) < len(found) {
		valid = false
	}
	if len(anchorsMissing) > 0 {
		valid = false
	}
	if len(missing) > 0 {
		valid = false
	}

	fabricatedCount := len(fabricated)
	if v.Rule.MaxFabricated > 0 && fabricatedCount > v.Rule.MaxFabricated {
		valid = false
		missing = append(missing, fabricated...)
	}

	// Include fabricated/missing IDs in AnchorsMissing as well.
	allMissing := append([]string{}, missing...)
	for _, mReq := range anchorsMissing {
		allMissing = append(allMissing, "required:"+mReq)
	}

	return promptcore.GroundingResult{
		Valid:           valid,
		AnchorsFound:    found,
		AnchorsVerified: verified,
		AnchorsMissing:  allMissing,
		FabricatedCount: fabricatedCount,
	}
}
