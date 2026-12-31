package pool_test

import (
	"fmt"

	"github.com/hbenslama/the-scaling-edge/p092-pool"
)

func Example() {
	var ts []pool.Tenant
	for i := range 400 { // 400 petites salles et associations
		id := fmt.Sprint("org-", i)
		ts = append(ts, pool.Tenant{ID: id, Load: 20 + i%60})
	}
	pools := pool.Pack(ts, 5000)
	fmt.Println("400 organisateurs dans", len(pools), "pools")
	fmt.Println("en silo, il faudrait 400 piles")
	// Output:
	// 400 organisateurs dans 4 pools
	// en silo, il faudrait 400 piles
}
