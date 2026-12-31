package es

import (
	"errors"
	"sync"
)

var ErrConflict = errors.New("es: stale version, reread and retry")

// Store: one stream of events per show, append-only.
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

// Append only appends if nobody wrote since the read.
func (s *Store) Append(id string, expected int, evs ...Event) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if len(s.streams[id]) != expected { // ③ optimistic concurrency
		return ErrConflict
	}
	s.streams[id] = append(s.streams[id], evs...) // ④ append only
	return nil
}
