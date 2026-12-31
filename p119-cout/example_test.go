package cout_test

import (
	"fmt"

	"github.com/hbenslama/the-scaling-edge/p119-cout"
)

func Example() {
	nov := []cout.Line{
		{Service: "api-billets", Euros: 9200},
		{Service: "journaux", Euros: 7400}, // DEBUG resté actif
		{Service: "base", Euros: 6100},
		{Service: "pdf", Euros: 900},
		{Euros: 5100}, // machines de test oubliées
	}
	for _, l := range cout.Report(nov, 1_060_000) {
		fmt.Println(l)
	}
	msg, alert := cout.Drift(20_800, 28_700, 1_000_000, 1_060_000)
	fmt.Println(msg, "; alerte :", alert)
	// Output:
	// total 28700 €, 27.08 € pour 1000 commandes
	// api-billets        9200 €  32 %
	// journaux           7400 €  26 %
	// base               6100 €  21 %
	// (non étiqueté)     5100 €  18 %
	// pdf                 900 €   3 %
	// coût +38 %, usage +6 % ; alerte : true
}
