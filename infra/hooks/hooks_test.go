package hooks

import (
	"context"
	"errors"
	"testing"
)

func TestNewService(t *testing.T) {
	svc := NewService()
	if svc == nil {
		t.Fatal("NewService returned nil")
	}
}

func TestRegisterAndRun(t *testing.T) {
	svc := NewService()
	called := false

	svc.Register(EventPreTool, func(ctx context.Context, hookCtx *Context) error {
		called = true
		return nil
	})

	err := svc.Run(context.Background(), &Context{Event: EventPreTool})
	if err != nil {
		t.Fatal(err)
	}
	if !called {
		t.Fatal("handler was not called")
	}
}

func TestRunNoHandlers(t *testing.T) {
	svc := NewService()
	err := svc.Run(context.Background(), &Context{Event: EventPreTool})
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
}

func TestRunHandlerError(t *testing.T) {
	svc := NewService()
	expected := errors.New("hook failed")

	svc.Register(EventPostChat, func(ctx context.Context, hookCtx *Context) error {
		return expected
	})

	err := svc.Run(context.Background(), &Context{Event: EventPostChat})
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestMultipleHandlers(t *testing.T) {
	svc := NewService()
	count := 0

	svc.Register(EventPreTool, func(ctx context.Context, hookCtx *Context) error {
		count++
		return nil
	})
	svc.Register(EventPreTool, func(ctx context.Context, hookCtx *Context) error {
		count++
		return nil
	})

	svc.Run(context.Background(), &Context{Event: EventPreTool})
	if count != 2 {
		t.Fatalf("expected 2 calls, got %d", count)
	}
}

func TestDifferentEventsIndependent(t *testing.T) {
	svc := NewService()
	preToolCalled := false
	postToolCalled := false

	svc.Register(EventPreTool, func(ctx context.Context, hookCtx *Context) error {
		preToolCalled = true
		return nil
	})
	svc.Register(EventPostTool, func(ctx context.Context, hookCtx *Context) error {
		postToolCalled = true
		return nil
	})

	svc.Run(context.Background(), &Context{Event: EventPreTool})
	if !preToolCalled {
		t.Fatal("pre_tool not called")
	}
	if postToolCalled {
		t.Fatal("post_tool should not be called")
	}
}
