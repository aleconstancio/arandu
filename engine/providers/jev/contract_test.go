/*
 * Copyright (c) 2026 Arandu Engine
 * Licensed under the MIT License. See LICENSE in the project root for license information.
 */

package jev

import (
	"encoding/json"
	"strings"
	"testing"
)

// Request marshals with the exact top-level shape documented at docs.typesafe.ai/api.
func TestRequest_MarshalShape(t *testing.T) {
	req := Request{
		State: "Help! My payouts have been failing for 3 days.",
		Model: Model,
		Questions: map[string]Question{
			"is_urgent": {
				Type:         QuestionNoul,
				Instructions: "Does this convey urgency?",
				Criteria: map[string]string{
					"true":  "Explicitly time-sensitive",
					"false": "No urgency expressed",
				},
			},
		},
	}

	raw, err := json.Marshal(req)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}

	var top map[string]json.RawMessage
	if err := json.Unmarshal(raw, &top); err != nil {
		t.Fatalf("unmarshal top level: %v", err)
	}
	for _, key := range []string{"state", "model", "questions"} {
		if _, ok := top[key]; !ok {
			t.Errorf("missing required top-level key %q in %s", key, raw)
		}
	}
	if strings.Contains(string(raw), `"type":"noul"`) == false {
		t.Errorf("question type missing: %s", raw)
	}
}

// Noul answers parse with a value and WITHOUT confidence (by contract).
func TestResponse_NoulAnswer(t *testing.T) {
	payload := `{
		"model": "jev-1.13.0",
		"answers": { "is_urgent": { "type": "noul", "noul": 0.95 } },
		"usage": { "input_tokens": 307, "output_tokens": 20 }
	}`

	var resp Response
	if err := json.Unmarshal([]byte(payload), &resp); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}

	ans := resp.Answers["is_urgent"]
	v, ok := ans.NoulValue()
	if !ok || v != 0.95 {
		t.Fatalf("NoulValue = %v, %v; want 0.95, true", v, ok)
	}
	if ans.HasConfidence() {
		t.Error("noul answers must not carry confidence by contract")
	}
	if _, hasChoice := ans.ChoiceValue(); hasChoice {
		t.Error("noul answer must not carry choice")
	}
	if resp.Usage.InputTokens != 307 {
		t.Errorf("input_tokens = %d; want 307", resp.Usage.InputTokens)
	}
}

// Choice answers parse with option, probabilities and confidence (official sample).
func TestResponse_ChoiceAnswer(t *testing.T) {
	payload := `{
		"model": "jev-1.13.0",
		"answers": {
			"department": {
				"type": "choice",
				"choice": "billing",
				"probabilities": { "billing": 0.88, "technical": 0.12, "sales": 0.0 },
				"confidence": 0.81
			}
		},
		"usage": { "input_tokens": 318, "output_tokens": 34 }
	}`

	var resp Response
	if err := json.Unmarshal([]byte(payload), &resp); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}

	ans := resp.Answers["department"]
	choice, ok := ans.ChoiceValue()
	if !ok || choice != "billing" {
		t.Fatalf("ChoiceValue = %q, %v; want billing, true", choice, ok)
	}
	if !ans.HasConfidence() || *ans.Confidence != 0.81 {
		t.Errorf("confidence = %v; want 0.81", ans.Confidence)
	}
	if ans.Probabilities["billing"] != 0.88 {
		t.Errorf("probabilities[billing] = %v; want 0.88", ans.Probabilities["billing"])
	}
}

// Score answers parse with weighted score, legend and probabilities (official sample).
func TestResponse_ScoreAnswer(t *testing.T) {
	payload := `{
		"model": "jev-1.13.0",
		"answers": {
			"frustration": {
				"type": "score",
				"score": 1.05,
				"legend": { "0": "Calm", "1": "Frustrated", "2": "Very angry" },
				"probabilities": { "0": 0.0, "1": 0.95, "2": 0.05 },
				"confidence": 0.92
			}
		},
		"usage": { "input_tokens": 304, "output_tokens": 18 }
	}`

	var resp Response
	if err := json.Unmarshal([]byte(payload), &resp); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}

	ans := resp.Answers["frustration"]
	if ans.Score == nil || *ans.Score != 1.05 {
		t.Fatalf("score = %v; want 1.05", ans.Score)
	}
	if ans.Legend["1"] != "Frustrated" {
		t.Errorf("legend[1] = %q; want Frustrated", ans.Legend["1"])
	}
	if !ans.HasConfidence() {
		t.Error("score answers must carry confidence by contract")
	}
}

// The pinned model constant must never be an alias.
func TestModel_IsPinned(t *testing.T) {
	if Model != "typesafe/jev-1.13" {
		t.Errorf("Model = %q; must be pinned for deterministic VCR replay", Model)
	}
	if strings.Contains(Model, "latest") || strings.Contains(Model, "preview") {
		t.Errorf("Model %q must not use a moving alias", Model)
	}
}
