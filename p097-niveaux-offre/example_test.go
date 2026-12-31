package tiers_test

import (
	"fmt"

	"github.com/hbenslama/the-scaling-edge/p097-niveaux-offre"
)

func Example() {
	fmt.Println(tiers.CheckExport("gratuit", 1))
	fmt.Println(tiers.CheckExport("pro", 1))
	fmt.Println(tiers.CheckExport("inconnue", 1))
	// Output:
	// limite de l'offre gratuit atteinte : exports simultanés = 1
	// <nil>
	// limite de l'offre gratuit atteinte : exports simultanés = 1
}
