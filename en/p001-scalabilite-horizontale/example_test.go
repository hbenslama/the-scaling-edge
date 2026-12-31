package scaleout_test

import (
	"fmt"

	scaleout "github.com/hbenslama/the-scaling-edge/en/p001-scalabilite-horizontale"
)

func Example() {
	// Scena: 800 req/s per instance, coefficients measured by a load
	// test at 1, 2, 4, 8 and 16 instances, 25% headroom, 2 spares.
	fmt.Println(scaleout.Plan(6000, 800, 0.03, 0.0005, 0.25, 2))
	fmt.Println(scaleout.Plan(12000, 800, 0.03, 0.0005, 0.25, 2))
	// After moving the shared counter off the critical path:
	fmt.Println(scaleout.Plan(12000, 800, 0.01, 0.0001, 0.25, 2))
	// Output:
	// 18 <nil>
	// 0 scaleout: target out of reach
	// 29 <nil>
}
