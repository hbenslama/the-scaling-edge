// Package health implémente le pattern P066 Point de santé surveillé du
// livre The Scaling Edge : /healthz dit si le processus vit, /readyz s'il
// peut servir ; le répartiteur n'envoie du trafic qu'aux instances prêtes.
// Code compagnon testé : go test -race ./...
package health

import (
	"context"
	"encoding/json"
	"net/http"
	"sync"
	"time"
)

type Check func(context.Context) error

type Checker struct {
	Checks  map[string]Check
	Timeout time.Duration
}

// Ready lance les vérifications en parallèle, chacune avec un délai.
func (c *Checker) Ready(ctx context.Context) (map[string]string, bool) {
	ctx, cancel := context.WithTimeout(ctx, c.Timeout) // ① jamais bloquant
	defer cancel()
	var mu sync.Mutex
	var wg sync.WaitGroup
	out, ok := map[string]string{}, true
	for name, check := range c.Checks {
		wg.Add(1)
		go func() {
			defer wg.Done()
			st := "ok"
			if err := check(ctx); err != nil {
				st = "échec"
			}
			mu.Lock()
			out[name] = st
			ok = ok && st == "ok"
			mu.Unlock()
		}()
	}
	wg.Wait()
	return out, ok
}

// Routes : /healthz ne teste que le processus, /readyz ses dépendances.
func (c *Checker) Routes(mux *http.ServeMux) {
	mux.HandleFunc("/healthz", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK) // ② vivant : ne pas redémarrer
	})
	mux.HandleFunc("/readyz", func(w http.ResponseWriter, r *http.Request) {
		st, ok := c.Ready(r.Context())
		if !ok {
			w.WriteHeader(http.StatusServiceUnavailable) // ③ retirer du pool
		}
		json.NewEncoder(w).Encode(st)
	})
}
