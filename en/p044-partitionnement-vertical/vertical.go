// Package vertical implements the P044 Vertical and Functional
// Partitioning pattern from the book The Scaling Edge: the columns read on
// every page and the heavy, rare columns live in two tables, read
// separately.
// Tested companion code: go test -race ./...
package vertical

import "sync"

// Hot: what the list of concerts displays, read thousands of times.
type Hot struct {
	ID, Title, Date string
	SeatsLeft       int
}

// Cold: what only the detail page displays.
type Cold struct {
	Description, Program, Legal string
}

type Store struct {
	mu   sync.RWMutex
	hot  map[string]Hot
	cold map[string]Cold
}

func New() *Store {
	return &Store{hot: map[string]Hot{}, cold: map[string]Cold{}}
}

// Save writes both parts; in a database, in a single transaction.
func (s *Store) Save(h Hot, c Cold) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.hot[h.ID], s.cold[h.ID] = h, c // ① same key, two tables
}

// List only reads the hot part: pages and cache stay small.
func (s *Store) List() []Hot {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]Hot, 0, len(s.hot))
	for _, h := range s.hot {
		out = append(out, h) // ② no heavy column loaded
	}
	return out
}

// Detail assembles both parts, for a single page.
func (s *Store) Detail(id string) (Hot, Cold, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	h, ok := s.hot[id]
	return h, s.cold[id], ok // ③ the join is only used here
}

// Bytes estimates the volume read by a list, with or without the split.
func (s *Store) Bytes() (hotOnly, all int) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	for id, h := range s.hot {
		n := len(h.ID) + len(h.Title) + len(h.Date) + 8
		c := s.cold[id]
		hotOnly += n
		all += n + len(c.Description) + len(c.Program) + len(c.Legal)
	}
	return
}
