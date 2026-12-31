// Package gatekeeper implements the P083 Gatekeeper pattern from the book
// The Scaling Edge: an exposed intermediary, with no rights of its own,
// filters requests before they reach the trusted service.
// Tested companion code: go test -race ./...
package gatekeeper

import (
	"net/http"
	"strings"
)

type Rules struct {
	MaxBody int64
	Allowed map[string][]string // route prefix -> allowed methods
}

// Gate returns a handler that filters then forwards to next.
func Gate(r Rules, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		if req.ContentLength > r.MaxBody {
			http.Error(w, "too large", http.StatusRequestEntityTooLarge)
			return // ① refused before reading the body
		}
		req.Body = http.MaxBytesReader(w, req.Body, r.MaxBody)
		if !allowed(r, req) {
			http.Error(w, "forbidden", http.StatusMethodNotAllowed)
			return // ② only planned routes and methods pass
		}
		auth := req.Header.Get("Authorization")
		if !strings.HasPrefix(auth, "Bearer ") {
			http.Error(w, "not authenticated", http.StatusUnauthorized)
			return
		}
		req.Header.Del("X-Internal-User") // ③ internal headers removed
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
