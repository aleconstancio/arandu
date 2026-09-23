// Package env provides typed environment variable access with fallback defaults.
package env

import (
	"fmt"
	"log/slog"
	"os"
	"strconv"
	"strings"
	"time"
)

// String returns the value of the environment variable keyed by key,
// or fallback if it is empty or not set.
func String(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

// Int returns the integer value of the environment variable keyed by key,
// or fallback if parsing fails or the variable is not set.
func Int(key string, fallback int) int {
	v := os.Getenv(key)
	if v == "" {
		return fallback
	}
	i, err := strconv.Atoi(v)
	if err != nil {
		slog.Warn("env: invalid value, using fallback", "key", key, "value", v, "error", err, "fallback", fallback)
		return fallback
	}
	return i
}

// Bool returns the boolean value of the environment variable keyed by key,
// or fallback if parsing fails or the variable is not set.
func Bool(key string, fallback bool) bool {
	v := os.Getenv(key)
	if v == "" {
		return fallback
	}
	b, err := strconv.ParseBool(v)
	if err != nil {
		slog.Warn("env: invalid value, using fallback", "key", key, "value", v, "error", err, "fallback", fallback)
		return fallback
	}
	return b
}

// Float returns the float64 value of the environment variable keyed by key,
// or fallback if parsing fails or the variable is not set.
func Float(key string, fallback float64) float64 {
	v := os.Getenv(key)
	if v == "" {
		return fallback
	}
	f, err := strconv.ParseFloat(v, 64)
	if err != nil {
		slog.Warn("env: invalid value, using fallback", "key", key, "value", v, "error", err, "fallback", fallback)
		return fallback
	}
	return f
}

// Duration returns the time.Duration value of the environment variable keyed by key,
// or fallback if parsing fails or the variable is not set.
func Duration(key string, fallback time.Duration) time.Duration {
	v := os.Getenv(key)
	if v == "" {
		return fallback
	}
	d, err := time.ParseDuration(v)
	if err != nil {
		slog.Warn("env: invalid value, using fallback", "key", key, "value", v, "error", err, "fallback", fallback)
		return fallback
	}
	return d
}

// List splits the value of the environment variable keyed by key using the
// given separator, trims whitespace from each element, and returns non-empty
// results. Returns nil if the variable is not set.
func List(key, separator string) []string {
	raw := os.Getenv(key)
	if raw == "" {
		return nil
	}
	var result []string
	for _, item := range strings.Split(raw, separator) {
		trimmed := strings.TrimSpace(item)
		if trimmed != "" {
			result = append(result, trimmed)
		}
	}
	return result
}

// Require returns the value of the environment variable keyed by key,
// or an error if the variable is empty or not set.
func Require(key, hint string) (string, error) {
	if v := os.Getenv(key); v != "" && v != key {
		return v, nil
	}
	return "", fmt.Errorf("%s must be set (e.g., %s)", key, hint)
}

// MustRequire returns the value of the environment variable keyed by key.
// It panics with a descriptive message if the variable is empty or not set.
// Use this only for startup-only configuration where proceeding without
// the value is impossible.
func MustRequire(key, hint string) string {
	v, err := Require(key, hint)
	if err != nil {
		panic("FATAL: " + err.Error())
	}
	return v
}
