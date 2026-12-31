package fitness_test

import (
	"fmt"
	"strings"

	"github.com/hbenslama/the-scaling-edge/en/p120-adr-conformite"
)

func Example() {
	imports := map[string][]string{ // read by go list -deps
		"scena/domain/ticket":  {"scena/infra/postgres"},
		"scena/domain/payment": {"scena/domain/ticket"},
		"scena/api":            {"scena/domain/ticket"},
		"scena/infra/postgres": {"scena/domain/payment"},
	}
	rules := []fitness.Rule{
		{From: "scena/domain", To: "scena/infra", ADR: "ADR-007"},
		{From: "scena/domain", To: "scena/api", ADR: "ADR-007"},
	}
	for _, v := range fitness.Check(imports, rules) {
		fmt.Println("violation:", v)
	}
	fmt.Println("cycle:")
	fmt.Println(strings.Join(fitness.Cycle(imports), "\n"))
	// Output:
	// violation: scena/domain/ticket imports scena/infra/postgres (ADR-007)
	// cycle:
	// scena/domain/ticket
	// scena/infra/postgres
	// scena/domain/payment
	// scena/domain/ticket
}
