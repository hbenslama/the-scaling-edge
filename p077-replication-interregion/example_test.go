package replication_test

import (
	"fmt"

	"github.com/hbenslama/the-scaling-edge/p077-replication-interregion"
)

func Example() {
	p := &replication.Pair{MaxLag: 50}
	for range 1000 {
		p.Write()
		p.Ship(1)
	}
	for range 120 { // la liaison transatlantique ralentit
		p.Write()
	}
	p.Ship(40)
	lag, alert := p.Lag()
	fmt.Println("retard :", lag, "écritures | alerte :", alert)
	fmt.Println("bascule : écritures à réconcilier :", p.Failover())
	// Output:
	// retard : 80 écritures | alerte : true
	// bascule : écritures à réconcilier : 80
}
