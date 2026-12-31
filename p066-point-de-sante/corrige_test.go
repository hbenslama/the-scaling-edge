package health

import (
	"context"
	"maps"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

// Corrigé de l'exercice de la fiche P066. Énoncé et explication :
// corriges/, à la racine du dépôt.

// Cached répond depuis le dernier résultat pendant For.
type Cached struct {
	C    *Checker
	For  time.Duration
	Now  func() time.Time
	mu   sync.Mutex
	at   time.Time
	last map[string]string
	ok   bool
}

func (c *Cached) Ready(ctx context.Context) (map[string]string, bool) {
	c.mu.Lock() // les sondes simultanées attendent la même vérification
	defer c.mu.Unlock()
	if c.last == nil || c.Now().Sub(c.at) >= c.For {
		c.last, c.ok = c.C.Ready(ctx)
		c.at = c.Now()
	}
	return maps.Clone(c.last), c.ok
}

func TestProbesDoNotHammerTheDatabase(t *testing.T) {
	now := time.Unix(0, 0)
	var calls atomic.Int32
	c := &Cached{For: 2 * time.Second, Now: func() time.Time { return now },
		C: &Checker{Timeout: time.Second, Checks: map[string]Check{
			"db": func(context.Context) error { calls.Add(1); return nil }}}}
	for range 50 {
		if _, ok := c.Ready(context.Background()); !ok {
			t.Fatal("ko")
		}
	}
	now = now.Add(2 * time.Second)
	c.Ready(context.Background())
	if calls.Load() != 2 {
		t.Fatalf("%d vérifications", calls.Load())
	}
}
