// Package replica implements the P032 Event-Carried State Transfer pattern
// from the book The Scaling Edge: each event carries the full state and
// its version; the subscriber keeps its own local copy.
// Tested companion code: go test -race ./...
package replica

import (
	"errors"
	"sync"
)

// EventChanged: the state of the concert after the change, versioned.
type EventChanged struct {
	EventID  string
	Title    string
	StartsAt string
	Capacity int
	Version  int
	Deleted  bool
}

// Replica: ticketing's local copy, read without a network call.
type Replica struct {
	mu   sync.RWMutex
	data map[string]EventChanged
}

func New() *Replica { return &Replica{data: map[string]EventChanged{}} }

// Apply keeps the latest version, whatever the order received.
func (r *Replica) Apply(e EventChanged) bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	cur, ok := r.data[e.EventID]
	if ok && cur.Version >= e.Version {
		return false // ① older or duplicate: ignored
	}
	r.data[e.EventID] = e // ② replace, without asking the producer
	return true
}

var ErrUnknown = errors.New("replica: unknown concert")

// Get reads the local copy; the catalog may be down.
func (r *Replica) Get(id string) (EventChanged, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	e, ok := r.data[id]
	if !ok || e.Deleted { // ③ deletion carried as a state
		return EventChanged{}, ErrUnknown
	}
	return e, nil
}
