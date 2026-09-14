package db

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"time"
)

// ConnectOption configures the database connection.
type ConnectOption func(*connectConfig)

type connectConfig struct {
	driver          string
	maxOpenConns    int
	maxIdleConns    int
	connMaxLifetime time.Duration
	connMaxIdleTime time.Duration
	retryAttempts   int
	retryDelay      time.Duration
}

// WithDriver sets the database driver name. Default is "postgres".
func WithDriver(name string) ConnectOption {
	return func(c *connectConfig) { c.driver = name }
}

// WithPool configures connection pool limits.
func WithPool(maxOpen, maxIdle int) ConnectOption {
	return func(c *connectConfig) {
		c.maxOpenConns = maxOpen
		c.maxIdleConns = maxIdle
	}
}

// WithConnLifetime sets the maximum lifetime for a connection.
func WithConnLifetime(lifetime, idleTime time.Duration) ConnectOption {
	return func(c *connectConfig) {
		c.connMaxLifetime = lifetime
		c.connMaxIdleTime = idleTime
	}
}

// WithRetry configures connection retry behavior.
func WithRetry(attempts int, delay time.Duration) ConnectOption {
	return func(c *connectConfig) {
		c.retryAttempts = attempts
		c.retryDelay = delay
	}
}

func defaultConfig() connectConfig {
	return connectConfig{
		driver:          "pgx",
		maxOpenConns:    25,
		maxIdleConns:    5,
		connMaxLifetime: 5 * time.Minute,
		connMaxIdleTime: 3 * time.Minute,
		retryAttempts:   10,
		retryDelay:      3 * time.Second,
	}
}

// Connect opens a database connection pool with retry logic and configurable
// pool settings. By default it uses the "postgres" driver; pass WithDriver to
// use a different one (e.g. "sqlite3"). The DSN is read from the caller.
//
// Usage:
//
//	import "github.com/urupedev/arandu/v2/infra/db"
//
//	conn, err := db.Connect("postgres://localhost:5432/mydb")
//	if err != nil { ... }
//	defer conn.Close()
//
//	// With options:
//	conn, err := db.Connect(dsn, db.WithPool(50, 10), db.WithRetry(3, time.Second))
func Connect(dsn string, opts ...ConnectOption) (*sql.DB, error) {
	cfg := defaultConfig()
	for _, opt := range opts {
		opt(&cfg)
	}

	var db *sql.DB
	var err error

	for i := 0; i < cfg.retryAttempts; i++ {
		db, err = sql.Open(cfg.driver, dsn)
		if err == nil {
			err = db.Ping()
			if err == nil {
				break
			}
		}
		if i < cfg.retryAttempts-1 {
			log.Printf("[db] attempt %d/%d failed: %v, retrying in %s", i+1, cfg.retryAttempts, err, cfg.retryDelay)
			time.Sleep(cfg.retryDelay)
		}
	}

	if err != nil {
		if db != nil {
			db.Close()
		}
		return nil, fmt.Errorf("could not connect after %d attempts: %w", cfg.retryAttempts, err)
	}

	db.SetMaxOpenConns(cfg.maxOpenConns)
	db.SetMaxIdleConns(cfg.maxIdleConns)
	db.SetConnMaxLifetime(cfg.connMaxLifetime)
	db.SetConnMaxIdleTime(cfg.connMaxIdleTime)

	return db, nil
}

func Health(db *sql.DB) error {
	return db.Ping()
}

func HealthContext(ctx context.Context, db *sql.DB) error {
	return db.PingContext(ctx)
}

func Close(db *sql.DB) error {
	return db.Close()
}
