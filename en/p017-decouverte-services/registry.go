// Package discovery implements the P017 Service Discovery pattern from the
// book The Scaling Edge: a registry where instances announce themselves
// with heartbeats, and a client that keeps the last known list.
// Tested companion code: go test -race ./...
package discovery

import (
	"errors"
	"slices"
	"sync"
	"time"
)

// Registry: service -> address -> last heartbeat received.
type Registry struct {
	mu   sync.Mutex
	TTL  time.Duration
	seen map[string]map[string]time.Time
	now  func() time.Time
}

func NewRegistry(ttl time.Duration) *Registry {
	return &Registry{TTL: ttl, now: time.Now,
		seen: map[string]map[string]time.Time{}}
}

// Heartbeat registers or extends an instance.
func (r *Registry) Heartbeat(service, addr string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.seen[service] == nil {
		r.seen[service] = map[string]time.Time{}
	}
	r.seen[service][addr] = r.now() // ① the instance announces itself
}

// Deregister removes an instance that shuts down gracefully.
func (r *Registry) Deregister(service, addr string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	delete(r.seen[service], addr)
}

// Lookup returns the live instances, sorted.
func (r *Registry) Lookup(service string) []string {
	r.mu.Lock()
	defer r.mu.Unlock()
	var out []string
	for addr, t := range r.seen[service] {
		if r.now().Sub(t) <= r.TTL { // ② silent too long: gone
			out = append(out, addr)
		}
	}
	slices.Sort(out)
	return out
}

var ErrUnknown = errors.New("discovery: no known instance")

// Client queries the registry and keeps the last non-empty answer.
type Client struct {
	Lookup func(service string) ([]string, error)
	mu     sync.Mutex
	last   map[string][]string
}

func (c *Client) Instances(service string) ([]string, error) {
	addrs, err := c.Lookup(service)
	c.mu.Lock()
	defer c.mu.Unlock()
	if err == nil && len(addrs) > 0 {
		if c.last == nil {
			c.last = map[string][]string{}
		}
		c.last[service] = addrs
		return addrs, nil
	}
	if cached, ok := c.last[service]; ok {
		return cached, nil // ③ registry down: last list
	}
	return nil, ErrUnknown
}
