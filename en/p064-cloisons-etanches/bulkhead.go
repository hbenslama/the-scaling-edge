// Package bulkhead implements the P064 Bulkhead pattern from the book The
// Scaling Edge: each dependency has its own maximum number of simultaneous
// calls; a slow dependency only fills its own compartment.
// Tested companion code: go test -race ./...
package bulkhead

import (
	"context"
	"errors"
	"fmt"
	"time"
)

var ErrFull = errors.New("bulkhead full")

// Bulkhead: one semaphore per dependency, and a bounded wait.
type Bulkhead struct {
	Name  string
	slots chan struct{}
	wait  time.Duration
}

func New(name string, max int, wait time.Duration) *Bulkhead {
	return &Bulkhead{Name: name, slots: make(chan struct{}, max), wait: wait}
}

// Do runs fn if a slot frees up within the wait time.
func (b *Bulkhead) Do(ctx context.Context, fn func() error) error {
	t := time.NewTimer(b.wait)
	defer t.Stop()
	select {
	case b.slots <- struct{}{}: // ① take a slot in the bulkhead
	case <-t.C:
		return fmt.Errorf("%s: %w", b.Name, ErrFull) // ② fast rejection
	case <-ctx.Done():
		return ctx.Err()
	}
	defer func() { <-b.slots }() // ③ give the slot back, even on panic
	return fn()
}

// InFlight exposes occupancy, for metrics and alerts.
func (b *Bulkhead) InFlight() int {
	return len(b.slots)
}
