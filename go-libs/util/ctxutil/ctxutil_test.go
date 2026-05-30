package ctxutil

import (
	"context"
	"testing"
)

func TestWithValueAndGet(t *testing.T) {
	t.Run("stores and retrieves value", func(t *testing.T) {
		ctx := context.Background()
		ctx = WithValue(ctx, "name", "thoth")
		val, ok := GetValue[string](ctx, "name")
		if !ok {
			t.Fatal("GetValue() returned false")
		}
		if val != "thoth" {
			t.Errorf("GetValue() = %q, want %q", val, "thoth")
		}
	})

	t.Run("returns false for missing key", func(t *testing.T) {
		ctx := context.Background()
		_, ok := GetValue[string](ctx, "missing")
		if ok {
			t.Fatal("GetValue() returned true for missing key")
		}
	})

	t.Run("stores different types", func(t *testing.T) {
		ctx := context.Background()
		ctx = WithValue(ctx, "count", 42)
		ctx = WithValue(ctx, "flag", true)

		count, _ := GetValue[int](ctx, "count")
		if count != 42 {
			t.Errorf("count = %d, want 42", count)
		}

		flag, _ := GetValue[bool](ctx, "flag")
		if !flag {
			t.Errorf("flag = false, want true")
		}
	})

	t.Run("overwrites existing value", func(t *testing.T) {
		ctx := context.Background()
		ctx = WithValue(ctx, "key", "first")
		ctx = WithValue(ctx, "key", "second")
		val, _ := GetValue[string](ctx, "key")
		if val != "second" {
			t.Errorf("value = %q, want %q", val, "second")
		}
	})
}
