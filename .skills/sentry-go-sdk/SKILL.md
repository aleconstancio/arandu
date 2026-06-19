---
name: sentry-go-sdk
description: Full Sentry SDK setup for Go. Use when asked to "add Sentry to Go", "install sentry-go", "setup Sentry in Go", or configure error monitoring, tracing, logging, metrics, or crons for Go applications. Supports net/http, Gin, Echo, Fiber, FastHTTP, Iris, Negroni, and gRPC.
license: Apache-2.0
compatibility: opencode
---

# Sentry Go SDK

Opinionated wizard that scans your Go project and guides you through complete Sentry setup.

## Invoke This Skill When

- User asks to "add Sentry to Go" or "setup Sentry" in a Go app
- User wants error monitoring, tracing, logging, metrics, or crons in Go
- User mentions `sentry-go`, `github.com/getsentry/sentry-go`, or Go Sentry SDK
- User wants to monitor panics, HTTP handlers, or scheduled jobs in Go

## Phase 1: Detect

Run these commands to understand the project before making any recommendations:

```bash
# Check existing Sentry dependency
grep -i sentry go.mod 2>/dev/null

# Detect web framework
grep -E "gin-gonic/gin|labstack/echo|gofiber/fiber|valyala/fasthttp|kataras/iris|urfave/negroni" go.mod 2>/dev/null

# Detect gRPC
grep "google.golang.org/grpc" go.mod 2>/dev/null
```

## Phase 2: Recommend

Present a concrete recommendation based on what you found.

**Recommended (core coverage):**
- Error Monitoring — always; captures panics and unhandled errors
- Tracing — if HTTP handlers, gRPC, or DB calls are detected

**Optional:**
- Metrics — custom counters and gauges for business KPIs
- Crons — detect silent failures in scheduled jobs

## Phase 3: Guide

### Install

```bash
go get github.com/getsentry/sentry-go
# Framework sub-package:
go get github.com/getsentry/sentry-go/gin      # Gin
go get github.com/getsentry/sentry-go/echo     # Echo
go get github.com/getsentry/sentry-go/fiber    # Fiber
```

### Quick Start

```go
import (
    "github.com/getsentry/sentry-go"
)

err := sentry.Init(sentry.ClientOptions{
    Dsn:              os.Getenv("SENTRY_DSN"),
    Environment:      os.Getenv("SENTRY_ENVIRONMENT"),
    EnableTracing:    true,
    TracesSampleRate: 1.0,
})
if err != nil {
    log.Fatalf("sentry.Init: %s", err)
}
defer sentry.Flush(2 * time.Second)
```

## Verification

```go
sentry.CaptureMessage("Sentry Go SDK test")
```
