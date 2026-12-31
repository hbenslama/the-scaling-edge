package shed_test

import (
	"fmt"

	shed "github.com/hbenslama/the-scaling-edge/p019-regulation-delestage"
)

func Example() {
	// Une instance tient 10 requêtes ; 20 % sont réservés au paiement.
	s := &shed.Shedder{Max: 10, Reserve: 0.2}
	browse, buy := 0, 0
	for range 12 { // pic : 12 consultations arrivent en même temps
		if _, ok := s.Admit(false); ok {
			browse++
		}
	}
	for range 3 { // puis 3 paiements
		if _, ok := s.Admit(true); ok {
			buy++
		}
	}
	fmt.Printf("consultations admises %d/12, paiements admis %d/3\n",
		browse, buy)
	// Output: consultations admises 8/12, paiements admis 2/3
}
