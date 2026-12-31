package conformite_test

import (
	"fmt"
	"strings"

	"github.com/hbenslama/the-scaling-edge/p120-adr-conformite"
)

func Example() {
	imports := map[string][]string{ // lu par go list -deps
		"scena/domaine/billet":   {"scena/infra/postgres"},
		"scena/domaine/paiement": {"scena/domaine/billet"},
		"scena/api":              {"scena/domaine/billet"},
		"scena/infra/postgres":   {"scena/domaine/paiement"},
	}
	rules := []conformite.Rule{
		{From: "scena/domaine", To: "scena/infra", ADR: "ADR-007"},
		{From: "scena/domaine", To: "scena/api", ADR: "ADR-007"},
	}
	for _, v := range conformite.Check(imports, rules) {
		fmt.Println("violation :", v)
	}
	fmt.Println("cycle :")
	fmt.Println(strings.Join(conformite.Cycle(imports), "\n"))
	// Output:
	// violation : scena/domaine/billet importe scena/infra/postgres (ADR-007)
	// cycle :
	// scena/domaine/billet
	// scena/infra/postgres
	// scena/domaine/paiement
	// scena/domaine/billet
}
