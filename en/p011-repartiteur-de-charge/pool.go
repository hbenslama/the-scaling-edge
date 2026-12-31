// Package lb implements the P011 Load Balancer pattern from the book The
// Scaling Edge: choose the instance with "power of two choices" and
// passively remove the failing ones.
// Tested companion code: go test -race ./...
package lb

import (
	"errors"
	"math/rand/v2"
	"sync"
	"time"
)

// Backend: one instance behind the balancer.
type Backend struct {
	Addr     string
	inflight int       // requests in flight
	fails    int       // consecutive failures
	until    time.Time // removed until this date
}

// Pool picks a healthy instance for each request.
type Pool struct {
	mu       sync.Mutex
	backends []*Backend
	MaxFails int           // failures before removal
	Cooldown time.Duration // removal duration
	now      func() time.Time
}

var ErrNoBackend = errors.New("lb: no healthy instance")

func NewPool(addrs ...string) *Pool {
	p := &Pool{MaxFails: 3, Cooldown: 10 * time.Second, now: time.Now}
	for _, a := range addrs {
		p.backends = append(p.backends, &Backend{Addr: a})
	}
	return p
}

// Acquire returns an instance and the end-of-request function.
func (p *Pool) Acquire() (string, func(ok bool), error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	var up []*Backend
	for _, b := range p.backends {
		if p.now().After(b.until) { // ① ejected instances skipped
			up = append(up, b)
		}
	}
	if len(up) == 0 {
		return "", nil, ErrNoBackend
	}
	b := up[rand.IntN(len(up))] // ② two random instances...
	if c := up[rand.IntN(len(up))]; c.inflight < b.inflight {
		b = c // ... the less busy one wins
	}
	b.inflight++
	return b.Addr, func(ok bool) { p.release(b, ok) }, nil
}

func (p *Pool) release(b *Backend, ok bool) {
	p.mu.Lock()
	defer p.mu.Unlock()
	b.inflight--
	if ok {
		b.fails = 0
		return
	}
	if b.fails++; b.fails >= p.MaxFails { // ③ passive ejection
		b.until = p.now().Add(p.Cooldown)
		b.fails = 0
	}
}
