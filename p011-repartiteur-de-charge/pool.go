// Package lb implémente le pattern P011 Répartiteur de charge du livre
// The Scaling Edge : choix de l'instance par « deux choix au hasard »
// et retrait passif des instances qui échouent.
// Code compagnon testé : go test -race ./...
package lb

import (
	"errors"
	"math/rand/v2"
	"sync"
	"time"
)

// Backend : une instance derrière le répartiteur.
type Backend struct {
	Addr     string
	inflight int       // requêtes en cours
	fails    int       // échecs consécutifs
	until    time.Time // retirée jusqu'à cette date
}

// Pool choisit une instance saine pour chaque requête.
type Pool struct {
	mu       sync.Mutex
	backends []*Backend
	MaxFails int           // échecs avant retrait
	Cooldown time.Duration // durée du retrait
	now      func() time.Time
}

var ErrNoBackend = errors.New("lb: aucune instance saine")

func NewPool(addrs ...string) *Pool {
	p := &Pool{MaxFails: 3, Cooldown: 10 * time.Second, now: time.Now}
	for _, a := range addrs {
		p.backends = append(p.backends, &Backend{Addr: a})
	}
	return p
}

// Acquire renvoie une instance et la fonction de fin de requête.
func (p *Pool) Acquire() (string, func(ok bool), error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	var up []*Backend
	for _, b := range p.backends {
		if p.now().After(b.until) { // ① instances retirées sautées
			up = append(up, b)
		}
	}
	if len(up) == 0 {
		return "", nil, ErrNoBackend
	}
	b := up[rand.IntN(len(up))] // ② deux instances au hasard...
	if c := up[rand.IntN(len(up))]; c.inflight < b.inflight {
		b = c // ... la moins occupée gagne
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
	if b.fails++; b.fails >= p.MaxFails { // ③ retrait passif
		b.until = p.now().Add(p.Cooldown)
		b.fails = 0
	}
}
