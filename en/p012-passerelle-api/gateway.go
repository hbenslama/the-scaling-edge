// Package gateway implements the P012 API Gateway pattern from the book
// The Scaling Edge: a single entry point that applies the cross-cutting
// rules (request ID, authentication, timeout) before forwarding to the
// internal service.
// Tested companion code: go test -race ./...
package gateway

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"net/http"
	"strings"
	"time"
)

// Route: a public prefix, the internal service and its rules.
type Route struct {
	Prefix   string
	Upstream http.Handler
	Public   bool          // no authentication (catalog, health)
	Timeout  time.Duration // maximum time on the service side
}

// Verify validates a token and returns the caller's identity.
type Verify func(ctx context.Context, token string) (string, error)

type Gateway struct {
	Routes []Route
	Verify Verify
}

func (g Gateway) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	rt, ok := g.match(r.URL.Path)
	if !ok {
		http.Error(w, "unknown route", http.StatusNotFound)
		return
	}
	id := r.Header.Get("X-Request-Id")
	if id == "" { // ① an ID follows the request everywhere
		b := make([]byte, 8)
		rand.Read(b)
		id = hex.EncodeToString(b)
	}
	w.Header().Set("X-Request-Id", id)
	r = r.Clone(r.Context())
	r.Header.Set("X-Request-Id", id)
	r.Header.Del("X-User-Id") // ② never trust the client
	if !rt.Public {
		tok, _ := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
		user, err := g.Verify(r.Context(), tok)
		if err != nil || tok == "" {
			http.Error(w, "unauthenticated", http.StatusUnauthorized)
			return
		}
		r.Header.Set("X-User-Id", user) // ③ verified identity
	}
	h := http.TimeoutHandler(rt.Upstream, rt.Timeout, "timeout exceeded")
	h.ServeHTTP(w, r) // ④ per-route timeout, 503 beyond it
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
