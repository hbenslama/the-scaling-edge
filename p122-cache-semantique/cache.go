// Package cachesem implémente le pattern P122 Cache sémantique du livre
// The Scaling Edge : une question proche, par le sens, d'une question
// déjà posée reçoit la réponse en cache, sans nouvel appel au modèle.
// Code compagnon testé : go test -race ./...
package cachesem

import (
	"math"
	"sync"
	"time"
)

type entry struct {
	scope  string // client ou équipe : pas de partage entre clients
	vec    []float64
	answer string
	until  time.Time
}

// Cache : recherche par similarité, bornée par un seuil et une durée.
type Cache struct {
	Threshold float64
	TTL       time.Duration
	mu        sync.Mutex
	entries   []entry
}

// Get renvoie la réponse la plus proche, si elle dépasse le seuil.
func (c *Cache) Get(scope string, vec []float64, now time.Time) (
	string, float64, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	best, bestSim := "", 0.0
	for _, e := range c.entries {
		if e.scope != scope || now.After(e.until) { // ① portée, fraîcheur
			continue
		}
		if s := cosine(vec, e.vec); s > bestSim {
			best, bestSim = e.answer, s
		}
	}
	return best, bestSim, bestSim >= c.Threshold // ② le seuil décide
}

// Put garde une réponse pour la portée donnée.
func (c *Cache) Put(scope string, vec []float64, answer string,
	now time.Time) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.entries = append(c.entries,
		entry{scope, vec, answer, now.Add(c.TTL)})
}

func cosine(a, b []float64) float64 {
	var dot, na, nb float64
	for i := range a {
		dot += a[i] * b[i]
		na += a[i] * a[i]
		nb += b[i] * b[i]
	}
	return dot / (math.Sqrt(na) * math.Sqrt(nb)) // ③ similarité cosinus
}
