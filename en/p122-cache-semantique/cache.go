// Package cachesem implements the P122 Semantic Cache pattern from the
// book The Scaling Edge: a question close in meaning to one already asked
// gets the cached answer, without a new call to the model.
// Tested companion code: go test -race ./...
package cachesem

import (
	"math"
	"sync"
	"time"
)

type entry struct {
	scope  string // customer or team: no sharing between customers
	vec    []float64
	answer string
	until  time.Time
}

// Cache: similarity search, bounded by a threshold and a duration.
type Cache struct {
	Threshold float64
	TTL       time.Duration
	mu        sync.Mutex
	entries   []entry
}

// Get returns the closest answer, if it is above the threshold.
func (c *Cache) Get(scope string, vec []float64, now time.Time) (
	string, float64, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	best, bestSim := "", 0.0
	for _, e := range c.entries {
		if e.scope != scope || now.After(e.until) { // ① scope, freshness
			continue
		}
		if s := cosine(vec, e.vec); s > bestSim {
			best, bestSim = e.answer, s
		}
	}
	return best, bestSim, bestSim >= c.Threshold // ② the threshold decides
}

// Put keeps an answer for the given scope.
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
	return dot / (math.Sqrt(na) * math.Sqrt(nb)) // ③ cosine similarity
}
