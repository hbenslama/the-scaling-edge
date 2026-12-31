// Package static implémente le pattern P079 Stabilité statique du livre
// The Scaling Edge : le plan de données garde la dernière configuration
// valide et continue de servir quand le plan de contrôle est en panne.
// Code compagnon testé : go test -race ./...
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
	stale   time.Time // depuis quand la configuration n'est plus rafraîchie
}

// Refresh demande la configuration ; en cas d'échec, garde l'ancienne.
func (a *Agent) Refresh(fetch func() (Config, error), now time.Time) error {
	c, err := fetch()
	a.mu.Lock()
	defer a.mu.Unlock()
	if err != nil {
		if a.stale.IsZero() {
			a.stale = now // ① on note depuis quand, pour l'alerte
		}
		return err // ② mais on ne vide rien et on ne s'arrête pas
	}
	if len(c.Backends) == 0 {
		return nil // ③ une configuration vide est suspecte : on l'ignore
	}
	a.current, a.stale = c, time.Time{}
	return nil
}

// Serve n'appelle jamais le plan de contrôle.
func (a *Agent) Serve() Config {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.current // ④ le plan de données n'en dépend pas
}
