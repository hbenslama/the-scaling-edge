// Package strangler implémente le pattern P007 Figuier étrangleur du livre
// The Scaling Edge : une façade HTTP envoie chaque route soit à l'ancien
// système, soit au nouveau, avec une montée progressive en pourcentage.
// Code compagnon testé : go test -race ./...
package strangler

import (
	"hash/fnv"
	"net/http"
	"strings"
	"sync"
)

// Route : un préfixe d'URL migré et la part du trafic servie par le neuf.
type Route struct {
	Prefix  string
	Percent int // 0 : tout l'ancien ; 100 : tout le neuf
}

// Facade place les deux systèmes derrière une seule adresse.
type Facade struct {
	Legacy, Modern http.Handler
	Key            func(*http.Request) string // client à garder stable

	mu     sync.RWMutex
	routes []Route
}

// Set remplace la table de routage à chaud, retour arrière compris.
func (f *Facade) Set(routes []Route) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.routes = routes
}

func (f *Facade) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if f.modern(r) {
		w.Header().Set("X-Served-By", "modern") // ③ visible dans les traces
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
	for i, rt := range f.routes { // ① préfixe le plus long gagne
		if strings.HasPrefix(r.URL.Path, rt.Prefix) &&
			(best < 0 || len(rt.Prefix) > len(f.routes[best].Prefix)) {
			best = i
		}
	}
	if best < 0 {
		return false // route non migrée : l'ancien répond
	}
	h := fnv.New32a()
	h.Write([]byte(f.Key(r)))
	return int(h.Sum32()%100) < f.routes[best].Percent // ② stable
}
