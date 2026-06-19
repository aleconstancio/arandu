package compliance

import "context"

type tokenMapKey struct{}

// ContextWithTokenMap attaches a TokenMap to a context.
func ContextWithTokenMap(ctx context.Context, tm *TokenMap) context.Context {
	return context.WithValue(ctx, tokenMapKey{}, tm)
}

// TokenMapFromContext extracts the TokenMap from a context.
func TokenMapFromContext(ctx context.Context) (*TokenMap, bool) {
	tm, ok := ctx.Value(tokenMapKey{}).(*TokenMap)
	return tm, ok
}
