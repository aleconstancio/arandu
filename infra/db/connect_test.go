package db

import (
	"testing"
	"time"
)

func TestDefaultConfig(t *testing.T) {
	cfg := defaultConfig()
	if cfg.driver != "postgres" {
		t.Errorf("driver = %q, want %q", cfg.driver, "postgres")
	}
	if cfg.maxOpenConns != 25 {
		t.Errorf("maxOpenConns = %d, want 25", cfg.maxOpenConns)
	}
	if cfg.retryAttempts != 10 {
		t.Errorf("retryAttempts = %d, want 10", cfg.retryAttempts)
	}
}

func TestWithDriver(t *testing.T) {
	cfg := defaultConfig()
	WithDriver("sqlite3")(&cfg)
	if cfg.driver != "sqlite3" {
		t.Errorf("driver = %q, want %q", cfg.driver, "sqlite3")
	}
}

func TestWithPool(t *testing.T) {
	cfg := defaultConfig()
	WithPool(50, 10)(&cfg)
	if cfg.maxOpenConns != 50 {
		t.Errorf("maxOpenConns = %d, want 50", cfg.maxOpenConns)
	}
	if cfg.maxIdleConns != 10 {
		t.Errorf("maxIdleConns = %d, want 10", cfg.maxIdleConns)
	}
}

func TestWithConnLifetime(t *testing.T) {
	cfg := defaultConfig()
	WithConnLifetime(10*time.Minute, 5*time.Minute)(&cfg)
	if cfg.connMaxLifetime != 10*time.Minute {
		t.Errorf("connMaxLifetime = %v, want 10m", cfg.connMaxLifetime)
	}
	if cfg.connMaxIdleTime != 5*time.Minute {
		t.Errorf("connMaxIdleTime = %v, want 5m", cfg.connMaxIdleTime)
	}
}

func TestWithRetry(t *testing.T) {
	cfg := defaultConfig()
	WithRetry(3, time.Second)(&cfg)
	if cfg.retryAttempts != 3 {
		t.Errorf("retryAttempts = %d, want 3", cfg.retryAttempts)
	}
	if cfg.retryDelay != time.Second {
		t.Errorf("retryDelay = %v, want 1s", cfg.retryDelay)
	}
}

func TestConnectFailsWithBadDSN(t *testing.T) {
	_, err := Connect("bad://invalid", WithRetry(1, time.Millisecond))
	if err == nil {
		t.Fatal("expected error connecting to bad DSN")
	}
}
