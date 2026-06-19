package errors_test

import (
	"errors"
	"testing"

	thothErrors "github.com/aleconstancio/thoth/go-libs/util/errors"
)

func TestError_Error(t *testing.T) {
	err := thothErrors.E("test.Op", "something went wrong", nil)
	if err.Error() != "test.Op: something went wrong" {
		t.Fatalf("unexpected error: %s", err.Error())
	}
}

func TestError_WithCause(t *testing.T) {
	cause := errors.New("root cause")
	err := thothErrors.E("test.Op", "wrapped", cause)
	if !errors.Is(err, cause) {
		t.Fatal("should unwrap to cause")
	}
}

func TestError_Is(t *testing.T) {
	err1 := thothErrors.E("myop", "msg", nil)
	err2 := thothErrors.E("myop", "other msg", nil)
	if !errors.Is(err1, err2) {
		t.Fatal("should match on Op")
	}
}

func TestError_Is_DifferentOp(t *testing.T) {
	err1 := thothErrors.E("op1", "msg", nil)
	err2 := thothErrors.E("op2", "msg", nil)
	if errors.Is(err1, err2) {
		t.Fatal("should not match different Op")
	}
}
