package lb

import (
	"math/rand/v2"
	"testing"
)

// Solution to the exercise of entry P011. Statement and explanation:
// solutions/, at the root of the repository.

// simulate : 100 requests per 100 ms tick, four instances, one of them ten times slower.
func simulate(pick func(queue []int, n int) int) []int {
	perTick := []int{40, 40, 40, 4} // requests served per tick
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
		b := (a + 1 + rng.IntN(3)) % 4 // two different instances
		if q[b] < q[a] {
			return b
		}
		return a
	})
	t.Log("queues, round robin:", rr, "two choices:", p2c)
	if rr[3] != 2100 { // (25 - 4) x 100 ticks
		t.Fatalf("round robin: %v", rr)
	}
	if p2c[3] > 100 {
		t.Fatalf("two choices: %v", p2c)
	}
}
