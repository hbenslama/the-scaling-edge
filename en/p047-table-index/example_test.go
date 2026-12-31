package indextable_test

import (
	"fmt"

	it "github.com/hbenslama/the-scaling-edge/en/p047-table-index"
)

func Example() {
	x := it.New()
	// Alice buys from three organizers, in three partitions.
	x.Add("alice@mail.fr", it.Location{Shard: 12, Order: "ord-81"})
	x.Add("alice@mail.fr", it.Location{Shard: 305, Order: "ord-4410"})
	x.Add("alice@mail.fr", it.Location{Shard: 12, Order: "ord-97"})

	locs := x.Lookup("Alice@Mail.fr")
	fmt.Println(len(locs), "orders, partitions to read:", it.Shards(locs))
	fmt.Println("instead of 480 partitions")
	// Output:
	// 3 orders, partitions to read: [12 305]
	// instead of 480 partitions
}
