// Package static implements the P079 Static Stability pattern from the
// book The Scaling Edge: the data plane keeps the last valid configuration
// and keeps serving when the control plane is down.
// Tested companion code: go test -race ./...
package static

import (
	"sync"
	"time"
)

type Config struct {
	Version  int
	Backends []string
}

type Agent struct {
	mu      sync.Mutex
	current Config
	stale   time.Time // since when the configuration has not been refreshed
}

// Refresh requests the configuration; on failure, keeps the old one.
func (a *Agent) Refresh(fetch func() (Config, error), now time.Time) error {
	c, err := fetch()
	a.mu.Lock()
	defer a.mu.Unlock()
	if err != nil {
		if a.stale.IsZero() {
			a.stale = now // ① record since when, for the alert
		}
		return err // ② but empty nothing and do not stop
	}
	if len(c.Backends) == 0 {
		return nil // ③ an empty configuration is suspect: ignore it
	}
	a.current, a.stale = c, time.Time{}
	return nil
}

// Serve never calls the control plane.
func (a *Agent) Serve() Config {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.current // ④ the data plane does not depend on it
}
