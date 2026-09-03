package orchestrate

import (
	"sync"

	"github.com/aleconstancio/arandu/v2/engine/core/agent"
)

type SharedState struct {
	mu          sync.RWMutex
	data        map[string]any
	input       any
	ParentState *agent.PipelineState
}

func NewSharedState(raw any) *SharedState {
	return &SharedState{
		data:  make(map[string]any),
		input: raw,
	}
}

func (s *SharedState) Set(key string, value any) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.data[key] = value
}

func (s *SharedState) Get(key string) (any, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	v, ok := s.data[key]
	return v, ok
}

func (s *SharedState) Keys() []string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	keys := make([]string, 0, len(s.data))
	for k := range s.data {
		keys = append(keys, k)
	}
	return keys
}

func (s *SharedState) Clone() *SharedState {
	s.mu.RLock()
	defer s.mu.RUnlock()
	cp := &SharedState{
		data:  make(map[string]any, len(s.data)),
		input: s.input,
	}
	for k, v := range s.data {
		cp.data[k] = v
	}
	return cp
}

func (s *SharedState) Input() any { return s.input }

func (s *SharedState) SetParentState(ps *agent.PipelineState) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if ps != nil {
		s.ParentState = ps.Clone()
	}
}
