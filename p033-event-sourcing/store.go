package es

import (
	"errors"
	"sync"
)

var ErrConflict = errors.New("es: version périmée, relire et réessayer")

// Store : un flux d'événements par séance, en ajout seul.
type Store struct {
	mu      sync.Mutex
	streams map[string][]Event
}

func NewStore() *Store { return &Store{streams: map[string][]Event{}} }

func (s *Store) Load(id string) []Event {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]Event(nil), s.streams[id]...)
}

// Append n'ajoute que si personne n'a écrit depuis la lecture.
func (s *Store) Append(id string, expected int, evs ...Event) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if len(s.streams[id]) != expected { // ③ concurrence optimiste
		return ErrConflict
	}
	s.streams[id] = append(s.streams[id], evs...) // ④ ajout seul
	return nil
}
