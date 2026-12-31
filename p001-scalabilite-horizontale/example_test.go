package scaleout_test

import (
	"fmt"

	scaleout "github.com/hbenslama/the-scaling-edge/p001-scalabilite-horizontale"
)

func Example() {
	// Scena : 800 req/s par instance, coefficients mesurés par un test de
	// charge à 1, 2, 4, 8 et 16 instances, 25 % de marge, 2 de secours.
	fmt.Println(scaleout.Plan(6000, 800, 0.03, 0.0005, 0.25, 2))
	fmt.Println(scaleout.Plan(12000, 800, 0.03, 0.0005, 0.25, 2))
	// Après avoir sorti le compteur partagé du chemin critique :
	fmt.Println(scaleout.Plan(12000, 800, 0.01, 0.0001, 0.25, 2))
	// Output:
	// 18 <nil>
	// 0 scaleout: cible hors d'atteinte
	// 29 <nil>
}
