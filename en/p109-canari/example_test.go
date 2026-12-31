package canary_test

import (
	"fmt"

	"github.com/hbenslama/the-scaling-edge/en/p109-canari"
)

func Example() {
	steps := []uint32{1, 5, 25, 50, 100}
	base := canary.Stats{Requests: 90000, Errors: 270, P99ms: 180}
	measured := map[uint32]canary.Stats{ // measurements of each step
		1:  {Requests: 900, Errors: 3, P99ms: 182},
		5:  {Requests: 4500, Errors: 14, P99ms: 185},
		25: {Requests: 22000, Errors: 530, P99ms: 190},
	}
	for _, p := range steps {
		if err := canary.Judge(base, measured[p], 0.005, 1.2); err != nil {
			fmt.Printf("step %d%%: stop, %v; back to 0%%\n", p, err)
			break
		}
		fmt.Printf("step %d%%: healthy\n", p)
	}
	n := 0
	for i := range 10000 {
		if canary.InCanary(fmt.Sprintf("client-%d", i), 5) {
			n++
		}
	}
	fmt.Printf("customers in the canary at 5%%: %d out of 10000\n", n)
	// Output:
	// step 1%: healthy
	// step 5%: healthy
	// step 25%: stop, errors 2.4% vs 0.3%; back to 0%
	// customers in the canary at 5%: 503 out of 10000
}
