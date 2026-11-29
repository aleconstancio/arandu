// Package migrations embeds Arandu PostgreSQL runtime and epistemic memory migrations.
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
