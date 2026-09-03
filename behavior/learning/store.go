package learning

import (
	"context"
	"sync"

	"github.com/aleconstancio/arandu/v2/behavior/identity"
	"github.com/aleconstancio/arandu/v2/behavior/persona"
)

// InMemoryStanceStore implements StanceEventStore with in-memory storage.
type InMemoryStanceStore struct {
	mu     sync.RWMutex
	events []identity.StanceEvent
	nextID int64
}

// NewInMemoryStanceStore creates a new InMemoryStanceStore.
func NewInMemoryStanceStore() *InMemoryStanceStore {
	return &InMemoryStanceStore{}
}

// Append adds a stance event to the store.
func (s *InMemoryStanceStore) Append(_ context.Context, event identity.StanceEvent) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.nextID++
	event.ID = s.nextID
	s.events = append(s.events, event)
	return nil
}

// Events returns all stored events (for testing/debugging).
func (s *InMemoryStanceStore) Events() []identity.StanceEvent {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]identity.StanceEvent, len(s.events))
	copy(out, s.events)
	return out
}

// InMemoryPersonaStore implements PersonaMemoryStore with in-memory storage.
type InMemoryPersonaStore struct {
	mu       sync.RWMutex
	memories map[string]persona.AdaptivePersonaMemory
}

// NewInMemoryPersonaStore creates a new InMemoryPersonaStore.
func NewInMemoryPersonaStore() *InMemoryPersonaStore {
	return &InMemoryPersonaStore{
		memories: make(map[string]persona.AdaptivePersonaMemory),
	}
}

func personaKey(mem persona.AdaptivePersonaMemory) string {
	return mem.ChannelID + ":" + mem.IdentityID + ":" + mem.PersonaID
}

// Update upserts adaptive persona memory.
func (s *InMemoryPersonaStore) Update(_ context.Context, mem persona.AdaptivePersonaMemory) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.memories[personaKey(mem)] = mem
	return nil
}

// Get returns the adaptive persona memory for the given composite key.
func (s *InMemoryPersonaStore) Get(channelID, identityID, personaID string) (persona.AdaptivePersonaMemory, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	key := personaKey(persona.AdaptivePersonaMemory{
		ChannelID:  channelID,
		IdentityID: identityID,
		PersonaID:  personaID,
	})
	m, ok := s.memories[key]
	return m, ok
}

// Ensure interfaces are satisfied.
var (
	_ StanceEventStore   = (*InMemoryStanceStore)(nil)
	_ PersonaMemoryStore = (*InMemoryPersonaStore)(nil)
)
