// Package mview implements the P046 Materialized View pattern from the
// book The Scaling Edge: an organizer's sales dashboard is computed in
// advance, updated on every sale, and can be rebuilt at any time.
// Tested companion code: go test -race ./...
package mview

import "sync"

type Sale struct {
	ID, Organizer string
	Tickets       int
	AmountCts     int64
}

// Row: a row ready to display, with no computation on read.
type Row struct {
	Orders    int
	Tickets   int
	AmountCts int64
}

type View struct {
	mu   sync.RWMutex
	rows map[string]Row
	seen map[string]bool // sales already applied
}

func New() *View {
	return &View{rows: map[string]Row{}, seen: map[string]bool{}}
}

// Apply updates the view from a sale, only once.
func (v *View) Apply(s Sale) {
	v.mu.Lock()
	defer v.mu.Unlock()
	if v.seen[s.ID] {
		return // ① delivery duplicate: ignored (P030)
	}
	v.seen[s.ID] = true
	r := v.rows[s.Organizer]
	r.Orders++
	r.Tickets += s.Tickets
	r.AmountCts += s.AmountCts // ② increment, not recompute
	v.rows[s.Organizer] = r
}

// Get reads the row: one lookup by key, whatever the volume.
func (v *View) Get(org string) Row {
	v.mu.RLock()
	defer v.mu.RUnlock()
	return v.rows[org]
}

// Rebuild recomputes everything from the source of truth.
func Rebuild(all []Sale) *View {
	v := New()
	for _, s := range all {
		v.Apply(s) // ③ same code as live: no divergence
	}
	return v
}
