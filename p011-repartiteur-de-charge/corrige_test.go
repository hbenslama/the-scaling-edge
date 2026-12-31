package lb

import (
	"math/rand/v2"
	"testing"
)

// Corrigé de l'exercice de la fiche P011. Énoncé et explication :
// corriges/, à la racine du dépôt.

// simulate : 100 requêtes par tic de 100 ms, quatre instances, dont une dix fois plus lente.
func simulate(pick func(queue []int, n int) int) []int {
	perTick := []int{40, 40, 40, 4} // requêtes servies par tic
	queue := make([]int, 4)
	n := 0
	for range 100 {
		for range 100 {
			queue[pick(queue, n)]++
			n++
		}
		for i := range queue {
			queue[i] = max(0, queue[i]-perTick[i])
		}
	}
	return queue
}

func TestRoundRobinOverloadsTheSlowInstance(t *testing.T) {
	rr := simulate(func(_ []int, n int) int { return n % 4 })
	rng := rand.New(rand.NewPCG(1, 2))
	p2c := simulate(func(q []int, _ int) int {
		a := rng.IntN(4)
		b := (a + 1 + rng.IntN(3)) % 4 // deux instances différentes
		if q[b] < q[a] {
			return b
		}
		return a
	})
	t.Log("files, tourniquet:", rr, "deux choix:", p2c)
	if rr[3] != 2100 { // (25 - 4) x 100 tics
		t.Fatalf("tourniquet: %v", rr)
	}
	if p2c[3] > 100 {
		t.Fatalf("deux choix: %v", p2c)
	}
}
