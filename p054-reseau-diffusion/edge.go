// Package cdn implémente le pattern P054 Réseau de diffusion de contenu
// du livre The Scaling Edge : un point de présence garde les réponses
// que l'origine déclare partageables, le temps qu'elle indique.
// Code compagnon testé : go test -race ./...
package cdn

import (
	"strconv"
	"strings"
	"sync"
	"time"
)

// Response : ce que renvoie l'origine.
type Response struct {
	Body         string
	CacheControl string
}

type Origin func(path string) Response

type stored struct {
	r   Response
	exp time.Time
}

// Edge : un point de présence, près des utilisateurs.
type Edge struct {
	mu     sync.Mutex
	m      map[string]stored
	origin Origin
	Now    func() time.Time
	Misses int // requêtes envoyées à l'origine
}

func NewEdge(o Origin) *Edge {
	return &Edge{m: map[string]stored{}, origin: o, Now: time.Now}
}

// shared renvoie la durée de partage annoncée par l'origine.
func shared(cc string) (time.Duration, bool) {
	if strings.Contains(cc, "private") || strings.Contains(cc, "no-store") {
		return 0, false // ① jamais de réponse personnelle en bordure
	}
	for _, d := range strings.Split(cc, ",") {
		d = strings.TrimSpace(d)
		if s, ok := strings.CutPrefix(d, "s-maxage="); ok {
			n, err := strconv.Atoi(s)
			return time.Duration(n) * time.Second, err == nil
		}
	}
	return 0, false
}

func (e *Edge) Get(path string) Response {
	e.mu.Lock()
	defer e.mu.Unlock()
	if s, ok := e.m[path]; ok && e.Now().Before(s.exp) {
		return s.r // ② servi depuis le point de présence
	}
	e.Misses++
	r := e.origin(path) // ③ aller-retour vers la région d'origine
	if ttl, ok := shared(r.CacheControl); ok {
		e.m[path] = stored{r, e.Now().Add(ttl)}
	}
	return r
}
