package metering_test

import (
	"fmt"

	"github.com/hbenslama/the-scaling-edge/p100-mesure-tenant"
)

func Example() {
	var m metering.Meter
	m.Record("ville-de-paris", "cpu-s", 400_000)
	m.Record("grand-festival", "cpu-s", 1_500_000)
	m.Record("petite-salle", "cpu-s", 100_000)

	revenue := map[string]float64{
		"ville-de-paris": 6000, "grand-festival": 990, "petite-salle": 49,
	}
	for _, l := range m.Margins("cpu-s", 4000, revenue) {
		fmt.Printf("%-15s coût %5.0f €, recette %5.0f €, marge %6.0f €\n",
			l.Tenant, l.Cost, l.Revenue, l.Revenue-l.Cost)
	}
	// Output:
	// grand-festival  coût  3000 €, recette   990 €, marge  -2010 €
	// petite-salle    coût   200 €, recette    49 €, marge   -151 €
	// ville-de-paris  coût   800 €, recette  6000 €, marge   5200 €
}
