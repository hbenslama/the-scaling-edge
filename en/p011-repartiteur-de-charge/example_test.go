package lb_test

import (
	"fmt"

	lb "github.com/hbenslama/the-scaling-edge/en/p011-repartiteur-de-charge"
)

func Example() {
	p := lb.NewPool("10.0.1.11:8080", "10.0.2.12:8080")
	p.MaxFails = 2

	// Instance 11 returns 502 errors: two failures and it is out.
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
	fmt.Println("next request:", addr)
	// Output: next request: 10.0.2.12:8080
}
