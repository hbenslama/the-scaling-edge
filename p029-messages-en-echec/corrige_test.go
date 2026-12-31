package dlq

import (
	"math/rand/v2"
	"testing"
	"time"
)

// Corrigé de l'exercice de la fiche P029. Énoncé et explication :
// corriges/, à la racine du dépôt.

// Jittered étale le recul entre 50 % et 150 % ; r est tiré dans [0, 1[.
func Jittered(attempts int, base, max time.Duration, r float64) time.Duration {
	return time.Duration(float64(Backoff(attempts, base, max)) * (0.5 + r))
}

func TestJitterSpreadsRetries(t *testing.T) {
	rng := rand.New(rand.NewPCG(1, 2))
	seen := map[time.Duration]int{}
	for range 1000 { // mille messages échouent au même instant
		d := Jittered(3, time.Second, time.Minute, rng.Float64())
		if d < 2*time.Second || d >= 6*time.Second {
			t.Fatal(d)
		}
		seen[d.Truncate(500*time.Millisecond)]++
	}
	for slot, n := range seen {
		if n > 200 { // sans gigue, les mille seraient dans la même case
			t.Fatalf("%v: %d", slot, n)
		}
	}
}
