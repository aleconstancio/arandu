package orchestrate

import "testing"

func TestSharedStateSetGet(t *testing.T) {
	s := NewSharedState("hello")
	s.Set("key", "value")
	v, ok := s.Get("key")
	if !ok || v != "value" {
		t.Errorf("expected 'value', got %v", v)
	}
}

func TestSharedStateClone(t *testing.T) {
	s := NewSharedState("hello")
	s.Set("key", "value")
	clone := s.Clone()
	clone.Set("key", "modified")
	v, _ := s.Get("key")
	if v != "value" {
		t.Error("clone modified original")
	}
}

func TestSharedStateInput(t *testing.T) {
	s := NewSharedState("test input")
	if s.Input() != "test input" {
		t.Error("wrong input")
	}
}
