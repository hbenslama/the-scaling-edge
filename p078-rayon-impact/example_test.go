package blast_test

import (
	"fmt"
	"strings"

	"github.com/hbenslama/the-scaling-edge/p078-rayon-impact"
)

func Example() {
	waves := []blast.Wave{
		{"une instance", 0.001}, {"une cellule à Paris", 0.05},
		{"région Paris", 0.45}, {"région Montréal", 0.5},
	}
	badConfig := true
	healthy := func(blast.Wave) bool { return !badConfig }
	noop := func(blast.Wave) {}

	res, touched := blast.Rollout(waves, noop, noop, healthy)
	pct := strings.Replace(fmt.Sprintf("%.1f", touched*100), ".", ",", 1)
	fmt.Println(res+",", pct, "% du trafic touché")
	// Output:
	// arrêté à « une instance », 0,1 % du trafic touché
}
