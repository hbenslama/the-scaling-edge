package flight

import (
	"math"
	"math/rand/v2"
	"testing"
	"time"
)

// Corrigé de l'exercice de la fiche P057. Énoncé et explication :
// corriges/, à la racine du dépôt.

// Early décide de recharger avant l'expiration, d'autant plus souvent qu'elle approche
// (XFetch). cost est la durée d'un chargement, r un tirage dans ]0, 1].
func Early(now, expires time.Time, cost time.Duration, r float64) bool {
	return now.Add(time.Duration(float64(cost) * -math.Log(r))).After(expires)
}

func TestEarlyRefresh(t *testing.T) {
	rng := rand.New(rand.NewPCG(1, 2))
	exp := time.Unix(1000, 0)
	share := func(left time.Duration) int { // lecteurs sur 10 000 qui rechargent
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
