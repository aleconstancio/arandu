package sentry

import (
	"context"
	"log/slog"
	"os"
	"time"

	"github.com/getsentry/sentry-go"
)

type Config struct {
	DSN              string
	Environment      string
	ServiceName      string
	Debug            bool
	TracesSampleRate float64
}

func Init(cfg Config) error {
	if cfg.DSN == "" {
		return nil
	}
	tracesSampleRate := cfg.TracesSampleRate
	if tracesSampleRate == 0 {
		tracesSampleRate = 0.1
	}
	opts := sentry.ClientOptions{
		Dsn:              cfg.DSN,
		Environment:      cfg.Environment,
		ServerName:       cfg.ServiceName,
		Debug:            cfg.Debug,
		TracesSampleRate: tracesSampleRate,
	}
	if release := os.Getenv("RAILWAY_DEPLOY_ID"); release != "" {
		opts.Release = release
	}
	return sentry.Init(opts)
}

func Flush() {
	sentry.Flush(5 * time.Second)
}

type SlogErrorHandler struct {
	inner slog.Handler
}

func NewSlogErrorHandler(inner slog.Handler) *SlogErrorHandler {
	return &SlogErrorHandler{inner: inner}
}

func (h *SlogErrorHandler) Enabled(ctx context.Context, level slog.Level) bool {
	return h.inner.Enabled(ctx, level)
}

func (h *SlogErrorHandler) Handle(ctx context.Context, r slog.Record) error {
	if r.Level >= slog.LevelError {
		sentry.WithScope(func(scope *sentry.Scope) {
			scope.SetLevel(sentry.LevelError)
			sentry.CaptureMessage(r.Message)
		})
	}
	return h.inner.Handle(ctx, r)
}

func (h *SlogErrorHandler) WithAttrs(attrs []slog.Attr) slog.Handler {
	return &SlogErrorHandler{inner: h.inner.WithAttrs(attrs)}
}

func (h *SlogErrorHandler) WithGroup(name string) slog.Handler {
	return &SlogErrorHandler{inner: h.inner.WithGroup(name)}
}

// Recover captures panics and reports them to Sentry, then lets the
// process continue. Intended for use in HTTP middleware where the
// connection may already be partially written.
func Recover(ctx context.Context) {
	if err := recover(); err != nil {
		sentry.CurrentHub().RecoverWithContext(ctx, err)
		sentry.Flush(5 * time.Second)
	}
}
