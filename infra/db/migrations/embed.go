// Package migrations embeds the SQL migration files used by infra/db.
package migrations

import "embed"

// FS holds every numbered up and down migration. Consumers read individual
// files, for example "000002_runs.up.sql", by name.
//
//go:embed *.sql
var FS embed.FS
