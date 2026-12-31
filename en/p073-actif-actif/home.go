// Package activeactive implements the P073 Multi-Region Active-Active
// pattern from the book The Scaling Edge: each user has a home region
// where their writes go; reads are served locally; a lost region is
// evacuated to the others.
// Tested companion code: go test -race ./...
package activeactive

import (
	"errors"
	"sync"
)

var ErrNoRegion = errors.New("no region available")

type Router struct {
	mu      sync.Mutex
	home    map[string]string // user -> home region
	healthy map[string]bool
}

func New(regions ...string) *Router {
	r := &Router{home: map[string]string{}, healthy: map[string]bool{}}
	for _, g := range regions {
		r.healthy[g] = true
	}
	return r
}

func (r *Router) Attach(user, region string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.home[user] = region
}

// Route: read locally, write in the home region.
func (r *Router) Route(user, local string, write bool) (string, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if !write && r.healthy[local] {
		return local, nil // ① read nearby, local replica
	}
	h := r.home[user]
	if !r.healthy[h] {
		return "", ErrNoRegion // ② never write elsewhere without evacuating
	}
	return h, nil // ③ one writer per user: no conflict
}
