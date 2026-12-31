// Package cell implements the P009 Cell-Based Architecture pattern from
// the book The Scaling Edge: a cell router, the thinnest possible layer,
// that places each organizer in a cell and keeps it there.
// Tested companion code: go test -race ./...
package cell

import (
	"errors"
	"sync"
)

// Cell: a full copy of the stack, with a fixed maximum size.
type Cell struct {
	ID      string
	Max     int  // organizers at most: the cell never grows
	Healthy bool // a sick cell takes no newcomers
}

var ErrNoCapacity = errors.New("cell: no cell available")

// Router holds the organizer -> cell placement table.
type Router struct {
	mu        sync.Mutex
	cells     map[string]*Cell
	placement map[string]string
	load      map[string]int
}

func NewRouter(cells ...Cell) *Router {
	r := &Router{cells: map[string]*Cell{},
		placement: map[string]string{}, load: map[string]int{}}
	for _, c := range cells {
		r.cells[c.ID] = &c
	}
	return r
}

// Route returns an organizer's cell and places it if it is new.
func (r *Router) Route(tenant string) (string, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if id, ok := r.placement[tenant]; ok {
		return id, nil // ① always the same cell, healthy or not
	}
	best, bestFree := "", 0
	for id, c := range r.cells { // ② the emptiest healthy, non-full cell
		free := c.Max - r.load[id]
		if !c.Healthy || free <= 0 {
			continue
		}
		if free > bestFree || free == bestFree && id < best {
			best, bestFree = id, free
		}
	}
	if best == "" {
		return "", ErrNoCapacity // ③ time to add a cell
	}
	r.placement[tenant] = best
	r.load[best]++
	return best, nil
}

// SetHealthy marks a cell; its organizers are not moved.
func (r *Router) SetHealthy(id string, ok bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if c := r.cells[id]; c != nil {
		c.Healthy = ok
	}
}

// Move moves an organizer once its data has been copied.
func (r *Router) Move(tenant, to string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	from, ok := r.placement[tenant]
	c := r.cells[to]
	if !ok || c == nil || r.load[to] >= c.Max {
		return ErrNoCapacity
	}
	r.load[from]--
	r.load[to]++
	r.placement[tenant] = to
	return nil
}
