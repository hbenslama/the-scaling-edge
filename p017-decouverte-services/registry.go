// Package discovery implémente le pattern P017 Découverte de services du
// livre The Scaling Edge : un registre où les instances s'annoncent par
// battements de cœur, et un client qui garde la dernière liste connue.
// Code compagnon testé : go test -race ./...
package discovery

import (
	"errors"
	"slices"
	"sync"
	"time"
)

// Registry : service -> adresse -> dernier battement reçu.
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

// Heartbeat enregistre ou prolonge une instance.
func (r *Registry) Heartbeat(service, addr string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.seen[service] == nil {
		r.seen[service] = map[string]time.Time{}
	}
	r.seen[service][addr] = r.now() // ① l'instance s'annonce elle-même
}

// Deregister retire une instance qui s'arrête proprement.
func (r *Registry) Deregister(service, addr string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	delete(r.seen[service], addr)
}

// Lookup renvoie les instances vivantes, triées.
func (r *Registry) Lookup(service string) []string {
	r.mu.Lock()
	defer r.mu.Unlock()
	var out []string
	for addr, t := range r.seen[service] {
		if r.now().Sub(t) <= r.TTL { // ② silence trop long : absente
			out = append(out, addr)
		}
	}
	slices.Sort(out)
	return out
}

var ErrUnknown = errors.New("discovery: aucune instance connue")

// Client interroge le registre et garde la dernière réponse non vide.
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
		return cached, nil // ③ registre en panne : dernière liste
	}
	return nil, ErrUnknown
}
