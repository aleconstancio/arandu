// Package logging provides structured logging utilities for services.
package logging

import (
	"log/slog"
	"os"
)

// Component returns a logger with a "component" attribute set to the given name.
// This is a convenience wrapper around slog.Default().With("component", name).
func Component(name string) *slog.Logger {
	return slog.Default().With("component", name)
}

// Set configures the global log level. Pass slog.LevelDebug for verbose output,
// slog.LevelInfo for normal operation, or slog.LevelWarn for quiet mode.
func Set(level slog.Level) {
	handler := slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: level})
	slog.SetDefault(slog.New(handler))
}
