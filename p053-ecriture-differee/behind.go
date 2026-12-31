// Package behind implémente le pattern P053 Écriture différée du livre
// The Scaling Edge : les vues de pages de concerts sont comptées en
// mémoire, puis écrites en base par lots.
// Code compagnon testé : go test -race ./...
package behind

import "sync"

// Flusher écrit un lot en une seule requête (INSERT ... ON CONFLICT).
type Flusher func(batch map[string]int) error

type Counter struct {
	mu      sync.Mutex
	pending map[string]int
	max     int
	flush   Flusher
}

func New(max int, f Flusher) *Counter {
	return &Counter{pending: map[string]int{}, max: max, flush: f}
}

// Add ne touche pas la base : il cumule en mémoire.
func (c *Counter) Add(key string, n int) error {
	c.mu.Lock()
	c.pending[key] += n // ① 10 000 vues deviennent une ligne
	full := len(c.pending) >= c.max
	c.mu.Unlock()
	if full {
		return c.Flush() // ② lot plein : écrire tout de suite
	}
	return nil
}

// Flush est aussi appelé par un minuteur, et à l'arrêt du service.
func (c *Counter) Flush() error {
	c.mu.Lock()
	batch := c.pending
	c.pending = map[string]int{}
	c.mu.Unlock()
	if len(batch) == 0 {
		return nil
	}
	if err := c.flush(batch); err != nil {
		c.mu.Lock()
		for k, n := range batch { // ③ échec : le lot revient en attente
			c.pending[k] += n
		}
		c.mu.Unlock()
		return err
	}
	return nil
}
