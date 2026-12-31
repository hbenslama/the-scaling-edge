// Package configuration implements the P118 External Configuration Store
// pattern from the book The Scaling Edge: settings live outside the image,
// versioned; each instance rereads them, validates them and keeps the last
// healthy version.
// Tested companion code: go test -race ./...
package configuration

import (
	"fmt"
	"sync/atomic"
	"time"
)

// Config: the settings read by the code.
type Config struct {
	Version   int
	TimeoutMs int
	PromoOn   bool
}

// Validate rejects a version that would break the service.
func (c Config) Validate() error {
	if c.TimeoutMs < 50 || c.TimeoutMs > 10_000 {
		return fmt.Errorf("timeout %d ms outside [50, 10000]", c.TimeoutMs)
	}
	return nil
}

// Live: the configuration in service, read without a lock.
type Live struct{ cur atomic.Pointer[Config] }

// Get returns the version in service.
func (l *Live) Get() Config {
	return *l.cur.Load()
}

// Apply installs a new version, if it is valid and newer.
func (l *Live) Apply(next Config) error {
	if old := l.cur.Load(); old != nil && next.Version <= old.Version {
		return fmt.Errorf("version %d ignored", next.Version) // ①
	}
	if err := next.Validate(); err != nil { // ② the previous one stays
		return fmt.Errorf("version %d rejected: %w", next.Version, err)
	}
	l.cur.Store(&next) // ③ taken into account without restart
	return nil
}

// Poll rereads the store at regular intervals.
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
				log(err.Error()) // ④ store missing: keep the current one
			}
		}
	}
}
