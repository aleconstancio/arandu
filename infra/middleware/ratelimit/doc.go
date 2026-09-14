// Package ratelimit provides rate limiting (sliding window, token bucket) and circuit breaker middleware.
//
// Security Note: The rate limiters key requests by client IP, extracted from
// X-Forwarded-For and X-Real-IP headers. These headers MUST NOT be trusted
// from untrusted sources. Deploy these middlewares behind a reverse proxy
// (e.g., nginx, Caddy, cloud LB) that strips or overwrites these headers.
// Without a trusted proxy, clients can rotate headers to bypass rate limits.
package ratelimit
