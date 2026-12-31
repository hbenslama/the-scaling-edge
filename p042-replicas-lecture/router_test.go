package replicas

import (
	"testing"
	"time"
)

func TestRead(t *testing.T) {
	lag := 200 * time.Millisecond
	r := &Router{Primary: "p", Replicas: []string{"r1", "r2"},
		Lag: func() time.Duration { return lag }, MaxLag: 5 * time.Second}
	now := time.Unix(100, 0)
	if r.Read(time.Time{}, now) == "p" {
		t.Fatal("lecture anonyme sur la principale")
	}
	if r.Read(now.Add(-100*time.Millisecond), now) != "p" {
		t.Fatal("écriture récente lue sur réplica")
	}
	if r.Read(now.Add(-time.Second), now) == "p" {
		t.Fatal("écriture ancienne envoyée à la principale")
	}
	lag = 10 * time.Second
	if r.Read(time.Time{}, now) != "p" {
		t.Fatal("réplica trop en retard utilisé")
	}
	seen := map[string]bool{}
	lag = 0
	for range 10 {
		seen[r.Read(time.Time{}, now)] = true
	}
	if !seen["r1"] || !seen["r2"] {
		t.Fatal(seen)
	}
}
