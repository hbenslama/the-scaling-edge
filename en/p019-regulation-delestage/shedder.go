// Package shed implements the P019 Throttling and Load Shedding pattern
// from the book The Scaling Edge: a cap on requests in flight, a reserve
// for critical traffic, and immediate refusal of the excess.
// Tested companion code: go test -race ./...
package shed

import (
	"net/http"
	"sync"
	"time"
)

// Shedder admits at most Max requests in flight; non-critical traffic
// is only entitled to the (1 - Reserve) share of that capacity.
type Shedder struct {
	Max      int
	Reserve  float64 // share reserved for critical traffic, 0.2 for example
	mu       sync.Mutex
	inflight int
}

// Admit returns the end-of-request function, or false to reject.
func (s *Shedder) Admit(critical bool) (func(), bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	limit := s.Max
	if !critical { // ① non-critical stops below the cap
		limit = int(float64(s.Max) * (1 - s.Reserve))
	}
	if s.inflight >= limit {
		return nil, false // ② rejecting costs almost nothing
	}
	s.inflight++
	return func() {
		s.mu.Lock()
		s.inflight--
		s.mu.Unlock()
	}, true
}

// Middleware rejects excess and stale requests with a 503.
func (s *Shedder) Middleware(critical func(*http.Request) bool,
	maxAge time.Duration, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if t, err := time.Parse(time.RFC3339Nano,
			r.Header.Get("X-Request-Start")); err == nil &&
			time.Since(t) > maxAge { // ③ the client has already given up
			http.Error(w, "too late", http.StatusServiceUnavailable)
			return
		}
		done, ok := s.Admit(critical(r))
		if !ok {
			w.Header().Set("Retry-After", "2")
			http.Error(w, "overloaded", http.StatusServiceUnavailable)
			return
		}
		defer done()
		next.ServeHTTP(w, r)
	})
}
