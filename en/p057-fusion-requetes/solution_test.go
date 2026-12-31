package flight

import (
	"math"
	"math/rand/v2"
	"testing"
	"time"
)

// Solution to the exercise of entry P057. Statement and explanation:
// solutions/, at the root of the repository.

// Early decides to reload before expiry, more and more often as it gets closer
// (XFetch). cost is the duration of one load, r a draw in (0, 1].
func Early(now, expires time.Time, cost time.Duration, r float64) bool {
	return now.Add(time.Duration(float64(cost) * -math.Log(r))).After(expires)
}

func TestEarlyRefresh(t *testing.T) {
	rng := rand.New(rand.NewPCG(1, 2))
	exp := time.Unix(1000, 0)
	share := func(left time.Duration) int { // readers out of 10,000 that reload
		n := 0
		for range 10_000 {
			if Early(exp.Add(-left), exp, 200*time.Millisecond, 1-rng.Float64()) {
				n++
			}
		}
		return n
	}
	far, near, last := share(5*time.Second), share(time.Second), share(200*time.Millisecond)
	t.Log(far, near, last)
	if far > 5 || near < 30 || near > 120 || last < 3000 {
		t.Fatalf("%d %d %d", far, near, last)
	}
}
