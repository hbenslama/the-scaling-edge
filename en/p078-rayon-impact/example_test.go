package blast_test

import (
	"fmt"

	"github.com/hbenslama/the-scaling-edge/en/p078-rayon-impact"
)

func Example() {
	waves := []blast.Wave{
		{"one instance", 0.001}, {"one cell in Paris", 0.05},
		{"Paris region", 0.45}, {"Montreal region", 0.5},
	}
	badConfig := true
	healthy := func(blast.Wave) bool { return !badConfig }
	noop := func(blast.Wave) {}

	res, touched := blast.Rollout(waves, noop, noop, healthy)
	pct := fmt.Sprintf("%.1f%%", touched*100)
	fmt.Println(res+",", pct, "of traffic affected")
	// Output:
	// stopped at "one instance", 0.1% of traffic affected
}
