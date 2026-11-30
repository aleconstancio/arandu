// Package migrations embeds Probat PostgreSQL runtime, epistemic memory, and decision ledger migrations.
package migrations

import "embed"

// FS holds the ordered SQL migration files.
//
//go:embed *.sql
var FS embed.FS

// RuntimeUpSQL returns the idempotent PostgreSQL DDL for the durable runtime tables and RLS policies.
func RuntimeUpSQL() (string, error) {
	b, err := FS.ReadFile("000001_runtime.up.sql")
	if err != nil {
		return "", err
	}
	return string(b), nil
}

// EpistemicUpSQL returns the idempotent PostgreSQL DDL for the epistemic memory tables and RLS policies.
func EpistemicUpSQL() (string, error) {
	b, err := FS.ReadFile("000002_epistemic_memory.up.sql")
	if err != nil {
		return "", err
	}
	return string(b), nil
}

// DecisionLedgerUpSQL returns the idempotent PostgreSQL DDL for Probat's durable decision,
// evidence, claim, artifact, and append-only hash-chained ledger tables with FORCE RLS.
func DecisionLedgerUpSQL() (string, error) {
	b, err := FS.ReadFile("000003_decision_ledger.up.sql")
	if err != nil {
		return "", err
	}
	return string(b), nil
}
