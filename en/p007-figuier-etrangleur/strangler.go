// Package strangler implements the P007 Strangler Fig pattern from the
// book The Scaling Edge: an HTTP facade sends each route either to the old
// system or to the new one, with a gradual percentage ramp-up.
// Tested companion code: go test -race ./...
package strangler

import (
	"hash/fnv"
	"net/http"
	"strings"
	"sync"
)

// Route: a migrated URL prefix and the share of traffic the new one serves.
type Route struct {
	Prefix  string
	Percent int // 0: all legacy; 100: all new
}

// Facade puts both systems behind a single address.
type Facade struct {
	Legacy, Modern http.Handler
	Key            func(*http.Request) string // client to keep stable

	mu     sync.RWMutex
	routes []Route
}

// Set replaces the routing table on the fly, rollback included.
func (f *Facade) Set(routes []Route) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.routes = routes
}

func (f *Facade) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if f.modern(r) {
		w.Header().Set("X-Served-By", "modern") // ③ visible in traces
		f.Modern.ServeHTTP(w, r)
		return
	}
	w.Header().Set("X-Served-By", "legacy")
	f.Legacy.ServeHTTP(w, r)
}

func (f *Facade) modern(r *http.Request) bool {
	f.mu.RLock()
	defer f.mu.RUnlock()
	best := -1
	for i, rt := range f.routes { // ① longest prefix wins
		if strings.HasPrefix(r.URL.Path, rt.Prefix) &&
			(best < 0 || len(rt.Prefix) > len(f.routes[best].Prefix)) {
			best = i
		}
	}
	if best < 0 {
		return false // route not migrated: legacy answers
	}
	h := fnv.New32a()
	h.Write([]byte(f.Key(r)))
	return int(h.Sum32()%100) < f.routes[best].Percent // ② stable
}
