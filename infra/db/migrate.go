package db

import (
	"database/sql"
	"fmt"
	"io/fs"
	"log"
	"path"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
)

// advisoryLockID is a magic number used for PostgreSQL advisory locking during migrations.
const advisoryLockID = 981273645

func tryLock(db *sql.DB) (bool, error) {
	var locked bool
	err := db.QueryRow(fmt.Sprintf("SELECT pg_try_advisory_lock(%d)", advisoryLockID)).Scan(&locked)
	if err != nil {
		return false, err
	}
	return locked, nil
}

func unlock(db *sql.DB) error {
	_, err := db.Exec(fmt.Sprintf("SELECT pg_advisory_unlock(%d)", advisoryLockID))
	return err
}

func guardMigrations(db *sql.DB) (func(), error) {
	driver := fmt.Sprintf("%T", db.Driver())
	driverLower := strings.ToLower(driver)
	if !strings.Contains(driverLower, "pq") && !strings.Contains(driverLower, "pgx") && !strings.Contains(driverLower, "postgres") {
		return func() {}, nil
	}
	locked, err := tryLock(db)
	if err != nil {
		return func() {}, err
	}
	if !locked {
		return func() {}, fmt.Errorf("another migration process is running")
	}
	return func() { unlock(db) }, nil
}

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

	unlockFn, err := guardMigrations(db)
	if err != nil {
		return err
	}
	defer unlockFn()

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
		now := time.Now().UTC().Format(time.RFC3339)
		if _, err := tx.Exec(
			"INSERT INTO schema_migrations (version, name, applied_at) VALUES ($1, $2, $3)",
			m.Version, m.Name, now,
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

	unlockFn, err := guardMigrations(db)
	if err != nil {
		return err
	}
	defer unlockFn()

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
		now := time.Now().UTC().Format(time.RFC3339)
		if _, err := tx.Exec(
			"INSERT INTO schema_migrations (version, name, applied_at) VALUES ($1, $2, $3)",
			m.Version, m.Name, now,
		); err != nil {
			return fmt.Errorf("record migration %d: %w", m.Version, err)
		}
	}

	return tx.Commit()
}

// ensureMigrationTable creates the schema_migrations tracking table.
// Uses SQL types compatible with both SQLite and Postgres.
func ensureMigrationTable(db *sql.DB) error {
	_, err := db.Exec(`CREATE TABLE IF NOT EXISTS schema_migrations (
		version INTEGER PRIMARY KEY,
		name    TEXT NOT NULL,
		applied_at TEXT NOT NULL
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

func MigrateDown(db *sql.DB, migrations []Migration, steps int) error {
	if err := ensureMigrationTable(db); err != nil {
		return err
	}

	unlockFn, err := guardMigrations(db)
	if err != nil {
		return err
	}
	defer unlockFn()

	applied, err := appliedVersions(db)
	if err != nil {
		return err
	}

	byVersion := make(map[int]Migration)
	for _, m := range migrations {
		byVersion[m.Version] = m
	}

	start := 0
	if steps > 0 && steps < len(applied) {
		start = len(applied) - steps
	}
	toRollback := applied[start:]
	sort.Sort(sort.Reverse(sort.IntSlice(toRollback)))

	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	for _, v := range toRollback {
		m, ok := byVersion[v]
		if !ok {
			continue
		}
		log.Printf("[db] rolling back migration %d: %s", m.Version, m.Name)
		if m.DownSQL != "" {
			if _, err := tx.Exec(m.DownSQL); err != nil {
				return fmt.Errorf("rollback migration %d: %w", v, err)
			}
		}
		if _, err := tx.Exec("DELETE FROM schema_migrations WHERE version = $1", v); err != nil {
			return fmt.Errorf("remove migration %d: %w", v, err)
		}
	}

	return tx.Commit()
}

var migrationFileRE = regexp.MustCompile(`^(\d+)_(.+)\.(up|down)\.sql$`)

type migrationFile struct {
	version   int
	name      string
	direction string // "up" or "down"
	entryName string // original filename, preserves zero-padding
}

// readMigrations scans a filesystem directory for migration files and groups
// them by version.
func readMigrations(fsys fs.FS, dir string) ([]Migration, error) {
	entries, err := fs.ReadDir(fsys, dir)
	if err != nil {
		return nil, err
	}

	fileMap := make(map[int]*migrationFile) // version -> up file
	downMap := make(map[int]*migrationFile) // version -> down file

	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		matches := migrationFileRE.FindStringSubmatch(entry.Name())
		if matches == nil {
			continue
		}
		v, err := strconv.Atoi(matches[1])
		if err != nil {
			return nil, fmt.Errorf("parse version from %q: %w", matches[1], err)
		}
		mf := &migrationFile{
			version:   v,
			name:      matches[2],
			direction: matches[3],
			entryName: entry.Name(),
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
		upBytes, err := fs.ReadFile(fsys, path.Join(dir, upFile.entryName))
		if err != nil {
			return nil, fmt.Errorf("read up migration %d: %w", v, err)
		}

		var downSQL string
		if downFile, ok := downMap[v]; ok {
			downBytes, err := fs.ReadFile(fsys, path.Join(dir, downFile.entryName))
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
