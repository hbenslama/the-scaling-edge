package indextable_test

import (
	"fmt"

	it "github.com/hbenslama/the-scaling-edge/p047-table-index"
)

func Example() {
	x := it.New()
	// Alice achète chez trois organisateurs, dans trois partitions.
	x.Add("alice@mail.fr", it.Location{Shard: 12, Order: "cmd-81"})
	x.Add("alice@mail.fr", it.Location{Shard: 305, Order: "cmd-4410"})
	x.Add("alice@mail.fr", it.Location{Shard: 12, Order: "cmd-97"})

	locs := x.Lookup("Alice@Mail.fr")
	fmt.Println(len(locs), "commandes, partitions à lire :", it.Shards(locs))
	fmt.Println("au lieu de 480 partitions")
	// Output:
	// 3 commandes, partitions à lire : [12 305]
	// au lieu de 480 partitions
}
