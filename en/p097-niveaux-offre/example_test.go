package tiers_test

import (
	"fmt"

	"github.com/hbenslama/the-scaling-edge/en/p097-niveaux-offre"
)

func Example() {
	fmt.Println(tiers.CheckExport("free", 1))
	fmt.Println(tiers.CheckExport("pro", 1))
	fmt.Println(tiers.CheckExport("unknown", 1))
	// Output:
	// limit of plan free reached: concurrent exports = 1
	// <nil>
	// limit of plan free reached: concurrent exports = 1
}
