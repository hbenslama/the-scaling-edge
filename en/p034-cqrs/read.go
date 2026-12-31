package cqrs

import (
	"context"
	"errors"
	"sync"
)

var (
	ErrGap   = errors.New("cqrs: missing event, projection must resume")
	ErrStale = errors.New("cqrs: the view has not caught up with the write yet")
)

// Availability is a row of the read view, ready to display.
type Availability struct {
	Stream    string
	Remaining int
	Version   int64
}

// ReadModel is the denormalized view served to reads.
type ReadModel struct {
	mu    sync.Mutex
	rows  map[string]Availability
	moved chan struct{} // closed then replaced on every update
}

func NewReadModel() *ReadModel {
	return &ReadModel{
		rows:  map[string]Availability{},
		moved: make(chan struct{}),
	}
}

// Apply projects an event: idempotent, with no version gaps.
func (r *ReadModel) Apply(e Event) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	row := r.rows[e.Stream]
	switch {
	case e.Version <= row.Version:
		return nil // ④ at-least-once duplicate: ignored
	case e.Version > row.Version+1:
		return ErrGap // ⑤ an event is missing: stop
	}
	r.rows[e.Stream] = Availability{e.Stream, e.Remaining, e.Version}
	close(r.moved)
	r.moved = make(chan struct{})
	return nil
}

// Get reads the view. minVersion > 0 lets you read your own write.
func (r *ReadModel) Get(
	ctx context.Context, stream string, minVersion int64,
) (Availability, error) {
	for {
		r.mu.Lock()
		row, moved := r.rows[stream], r.moved
		r.mu.Unlock()
		if row.Version >= minVersion {
			return row, nil
		}
		select {
		case <-moved: // ⑥ the view moved: read again
		case <-ctx.Done():
			return row, ErrStale // ⑦ latest value, marked stale
		}
	}
}

// Project applies the outbox from pos and returns the new position.
func Project(w *WriteModel, r *ReadModel, pos int) (int, error) {
	for _, e := range w.Outbox(pos) {
		if err := r.Apply(e); err != nil {
			return pos, err
		}
		pos++
	}
	return pos, nil
}
