package ctxutil

import "context"

type contextKey string

func (k contextKey) String() string { return "ctxutil." + string(k) }

func WithValue[T any](ctx context.Context, key string, val T) context.Context {
	return context.WithValue(ctx, contextKey(key), val)
}

func GetValue[T any](ctx context.Context, key string) (T, bool) {
	v, ok := ctx.Value(contextKey(key)).(T)
	return v, ok
}
