// Package bluegreen implements the P108 Blue-Green Deployment pattern from
// the book The Scaling Edge: two complete environments, only one receives
// the traffic; the switch and the rollback change a pointer.
// Tested companion code: go test -race ./...
package bluegreen

import (
	"fmt"
	"net/http"
	"net/http/httputil"
	"net/url"
	"sync/atomic"
)

// Env: a complete environment, blue or green.
type Env struct {
	Name  string
	URL   *url.URL
	proxy http.Handler
}

// NewEnv prepares the proxy to an environment.
func NewEnv(name string, u *url.URL) *Env {
	return &Env{Name: name, URL: u,
		proxy: httputil.NewSingleHostReverseProxy(u)}
}

// Router sends all the traffic to the active environment.
type Router struct {
	live, idle atomic.Pointer[Env]
}

// NewRouter starts with live in service and idle waiting.
func NewRouter(live, idle *Env) *Router {
	r := &Router{}
	r.live.Store(live)
	r.idle.Store(idle)
	return r
}

func (r *Router) ServeHTTP(w http.ResponseWriter, req *http.Request) {
	r.live.Load().proxy.ServeHTTP(w, req) // ① a single atomic read
}

// Switch moves to the standby environment if it is healthy.
func (r *Router) Switch(c *http.Client) error {
	next := r.idle.Load()
	resp, err := c.Get(next.URL.String() + "/health") // ② check first
	if err != nil {
		return fmt.Errorf("%s unreachable: %w", next.Name, err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("%s not ready: status %d", next.Name,
			resp.StatusCode)
	}
	prev := r.live.Swap(next) // ③ the switch is instant
	r.idle.Store(prev)        // ④ the old one stays ready to go back
	return nil
}

// Live returns the name of the environment in service.
func (r *Router) Live() string {
	return r.live.Load().Name
}
