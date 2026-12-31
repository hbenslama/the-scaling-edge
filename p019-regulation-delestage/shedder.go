// Package shed implémente le pattern P019 Régulation et délestage du livre
// The Scaling Edge : un plafond de requêtes en cours, une réserve pour le
// trafic critique, et le refus immédiat de ce qui dépasse.
// Code compagnon testé : go test -race ./...
package shed

import (
	"net/http"
	"sync"
	"time"
)

// Shedder admet au plus Max requêtes en cours ; le trafic non critique
// n'a droit qu'à la part (1 - Reserve) de cette capacité.
type Shedder struct {
	Max      int
	Reserve  float64 // part réservée au critique, par exemple 0,2
	mu       sync.Mutex
	inflight int
}

// Admit renvoie la fonction de fin de requête, ou false pour refuser.
func (s *Shedder) Admit(critical bool) (func(), bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	limit := s.Max
	if !critical { // ① le non critique s'arrête avant le plafond
		limit = int(float64(s.Max) * (1 - s.Reserve))
	}
	if s.inflight >= limit {
		return nil, false // ② refuser coûte presque rien
	}
	s.inflight++
	return func() {
		s.mu.Lock()
		s.inflight--
		s.mu.Unlock()
	}, true
}

// Middleware refuse en 503 l'excédent et les requêtes périmées.
func (s *Shedder) Middleware(critical func(*http.Request) bool,
	maxAge time.Duration, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if t, err := time.Parse(time.RFC3339Nano,
			r.Header.Get("X-Request-Start")); err == nil &&
			time.Since(t) > maxAge { // ③ le client a déjà abandonné
			http.Error(w, "trop tard", http.StatusServiceUnavailable)
			return
		}
		done, ok := s.Admit(critical(r))
		if !ok {
			w.Header().Set("Retry-After", "2")
			http.Error(w, "surcharge", http.StatusServiceUnavailable)
			return
		}
		defer done()
		next.ServeHTTP(w, r)
	})
}
