package configuration

import (
	"fmt"
	"testing"
	"time"
)

// Solution to the exercise of entry P118. Statement and explanation:
// solutions/, at the root of the repository.

// Guarded watches errors after each version and goes back to the previous one if they rise.
type Guarded struct {
	Live
	good    Config // last healthy version
	bad     map[int]bool
	base    float64
	applied time.Time
}

func (g *Guarded) Try(next Config, errRate float64, now time.Time) error {
	if g.bad[next.Version] {
		return fmt.Errorf("version %d already withdrawn", next.Version) // otherwise Poll would set it again each round
	}
	prev := g.cur.Load()
	if err := g.Apply(next); err != nil {
		return err
	}
	if prev != nil {
		g.good = *prev
	}
	g.base, g.applied = errRate, now
	return nil
}

func (g *Guarded) Check(errRate float64, now time.Time) bool {
	if now.Sub(g.applied) > 10*time.Minute || errRate <= g.base+0.01 {
		return false // after ten minutes, the version is no longer a suspect
	}
	g.bad[g.Get().Version] = true
	good := g.good
	g.cur.Store(&good)
	return true
}

func TestAutomaticRollback(t *testing.T) {
	now := time.Unix(0, 0)
	g := &Guarded{bad: map[int]bool{}}
	g.Try(Config{Version: 7, TimeoutMs: 300}, 0.002, now)
	now = now.Add(time.Hour)
	g.Try(Config{Version: 8, TimeoutMs: 60}, 0.002, now)
	if g.Check(0.004, now.Add(time.Minute)) {
		t.Fatal("rise too small")
	}
	if !g.Check(0.08, now.Add(2*time.Minute)) || g.Get().Version != 7 {
		t.Fatalf("%+v", g.Get())
	}
	if g.Try(Config{Version: 8, TimeoutMs: 60}, 0.002, now) == nil {
		t.Fatal("version 8 must not come back")
	}
	if err := g.Try(Config{Version: 9, TimeoutMs: 250}, 0.002, now); err != nil {
		t.Fatal(err)
	}
}
