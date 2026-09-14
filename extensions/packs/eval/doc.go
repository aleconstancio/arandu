// Package eval provides a deterministic harness for running Domain Pack
// fixtures through the Arandu agent pipeline. It is intentionally
// LLM-free: the harness uses mocks for classify / assemble / generate,
// and uses the pack's real grounding rule for validate. This lets a
// CI job prove that a pack's contracts hold without spending on
// inference.
//
// The eval CLI subcommand (cmd/arandu-pack `eval <dir>`) and the
// integration test in this package are the regression net for the
// Domain Pack contract.
package eval
