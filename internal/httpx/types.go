package httpx

import "errors"

// ErrRateLimited and related constants.
var (
	ErrRateLimited         = errors.New("rate limited")
	ErrAuthFailed          = errors.New("authentication failed")
	ErrProviderUnavailable = errors.New("provider unavailable")
)
