// Package es implements the P033 Event Sourcing pattern from the book The
// Scaling Edge: the remaining capacity of a show is not a row that gets
// modified, it is the sum of the events that happened to it.
// Tested companion code: go test -race ./...
package es

import (
	"errors"
	"fmt"
	"time"
)

// Event: a past, immutable fact.
type Event struct {
	Kind  string // "opened", "reserved", "cancelled"
	Seats int
	Ref   string // order concerned
	At    time.Time
}

// Show: the derived state, never stored as such.
type Show struct {
	Capacity int
	Reserved int
	Version  int // number of events applied
}

// Apply moves the state forward by one event, with no business rule.
func (s Show) Apply(e Event) Show {
	switch e.Kind {
	case "opened":
		s.Capacity = e.Seats
	case "reserved":
		s.Reserved += e.Seats
	case "cancelled":
		s.Reserved -= e.Seats
	}
	s.Version++
	return s
}

// Fold replays a history; with until, the state at a past date.
func Fold(events []Event, until time.Time) Show {
	var s Show
	for _, e := range events {
		if !until.IsZero() && e.At.After(until) {
			break // ① time travel: stop at the date
		}
		s = s.Apply(e)
	}
	return s
}

var ErrSoldOut = errors.New("es: not enough seats")

// Reserve decides: reads state, checks the rule, returns an event.
func Reserve(s Show, seats int, ref string,
	now time.Time) (Event, error) {
	if left := s.Capacity - s.Reserved; seats > left { // ② business rule
		return Event{}, fmt.Errorf("%w: %d requested, %d free",
			ErrSoldOut, seats, left)
	}
	return Event{Kind: "reserved", Seats: seats, Ref: ref, At: now}, nil
}
