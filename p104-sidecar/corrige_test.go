package sidecar

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"
)

// Corrigé de l'exercice de la fiche P104. Énoncé et explication :
// corriges/, à la racine du dépôt.

var bounds = []time.Duration{50 * time.Millisecond, 200 * time.Millisecond, time.Second}

// Latency range chaque durée dans une classe, par modèle de chemin.
type Latency struct {
	mu   sync.Mutex
	hist map[string][]int // une case par borne, plus une pour le reste
}

func (l *Latency) Observe(path string, d time.Duration) {
	i, _ := slices.BinarySearch(bounds, d)
	l.mu.Lock()
	defer l.mu.Unlock()
	k := template(path)
	if l.hist[k] == nil {
		l.hist[k] = make([]int, len(bounds)+1)
	}
	l.hist[k][i]++
}

// template remplace les identifiants : /tickets/42 et /tickets/43 font une seule série.
func template(path string) string {
	parts := strings.Split(path, "/")
	for i, p := range parts {
		if strings.ContainsAny(p, "0123456789") {
			parts[i] = "{id}"
		}
	}
	return strings.Join(parts, "/")
}

func (l *Latency) Wrap(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		defer func() { l.Observe(r.URL.Path, time.Since(start)) }()
		next.ServeHTTP(w, r)
	})
}

func TestLatencyByPath(t *testing.T) {
	l := &Latency{hist: map[string][]int{}}
	h := l.Wrap(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}))
	for i := range 500 {
		h.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest("GET", fmt.Sprint("/tickets/", i), nil))
	}
	l.Observe("/tickets/7", 300*time.Millisecond)
	l.Observe("/tickets/8", 5*time.Second)
	got := l.hist["/tickets/{id}"]
	if len(l.hist) != 1 || got[0]+got[1] != 500 || got[2] != 1 || got[3] != 1 {
		t.Fatalf("%v", l.hist)
	}
}
