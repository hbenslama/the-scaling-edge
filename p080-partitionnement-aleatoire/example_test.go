package shuffle_test

import (
	"fmt"

	"github.com/hbenslama/the-scaling-edge/p080-partitionnement-aleatoire"
)

func Example() {
	bad := shuffle.Shard("org-666", 8, 2)
	down := 0
	for i := range 2800 {
		s := shuffle.Shard(fmt.Sprint("org-", i), 8, 2)
		if shuffle.FullyShared(bad, s) {
			down++
		}
	}
	fmt.Println("serveurs de org-666 :", bad)
	fmt.Println("organisateurs indisponibles :", down, "sur 2800")
	// Output:
	// serveurs de org-666 : [0 3]
	// organisateurs indisponibles : 94 sur 2800
}
