# pagination — HTTP Query Pagination

Package `pagination` (github.com/aleconstancio/thoth/go-libs/util/pagination)
parses `limit` and `offset` query parameters from HTTP requests with sensible
defaults and clamping.

## Key Types

- `Parse(r, defaultLimit, maxLimit)` — returns clamped `(limit, offset)` from query params

## Package Path

```
github.com/aleconstancio/thoth/go-libs/util/pagination
```
