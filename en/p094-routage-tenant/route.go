// Package routing implements the P094 Tenant-Aware Routing pattern from
// the book The Scaling Edge: each request is attached to its customer,
// then sent to the cell, region or stack that serves it.
// Tested companion code: go test -race ./...
package routing

import (
	"errors"
	"strings"
	"sync"
)

var ErrUnknown = errors.New("unknown customer")

type Placement struct {
	Tenant, Region, Target string
}

// Directory: the placement directory, cached by each router.
type Directory struct {
	mu sync.RWMutex
	m  map[string]Placement
}

func (d *Directory) Set(p Placement) {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.m == nil {
		d.m = map[string]Placement{}
	}
	d.m[p.Tenant] = p
}

// Resolve takes the client from the subdomain, then finds its placement.
func (d *Directory) Resolve(host string) (Placement, error) {
	tenant, _, ok := strings.Cut(host, ".") // ① lyon.scena.app: lyon
	if !ok || tenant == "" {
		return Placement{}, ErrUnknown
	}
	d.mu.RLock()
	defer d.mu.RUnlock()
	p, ok := d.m[tenant]
	if !ok {
		return Placement{}, ErrUnknown // ② never a default target
	}
	return p, nil // ③ moving a client: change one line here
}
