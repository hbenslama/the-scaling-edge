package noisy_test

import (
	"fmt"

	"github.com/hbenslama/the-scaling-edge/p095-voisin-bruyant"
)

func Example() {
	var q noisy.FairQueue
	for i := range 1000 { // un festival lance 1 000 exports
		q.Push("grand-festival", fmt.Sprint("export-", i))
	}
	for i := range 3 { // une petite salle en lance 3
		q.Push("petite-salle", fmt.Sprint("export-", i))
	}
	served := 0
	for {
		t, _, _ := q.Next()
		served++
		if t == "petite-salle" && served >= 6 {
			break
		}
	}
	fmt.Println("petite salle servie après", served, "travaux, pas 1003")
	// Output:
	// petite salle servie après 6 travaux, pas 1003
}
