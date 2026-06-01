package shared

import "errors"

var (
	ErrRateLimited         = errors.New("rate limited")
	ErrAuthFailed          = errors.New("authentication failed")
	ErrProviderUnavailable = errors.New("provider unavailable")
)
