// Package ratelimit implements the P018 Rate Limiting pattern from the
// book The Scaling Edge: a token bucket per client, and an HTTP middleware
// that answers 429 with the time to wait.
// Tested companion code: go test -race ./...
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

// Limiter: Rate tokens per second, at most Burst tokens, per key.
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

// Allow takes a token; otherwise it returns the wait for the next one.
func (l *Limiter) Allow(key string) (bool, time.Duration) {
	l.mu.Lock()
	defer l.mu.Unlock()
	now := l.now()
	b, ok := l.b[key]
	if !ok {
		b = &bucket{tokens: l.Burst, last: now} // ① bucket starts full
		l.b[key] = b
	}
	elapsed := now.Sub(b.last).Seconds()
	b.tokens = math.Min(l.Burst, b.tokens+elapsed*l.Rate) // ② refill
	b.last = now
	if b.tokens >= 1 {
		b.tokens--
		return true, 0
	}
	wait := (1 - b.tokens) / l.Rate
	return false, time.Duration(wait * float64(time.Second))
}

// Middleware limits each client, identified by key(r).
func (l *Limiter) Middleware(key func(*http.Request) string,
	next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ok, wait := l.Allow(key(r))
		if !ok {
			secs := int(math.Ceil(wait.Seconds()))
			w.Header().Set("Retry-After", strconv.Itoa(secs)) // ③
			http.Error(w, "too many requests", http.StatusTooManyRequests)
			return
		}
		next.ServeHTTP(w, r)
	})
}
