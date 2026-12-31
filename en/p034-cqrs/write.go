// Package cqrs implements the P034 CQRS pattern from the book The Scaling Edge.
// Tested companion code: go test -race ./...
package cqrs

import (
	"errors"
	"fmt"
	"sync"
)

var (
	ErrSoldOut = errors.New("cqrs: not enough seats left")
	ErrInvalid = errors.New("cqrs: invalid command")
)

// Event is a fact published by the write side. It carries the state
// useful for reading (P032), and its version never skips a value.
type Event struct {
	Stream    string // event and category: "tour-2027/floor"
	Version   int64  // position in the category's stream
	Remaining int    // seats left after the fact
}

type category struct {
	capacity, reserved int
	version            int64
}

// WriteModel holds the authoritative state and its outbox (P035).
type WriteModel struct {
	mu         sync.Mutex
	categories map[string]*category
	outbox     []Event
}

func NewWriteModel() *WriteModel {
	return &WriteModel{categories: map[string]*category{}}
}

// OpenCategory puts a category on sale and publishes its first state.
func (w *WriteModel) OpenCategory(stream string, capacity int) error {
	w.mu.Lock()
	defer w.mu.Unlock()
	if _, ok := w.categories[stream]; ok || capacity <= 0 {
		return ErrInvalid
	}
	w.categories[stream] = &category{capacity: capacity, version: 1}
	w.outbox = append(w.outbox, Event{stream, 1, capacity})
	return nil
}

// ReserveSeats is the command: it protects the invariant, then records
// the state and the event in the same transaction.
func (w *WriteModel) ReserveSeats(stream string, qty int) (int64, error) {
	w.mu.Lock() // ① stands in for a transaction: state and event together
	defer w.mu.Unlock()
	c, ok := w.categories[stream]
	if !ok || qty <= 0 {
		return 0, fmt.Errorf("%w: %q", ErrInvalid, stream)
	}
	if c.reserved+qty > c.capacity {
		return 0, ErrSoldOut // ② checked here, never in the view
	}
	c.reserved += qty
	c.version++
	remaining := c.capacity - c.reserved
	w.outbox = append(w.outbox, Event{stream, c.version, remaining})
	return c.version, nil // ③ the version serves as a read token
}

// Outbox returns a copy of the events from position from.
func (w *WriteModel) Outbox(from int) []Event {
	w.mu.Lock()
	defer w.mu.Unlock()
	if from >= len(w.outbox) {
		return nil
	}
	return append([]Event(nil), w.outbox[from:]...)
}
