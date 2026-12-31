package replication_test

import (
	"fmt"

	"github.com/hbenslama/the-scaling-edge/en/p077-replication-interregion"
)

func Example() {
	p := &replication.Pair{MaxLag: 50}
	for range 1000 {
		p.Write()
		p.Ship(1)
	}
	for range 120 { // the transatlantic link slows down
		p.Write()
	}
	p.Ship(40)
	lag, alert := p.Lag()
	fmt.Println("lag:", lag, "writes | alert:", alert)
	fmt.Println("failover: writes to reconcile:", p.Failover())
	// Output:
	// lag: 80 writes | alert: true
	// failover: writes to reconcile: 80
}
