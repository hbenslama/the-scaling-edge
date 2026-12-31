// Package ratelimit implémente le pattern P018 Limitation de débit du
// livre The Scaling Edge : un seau à jetons par client, et un middleware
// HTTP qui répond 429 avec le délai à attendre.
// Code compagnon testé : go test -race ./...
package ratelimit

import (
	"math"
	"net/http"
	"strconv"
	"sync"
	"time"
)

type bucket struct {
	tokens float64
	last   time.Time
}

// Limiter : Rate jetons par seconde, Burst jetons au plus, par clé.
type Limiter struct {
	Rate  float64
	Burst float64
	mu    sync.Mutex
	b     map[string]*bucket
	now   func() time.Time
}

func New(rate, burst float64) *Limiter {
	return &Limiter{Rate: rate, Burst: burst,
		b: map[string]*bucket{}, now: time.Now}
}

// Allow consomme un jeton ; sinon, renvoie l'attente avant le prochain.
func (l *Limiter) Allow(key string) (bool, time.Duration) {
	l.mu.Lock()
	defer l.mu.Unlock()
	now := l.now()
	b, ok := l.b[key]
	if !ok {
		b = &bucket{tokens: l.Burst, last: now} // ① seau plein au départ
		l.b[key] = b
	}
	elapsed := now.Sub(b.last).Seconds()
	b.tokens = math.Min(l.Burst, b.tokens+elapsed*l.Rate) // ② remplissage
	b.last = now
	if b.tokens >= 1 {
		b.tokens--
		return true, 0
	}
	wait := (1 - b.tokens) / l.Rate
	return false, time.Duration(wait * float64(time.Second))
}

// Middleware limite chaque client, identifié par key(r).
func (l *Limiter) Middleware(key func(*http.Request) string,
	next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ok, wait := l.Allow(key(r))
		if !ok {
			secs := int(math.Ceil(wait.Seconds()))
			w.Header().Set("Retry-After", strconv.Itoa(secs)) // ③
			http.Error(w, "trop de requêtes", http.StatusTooManyRequests)
			return
		}
		next.ServeHTTP(w, r)
	})
}
