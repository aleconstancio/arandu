package errors

import (
	"errors"
	"testing"
)

func TestError_Error(t *testing.T) {
	tests := []struct {
		name     string
		op       Op
		msg      string
		err      error
		expected string
	}{
		{
			name:     "error with wrapped error",
			op:       "TestOp",
			msg:      "something failed",
			err:      errors.New("underlying error"),
			expected: "TestOp: something failed: underlying error",
		},
		{
			name:     "error without wrapped error",
			op:       "TestOp",
			msg:      "something failed",
			err:      nil,
			expected: "TestOp: something failed",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			e := E(tt.op, tt.msg, tt.err)
			if got := e.Error(); got != tt.expected {
				t.Errorf("Error() = %q, want %q", got, tt.expected)
			}
		})
	}
}

func TestError_Unwrap(t *testing.T) {
	underlying := errors.New("underlying")
	e := E("Op", "msg", underlying)

	if got := e.Unwrap(); got != underlying {
		t.Errorf("Unwrap() = %v, want %v", got, underlying)
	}
}

func TestError_Is(t *testing.T) {
	e1 := E("Op1", "msg1", nil)
	e2 := E("Op1", "msg2", nil)
	e3 := E("Op2", "msg1", nil)

	if !errors.Is(e1, e2) {
		t.Error("errors.Is(e1, e2) = false, want true (same Op)")
	}

	if errors.Is(e1, e3) {
		t.Error("errors.Is(e1, e3) = true, want false (different Op)")
	}

	// Non-Error target
	if errors.Is(e1, errors.New("other")) {
		t.Error("errors.Is(e1, non-Error) = true, want false")
	}
}

func TestE(t *testing.T) {
	underlying := errors.New("root")
	e := E("MyOp", "message", underlying)

	if e.Op != "MyOp" {
		t.Errorf("Op = %v, want MyOp", e.Op)
	}
	if e.Msg != "message" {
		t.Errorf("Msg = %v, want message", e.Msg)
	}
	if e.Err != underlying {
		t.Errorf("Err = %v, want %v", e.Err, underlying)
	}
}
