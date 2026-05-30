package db

import (
	"database/sql"
	"fmt"
	"io/fs"
	"log"
	"regexp"
	"sort"
)

// Migration represents a single numbered migration with up and down SQL.
type Migration struct {
	Version int
	Name    string
	UpSQL   string
	DownSQL string
}

// MigrateFromFS reads SQL files from an embedded filesystem matching the
// pattern {version}_{name}.up.sql and {version}_{name}.down.sql, sorts them
// by version, and applies any that haven't been run yet. It creates a
// schema_migrations table to track state.
//
// Usage:
//
//	import "embed"
//
//	//go:embed migrations/*.sql
//	var migrationFS embed.FS
//
//	err := db.MigrateFromFS(conn, migrationFS, "migrations")
func MigrateFromFS(db *sql.DB, migrationsFS fs.FS, dir string) error {
	if err := ensureMigrationTable(db); err != nil {
		return fmt.Errorf("ensure migration table: %w", err)
	}

	migrations, err := readMigrations(migrationsFS, dir)
	if err != nil {
		return fmt.Errorf("read migrations: %w", err)
	}

	applied, err := appliedVersions(db)
	if err != nil {
		return fmt.Errorf("list applied: %w", err)
	}

	appliedSet := make(map[int]bool)
	for _, v := range applied {
		appliedSet[v] = true
	}

	tx, err := db.Begin()
	if err != nil {
		return fmt.Errorf("begin tx: %w", err)
	}
	defer tx.Rollback()

	for _, m := range migrations {
		if appliedSet[m.Version] {
			continue
		}
		log.Printf("[db] applying migration %d: %s", m.Version, m.Name)
		if _, err := tx.Exec(m.UpSQL); err != nil {
			return fmt.Errorf("migration %d (%s): %w", m.Version, m.Name, err)
		}
		if _, err := tx.Exec(
			"INSERT INTO schema_migrations (version, name) VALUES ($1, $2)",
			m.Version, m.Name,
		); err != nil {
			return fmt.Errorf("record migration %d: %w", m.Version, err)
		}
	}

	return tx.Commit()
}

// MigrateUp applies all pending migrations (non-FS version for programmatic use).
func MigrateUp(db *sql.DB, migrations []Migration) error {
	if err := ensureMigrationTable(db); err != nil {
		return err
	}

	applied, err := appliedVersions(db)
	if err != nil {
		return err
	}

	appliedSet := make(map[int]bool)
	for _, v := range applied {
		appliedSet[v] = true
	}

	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	for _, m := range migrations {
		if appliedSet[m.Version] {
			continue
		}
		log.Printf("[db] applying migration %d: %s", m.Version, m.Name)
		if _, err := tx.Exec(m.UpSQL); err != nil {
			return fmt.Errorf("migration %d (%s): %w", m.Version, m.Name, err)
		}
		if _, err := tx.Exec(
			"INSERT INTO schema_migrations (version, name) VALUES ($1, $2)",
			m.Version, m.Name,
		); err != nil {
			return fmt.Errorf("record migration %d: %w", m.Version, err)
		}
	}

	return tx.Commit()
}

// ensureMigrationTable creates the schema_migrations tracking table.
func ensureMigrationTable(db *sql.DB) error {
	_, err := db.Exec(`CREATE TABLE IF NOT EXISTS schema_migrations (
		version INTEGER PRIMARY KEY,
		name    TEXT NOT NULL,
		applied_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
	)`)
	return err
}

// appliedVersions returns the list of already-applied migration version numbers.
func appliedVersions(db *sql.DB) ([]int, error) {
	rows, err := db.Query("SELECT version FROM schema_migrations ORDER BY version")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var versions []int
	for rows.Next() {
		var v int
		if err := rows.Scan(&v); err != nil {
			return nil, err
		}
		versions = append(versions, v)
	}
	return versions, rows.Err()
}

var migrationFileRE = regexp.MustCompile(`^(\d+)_(.+)\.(up|down)\.sql$`)

type migrationFile struct {
	version int
	name    string
	direction string // "up" or "down"
}

// readMigrations scans a filesystem directory for migration files and groups
// them by version.
func readMigrations(fsys fs.FS, dir string) ([]Migration, error) {
	entries, err := fs.ReadDir(fsys, dir)
	if err != nil {
		return nil, err
	}

	fileMap := make(map[int]*migrationFile)  // version -> up file
	downMap := make(map[int]*migrationFile)  // version -> down file

	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		matches := migrationFileRE.FindStringSubmatch(entry.Name())
		if matches == nil {
			continue
		}
		mf := &migrationFile{
			version:   atoi(matches[1]),
			name:      matches[2],
			direction: matches[3],
		}
		if mf.direction == "up" {
			fileMap[mf.version] = mf
		} else {
			downMap[mf.version] = mf
		}
	}

	var versions []int
	for v := range fileMap {
		versions = append(versions, v)
	}
	sort.Ints(versions)

	var migrations []Migration
	for _, v := range versions {
		upFile := fileMap[v]
		upBytes, err := fs.ReadFile(fsys, fmt.Sprintf("%s/%d_%s.up.sql", dir, upFile.version, upFile.name))
		if err != nil {
			return nil, fmt.Errorf("read up migration %d: %w", v, err)
		}

		var downSQL string
		if downFile, ok := downMap[v]; ok {
			downBytes, err := fs.ReadFile(fsys, fmt.Sprintf("%s/%d_%s.down.sql", dir, downFile.version, downFile.name))
			if err != nil {
				return nil, fmt.Errorf("read down migration %d: %w", v, err)
			}
			downSQL = string(downBytes)
		}

		migrations = append(migrations, Migration{
			Version: v,
			Name:    upFile.name,
			UpSQL:   string(upBytes),
			DownSQL: downSQL,
		})
	}

	return migrations, nil
}

func atoi(s string) int {
	n := 0
	for _, c := range s {
		if c < '0' || c > '9' {
			break
		}
		n = n*10 + int(c-'0')
	}
	return n
}
