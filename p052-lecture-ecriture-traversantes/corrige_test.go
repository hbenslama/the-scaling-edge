package through

import (
	"fmt"
	"testing"
	"time"
)

// Corrigé de l'exercice de la fiche P052. Énoncé et explication :
// corriges/, à la racine du dépôt.

// TTL ajoute une expiration au cache traversant.
type TTL struct {
	*Cache
	For  time.Duration
	Now  func() time.Time
	born map[string]time.Time
}

func (c *TTL) Get(key string) (string, error) {
	c.mu.Lock()
	born, known := c.born[key]
	if known && c.Now().Sub(born) >= c.For {
		delete(c.m, key) // expirée : la lecture recharge depuis la source
		known = false
	}
	if !known {
		c.born[key] = c.Now()
	}
	c.mu.Unlock()
	return c.Cache.Get(key)
}

func TestEntriesExpire(t *testing.T) {
	now := time.Unix(0, 0)
	loads := 0
	c := &TTL{Cache: New(func(string) (string, error) { loads++; return fmt.Sprint("v", loads), nil }, nil),
		For: time.Minute, Now: func() time.Time { return now }, born: map[string]time.Time{}}
	for _, step := range []struct {
		wait time.Duration
		want string
	}{{0, "v1"}, {59 * time.Second, "v1"}, {time.Second, "v2"}, {30 * time.Second, "v2"}} {
		now = now.Add(step.wait)
		if v, _ := c.Get("k"); v != step.want {
			t.Fatalf("+%v: %s, attendu %s", step.wait, v, step.want)
		}
	}
}
