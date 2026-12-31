package dlq

import (
	"math/rand/v2"
	"testing"
	"time"
)

// Solution to the exercise of entry P029. Statement and explanation:
// solutions/, at the root of the repository.

// Jittered spreads the backoff between 50% and 150%; r is drawn in [0, 1).
func Jittered(attempts int, base, max time.Duration, r float64) time.Duration {
	return time.Duration(float64(Backoff(attempts, base, max)) * (0.5 + r))
}

func TestJitterSpreadsRetries(t *testing.T) {
	rng := rand.New(rand.NewPCG(1, 2))
	seen := map[time.Duration]int{}
	for range 1000 { // a thousand messages fail at the same instant
		d := Jittered(3, time.Second, time.Minute, rng.Float64())
		if d < 2*time.Second || d >= 6*time.Second {
			t.Fatal(d)
		}
		seen[d.Truncate(500*time.Millisecond)]++
	}
	for slot, n := range seen {
		if n > 200 { // without jitter, all thousand would share one slot
			t.Fatalf("%v: %d", slot, n)
		}
	}
}
