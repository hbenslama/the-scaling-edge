package leader_test

import (
	"fmt"
	"time"

	"github.com/hbenslama/the-scaling-edge/p067-election-chef"
)

func Example() {
	var lease leader.Lease
	var store leader.Store
	t0 := time.Unix(0, 0)
	ttl := 10 * time.Second

	ta, _ := lease.TryAcquire("api-a", t0, ttl)
	_, ok := lease.TryAcquire("api-b", t0.Add(time.Second), ttl)
	fmt.Println("a chef, jeton", ta, "| b refusé :", !ok)

	// api-a se fige 15 s (pause du ramasse-miettes) ; son bail expire.
	tb, _ := lease.TryAcquire("api-b", t0.Add(12*time.Second), ttl)
	fmt.Println("b chef, jeton", tb, "| relances :",
		store.Write(tb, "relances envoyées par b"))
	fmt.Println("a se réveille :", store.Write(ta, "relances envoyées par a"))
	// Output:
	// a chef, jeton 1 | b refusé : true
	// b chef, jeton 2 | relances : <nil>
	// a se réveille : jeton périmé
}
