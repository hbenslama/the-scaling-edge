// Package gatekeeper implémente le pattern P083 Gardien du livre
// The Scaling Edge : un intermédiaire exposé, sans droits propres,
// filtre les requêtes avant qu'elles n'atteignent le service de confiance.
// Code compagnon testé : go test -race ./...
package gatekeeper

import (
	"net/http"
	"strings"
)

type Rules struct {
	MaxBody int64
	Allowed map[string][]string // préfixe de route -> méthodes permises
}

// Gate renvoie un gestionnaire qui filtre puis transmet à next.
func Gate(r Rules, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		if req.ContentLength > r.MaxBody {
			http.Error(w, "trop gros", http.StatusRequestEntityTooLarge)
			return // ① refus avant de lire le corps
		}
		req.Body = http.MaxBytesReader(w, req.Body, r.MaxBody)
		if !allowed(r, req) {
			http.Error(w, "interdit", http.StatusMethodNotAllowed)
			return // ② seules les routes et méthodes prévues passent
		}
		auth := req.Header.Get("Authorization")
		if !strings.HasPrefix(auth, "Bearer ") {
			http.Error(w, "non authentifié", http.StatusUnauthorized)
			return
		}
		req.Header.Del("X-Internal-User") // ③ en-têtes internes effacés
		next.ServeHTTP(w, req)
	})
}

func allowed(r Rules, req *http.Request) bool {
	for prefix, methods := range r.Allowed {
		if strings.HasPrefix(req.URL.Path, prefix) {
			for _, m := range methods {
				if m == req.Method {
					return true
				}
			}
		}
	}
	return false
}
