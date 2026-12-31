// Package gateway implémente le pattern P012 Passerelle d'API du livre
// The Scaling Edge : un point d'entrée unique qui applique les règles
// transverses (identifiant de requête, authentification, délai) avant
// de transmettre au service interne.
// Code compagnon testé : go test -race ./...
package gateway

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"net/http"
	"strings"
	"time"
)

// Route : un préfixe public, le service interne et ses règles.
type Route struct {
	Prefix   string
	Upstream http.Handler
	Public   bool          // pas d'authentification (catalogue, santé)
	Timeout  time.Duration // délai maximal côté service
}

// Verify valide un jeton et renvoie l'identité de l'appelant.
type Verify func(ctx context.Context, token string) (string, error)

type Gateway struct {
	Routes []Route
	Verify Verify
}

func (g Gateway) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	rt, ok := g.match(r.URL.Path)
	if !ok {
		http.Error(w, "route inconnue", http.StatusNotFound)
		return
	}
	id := r.Header.Get("X-Request-Id")
	if id == "" { // ① un identifiant suit la requête partout
		b := make([]byte, 8)
		rand.Read(b)
		id = hex.EncodeToString(b)
	}
	w.Header().Set("X-Request-Id", id)
	r = r.Clone(r.Context())
	r.Header.Set("X-Request-Id", id)
	r.Header.Del("X-User-Id") // ② jamais confiance au client
	if !rt.Public {
		tok, _ := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
		user, err := g.Verify(r.Context(), tok)
		if err != nil || tok == "" {
			http.Error(w, "non authentifié", http.StatusUnauthorized)
			return
		}
		r.Header.Set("X-User-Id", user) // ③ identité vérifiée
	}
	h := http.TimeoutHandler(rt.Upstream, rt.Timeout, "délai dépassé")
	h.ServeHTTP(w, r) // ④ délai par route, 503 au-delà
}

func (g Gateway) match(path string) (Route, bool) {
	var best Route
	found := false
	for _, rt := range g.Routes {
		if strings.HasPrefix(path, rt.Prefix) &&
			(!found || len(rt.Prefix) > len(best.Prefix)) {
			best, found = rt, true
		}
	}
	return best, found
}
