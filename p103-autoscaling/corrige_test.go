package autoscaling

import (
	"math"
	"testing"
	"time"
)

// Corrigé de l'exercice de la fiche P103. Énoncé et explication :
// corriges/, à la racine du dépôt.

// ForQueue : assez d'instances pour vider la file dans le délai promis.
func ForQueue(waiting int, perInstance float64, within time.Duration) int {
	return int(math.Ceil(float64(waiting) / (perInstance * within.Seconds())))
}

func TestTheLargestSignalWins(t *testing.T) {
	desired := func(waiting int, cpu float64) int {
		p := &Policy{Target: 0.6, Min: 2, Max: 50, Window: 1}
		return min(p.Max, max(p.Desired(10, cpu), ForQueue(waiting, 5, time.Minute)))
	}
	for _, c := range []struct {
		waiting int
		cpu     float64
		want    int
	}{
		{9_000, 0.20, 30},   // consommateurs qui attendent un tiers : CPU bas, file longue
		{0, 0.90, 15},       // l'inverse
		{0, 0.10, 2},        // plancher
		{900_000, 0.20, 50}, // plafond, qui protège la base
	} {
		if got := desired(c.waiting, c.cpu); got != c.want {
			t.Errorf("%d messages, CPU %.0f %%: %d", c.waiting, 100*c.cpu, got)
		}
	}
}
