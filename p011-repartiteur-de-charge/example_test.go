package lb_test

import (
	"fmt"

	lb "github.com/hbenslama/the-scaling-edge/p011-repartiteur-de-charge"
)

func Example() {
	p := lb.NewPool("10.0.1.11:8080", "10.0.2.12:8080")
	p.MaxFails = 2

	// L'instance 11 renvoie des erreurs 502 : deux échecs et elle sort.
	for fails := 0; fails < 2; {
		addr, done, _ := p.Acquire()
		ok := addr != "10.0.1.11:8080"
		done(ok)
		if !ok {
			fails++
		}
	}
	addr, done, _ := p.Acquire()
	defer done(true)
	fmt.Println("requête suivante :", addr)
	// Output: requête suivante : 10.0.2.12:8080
}
