/*
 * Copyright (c) 2026 Arandu Engine
 * Licensed under the MIT License. See LICENSE in the project root for license information.
 */

// Package jev holds the System One decision contract used by TypeSafe's Jev model.
//
// Jev is a decision-only model: it evaluates a state against typed questions and
// returns typed answers with calibrated probabilities. It never returns prose.
// This package defines the wire contract only (POST {base}/v1/systemone); the
// transport lives with the provider that serves it.
//
// Two backends speak this identical contract:
//   - TypeSafe direct:  https://api.typesafe.ai
//   - OpenRouter:       https://openrouter.ai  (model "typesafe/jev-1.13", any OpenRouter key)
//
// Contract verified against docs.typesafe.ai/api and openrouter.ai/docs/guides/community/jev
// on 2026-09-30.
package jev

// SystemOnePath is the evaluation endpoint path, identical on both backends.
const SystemOnePath = "/v1/systemone"

// Model is the pinned Jev model ID for the OpenRouter backend.
// Pinned (not an alias) so VCR replay stays deterministic: request hash covers URL+body.
// Bare "typesafe/jev-latest" errors on OpenRouter; the tilde alias "~typesafe/jev-latest"
// tracks releases but must not be used in committed code or recorded cassettes.
const Model = "typesafe/jev-1.13"

// DefaultTypeSafeBaseURL is the TypeSafe direct backend.
const DefaultTypeSafeBaseURL = "https://api.typesafe.ai"

// DefaultOpenRouterBaseURL is the OpenRouter backend (billed to the OpenRouter account).
const DefaultOpenRouterBaseURL = "https://openrouter.ai"

// DefaultOpenCodeBaseURL is the OpenCode Inference backend.
const DefaultOpenCodeBaseURL = "https://opencode.ai/inference"

// OpenCodeModelFree is the free JEV 1.13 snapshot served via OpenCode.
const OpenCodeModelFree = "jev-1.13-free"

// QuestionType selects one of the three System One primitives.
type QuestionType string

const (
	// QuestionNoul is a yes/no question; the answer carries the probability of yes.
	QuestionNoul QuestionType = "noul"
	// QuestionChoice picks one option from a rubric; the answer carries probabilities
	// and a confidence value.
	QuestionChoice QuestionType = "choice"
	// QuestionScore rates state on an ordered 2-10 level scale; the answer carries a
	// weighted score, per-level probabilities, and a confidence value.
	QuestionScore QuestionType = "score"
)

// Question is one typed question in the request's questions map. The map key is the
// question id; answers come back under the same id.
type Question struct {
	Type QuestionType `json:"type"`
	// Instructions is the question text. Per the contract it may also be an object or
	// array (structured instructions), hence the any type.
	Instructions any `json:"instructions"`
	// Criteria is type-specific: noul → {true,false} descriptions; choice →
	// option→rubric map (max 255 options); score → ordered array of 2-10 level
	// descriptions.
	Criteria any `json:"criteria,omitempty"`
}

// Request is the body of POST {base}/v1/systemone.
// Limits: state + longest question ≤ ~32k tokens; text input only
// (string, JSON object, or array of text values).
type Request struct {
	State     any                 `json:"state"`
	Model     string              `json:"model"`
	Questions map[string]Question `json:"questions"`
}

// Response is the body returned by the evaluation endpoint.
type Response struct {
	// Model reports the versioned snapshot that served the call (e.g.
	// "typesafe/jev-1.13-20260917" on OpenRouter, "jev-1.13.0" on TypeSafe direct).
	Model   string            `json:"model"`
	Answers map[string]Answer `json:"answers"`
	Usage   Usage             `json:"usage"`
}

// Usage reports token accounting. Output tokens are free on both backends;
// OpenRouter additionally reports Cost in USD.
type Usage struct {
	InputTokens  int     `json:"input_tokens"`
	OutputTokens int     `json:"output_tokens"`
	Cost         float64 `json:"cost,omitempty"`
}

// Answer is the typed answer for one question, keyed by the question id.
// Shape varies by question type — check Type before reading fields:
//   - noul:   Noul only (no Confidence field by contract)
//   - choice: Choice, Probabilities, Confidence
//   - score:  Score, Legend, Probabilities, Confidence
type Answer struct {
	Type          QuestionType       `json:"type"`
	Noul          *float64           `json:"noul,omitempty"`
	Choice        *string            `json:"choice,omitempty"`
	Score         *float64           `json:"score,omitempty"`
	Legend        map[string]string  `json:"legend,omitempty"`
	Probabilities map[string]float64 `json:"probabilities,omitempty"`
	// Confidence is absent on noul answers; reading it as 0.0 would be a bug.
	Confidence *float64 `json:"confidence,omitempty"`
}

// NoulValue returns the yes probability of a noul answer.
func (a Answer) NoulValue() (float64, bool) {
	if a.Noul == nil {
		return 0, false
	}
	return *a.Noul, true
}

// ChoiceValue returns the highest-probability option of a choice answer.
func (a Answer) ChoiceValue() (string, bool) {
	if a.Choice == nil {
		return "", false
	}
	return *a.Choice, true
}

// HasConfidence reports whether the answer carries a confidence value.
// False for noul answers by contract — not an error.
func (a Answer) HasConfidence() bool {
	return a.Confidence != nil
}
