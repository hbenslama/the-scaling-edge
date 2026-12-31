package shuffle_test

import (
	"fmt"

	"github.com/hbenslama/the-scaling-edge/en/p080-partitionnement-aleatoire"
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
	fmt.Println("servers of org-666:", bad)
	fmt.Println("organizers unavailable:", down, "of 2800")
	// Output:
	// servers of org-666: [0 3]
	// organizers unavailable: 94 of 2800
}
