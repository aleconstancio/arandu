// Package walkthrough builds anchored, ordered explanations of revision
// changes.
//
// A walkthrough is generated for a from/to revision range. Each stop anchors
// to a line range in the target revision and carries descriptive observations:
// a decision, a cost, a limitation, a difference or an untested area. The
// package never assigns verdicts, severities or code-review findings; review
// and approval stay separate actions.
//
// Build validates and orders generated stops and caches results by revision
// hashes, prompt pack, model and language. Generator is an interface, so hosts
// and tests inject their own implementation. The package performs no LLM,
// network or provider calls itself.
//
// Check compares a walkthrough with a newer revision. Stops whose anchors are
// missing or refer to changed content are outdated; changes that no stop
// covers are not covered.
package walkthrough
