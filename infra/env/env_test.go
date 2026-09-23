package env

import (
	"os"
	"testing"
	"time"
)

func TestString(t *testing.T) {
	os.Setenv("TEST_STRING", "hello")
	defer os.Unsetenv("TEST_STRING")

	if got := String("TEST_STRING", "fallback"); got != "hello" {
		t.Errorf("String() = %q, want %q", got, "hello")
	}
	if got := String("TEST_STRING_MISSING", "fallback"); got != "fallback" {
		t.Errorf("String() = %q, want %q", got, "fallback")
	}
}

func TestInt(t *testing.T) {
	os.Setenv("TEST_INT", "42")
	defer os.Unsetenv("TEST_INT")

	if got := Int("TEST_INT", 0); got != 42 {
		t.Errorf("Int() = %d, want 42", got)
	}
	if got := Int("TEST_INT_MISSING", 10); got != 10 {
		t.Errorf("Int() = %d, want 10", got)
	}
	os.Setenv("TEST_INT", "notanumber")
	if got := Int("TEST_INT", 5); got != 5 {
		t.Errorf("Int() = %d, want 5 (invalid parse)", got)
	}
	os.Unsetenv("TEST_INT")
}

func TestBool(t *testing.T) {
	os.Setenv("TEST_BOOL", "true")
	defer os.Unsetenv("TEST_BOOL")

	if got := Bool("TEST_BOOL", false); got != true {
		t.Errorf("Bool() = %v, want true", got)
	}
	if got := Bool("TEST_BOOL_MISSING", true); got != true {
		t.Errorf("Bool() = %v, want true (fallback)", got)
	}
}

func TestFloat(t *testing.T) {
	os.Setenv("TEST_FLOAT", "3.14")
	defer os.Unsetenv("TEST_FLOAT")

	if got := Float("TEST_FLOAT", 0); got != 3.14 {
		t.Errorf("Float() = %f, want 3.14", got)
	}
	if got := Float("TEST_FLOAT_MISSING", 1.0); got != 1.0 {
		t.Errorf("Float() = %f, want 1.0", got)
	}
}

func TestDuration(t *testing.T) {
	os.Setenv("TEST_DURATION", "5s")
	defer os.Unsetenv("TEST_DURATION")

	if got := Duration("TEST_DURATION", 0); got != 5*time.Second {
		t.Errorf("Duration() = %v, want 5s", got)
	}
	if got := Duration("TEST_DURATION_MISSING", time.Minute); got != time.Minute {
		t.Errorf("Duration() = %v, want 1m", got)
	}
}

func TestList(t *testing.T) {
	os.Setenv("TEST_LIST", "a, b, ,c")
	defer os.Unsetenv("TEST_LIST")

	got := List("TEST_LIST", ",")
	want := []string{"a", "b", "c"}
	if len(got) != len(want) {
		t.Fatalf("List() = %v, want %v", got, want)
	}
	for i := range got {
		if got[i] != want[i] {
			t.Errorf("List()[%d] = %q, want %q", i, got[i], want[i])
		}
	}

	if got := List("TEST_LIST_MISSING", ","); got != nil {
		t.Errorf("List() = %v, want nil", got)
	}
}

func TestRequire(t *testing.T) {
	os.Setenv("TEST_REQUIRED", "value")
	defer os.Unsetenv("TEST_REQUIRED")

	if got, err := Require("TEST_REQUIRED", "hint"); err != nil || got != "value" {
		t.Errorf("Require() = %q, %v, want %q, nil", got, err, "value")
	}

	if got, err := Require("TEST_REQUIRED_MISSING", "postgres://localhost/db"); err == nil {
		t.Errorf("Require() = %q, nil, want error", got)
	}
}

func TestMustRequire(t *testing.T) {
	os.Setenv("TEST_MUST_REQUIRED", "value")
	defer os.Unsetenv("TEST_MUST_REQUIRED")

	if got := MustRequire("TEST_MUST_REQUIRED", "hint"); got != "value" {
		t.Errorf("MustRequire() = %q, want %q", got, "value")
	}

	defer func() {
		if r := recover(); r == nil {
			t.Error("MustRequire() should panic for missing key")
		}
	}()
	MustRequire("TEST_MUST_REQUIRED_MISSING", "postgres://localhost/db")
}
