package iac_test

import (
	"fmt"

	"github.com/hbenslama/the-scaling-edge/p106-iac"
)

func Example() {
	want := map[string]iac.Resource{ // dans le dépôt, relu en revue
		"base/billets":   {"taille": "medium", "zones": "2"},
		"bucket/pdf":     {"versionnage": "oui"},
		"cache/sessions": {"taille": "small"},
	}
	have := map[string]iac.Resource{ // lu chez le fournisseur
		"base/billets": {"taille": "small", "zones": "2"},
		"bucket/pdf":   {"versionnage": "oui"},
		"vm/test-paul": {"taille": "large"},
	}
	for _, l := range iac.Plan(want, have) {
		fmt.Println(l)
	}
	// Output:
	// ~ modifier base/billets taille : small, puis medium
	// + créer cache/sessions
	// - supprimer vm/test-paul
}
