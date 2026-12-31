// Package configuration implémente le pattern P118 Magasin de
// configuration externe du livre The Scaling Edge : les réglages vivent
// hors de l'image, versionnés ; chaque instance les relit, les valide et
// garde la dernière version saine.
// Code compagnon testé : go test -race ./...
package configuration

import (
	"fmt"
	"sync/atomic"
	"time"
)

// Config : les réglages lus par le code.
type Config struct {
	Version   int
	TimeoutMs int
	PromoOn   bool
}

// Validate refuse une version qui casserait le service.
func (c Config) Validate() error {
	if c.TimeoutMs < 50 || c.TimeoutMs > 10_000 {
		return fmt.Errorf("timeout %d ms hors de [50, 10000]", c.TimeoutMs)
	}
	return nil
}

// Live : la configuration en service, lue sans verrou.
type Live struct{ cur atomic.Pointer[Config] }

// Get renvoie la version en service.
func (l *Live) Get() Config {
	return *l.cur.Load()
}

// Apply installe une nouvelle version, si elle est valide et plus
// récente.
func (l *Live) Apply(next Config) error {
	if old := l.cur.Load(); old != nil && next.Version <= old.Version {
		return fmt.Errorf("version %d ignorée", next.Version) // ①
	}
	if err := next.Validate(); err != nil { // ② la précédente reste
		return fmt.Errorf("version %d refusée : %w", next.Version, err)
	}
	l.cur.Store(&next) // ③ prise en compte sans redémarrage
	return nil
}

// Poll relit le magasin à intervalle régulier.
func (l *Live) Poll(fetch func() (Config, error), every time.Duration,
	stop <-chan struct{}, log func(string)) {
	t := time.NewTicker(every)
	defer t.Stop()
	for {
		select {
		case <-stop:
			return
		case <-t.C:
			c, err := fetch()
			if err == nil {
				err = l.Apply(c)
			}
			if err != nil {
				log(err.Error()) // ④ magasin absent : on garde l'actuelle
			}
		}
	}
}
