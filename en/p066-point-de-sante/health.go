// Package health implements the P066 Health Endpoint Monitoring pattern
// from the book The Scaling Edge: /healthz tells whether the process is
// alive, /readyz whether it can serve; the balancer only sends traffic to
// ready instances.
// Tested companion code: go test -race ./...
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

// Ready runs the checks in parallel, each with a timeout.
func (c *Checker) Ready(ctx context.Context) (map[string]string, bool) {
	ctx, cancel := context.WithTimeout(ctx, c.Timeout) // ① never blocking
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
				st = "failed"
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

// Routes: /healthz tests only the process, /readyz its dependencies.
func (c *Checker) Routes(mux *http.ServeMux) {
	mux.HandleFunc("/healthz", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK) // ② alive: do not restart
	})
	mux.HandleFunc("/readyz", func(w http.ResponseWriter, r *http.Request) {
		st, ok := c.Ready(r.Context())
		if !ok {
			w.WriteHeader(http.StatusServiceUnavailable) // ③ leave the pool
		}
		json.NewEncoder(w).Encode(st)
	})
}
