// Package idem implements the P030 Idempotent Consumer pattern from the
// book The Scaling Edge: each message carries an ID; the consumer
// remembers the ones it has already applied and ignores duplicates, even
// if they arrive at the same time.
// Tested companion code: go test -race ./...
package idem

import (
	"context"
	"errors"
	"sync"
	"time"
)

type state struct {
	done  bool
	until time.Time // end of the processing lease
}

// Store keeps the IDs processed during Window.
type Store struct {
	Window time.Duration // deduplication window
	Lease  time.Duration // maximum duration of one processing
	mu     sync.Mutex
	seen   map[string]*state
	now    func() time.Time
}

func NewStore(window, lease time.Duration) *Store {
	return &Store{Window: window, Lease: lease,
		seen: map[string]*state{}, now: time.Now}
}

var ErrInProgress = errors.New("idem: already running elsewhere")

// Handle applies effect only once per ID.
// It returns applied=false for an already processed duplicate.
func (s *Store) Handle(ctx context.Context, id string,
	effect func(context.Context) error) (applied bool, err error) {
	s.mu.Lock()
	st, ok := s.seen[id]
	switch {
	case ok && st.done:
		s.mu.Unlock()
		return false, nil // ① duplicate: ack without redoing
	case ok && s.now().Before(st.until):
		s.mu.Unlock()
		return false, ErrInProgress // ② same message, another consumer
	}
	s.seen[id] = &state{until: s.now().Add(s.Lease)} // ③ lease taken
	s.mu.Unlock()

	if err := effect(ctx); err != nil {
		s.mu.Lock()
		delete(s.seen, id) // ④ failure: a retry is allowed
		s.mu.Unlock()
		return false, err
	}
	s.mu.Lock()
	s.seen[id] = &state{done: true, until: s.now().Add(s.Window)}
	s.mu.Unlock()
	return true, nil
}

// Purge forgets the IDs that fell out of the window.
func (s *Store) Purge() {
	s.mu.Lock()
	defer s.mu.Unlock()
	for id, st := range s.seen {
		if st.done && s.now().After(st.until) {
			delete(s.seen, id)
		}
	}
}
