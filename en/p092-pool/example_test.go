package pool_test

import (
	"fmt"

	"github.com/hbenslama/the-scaling-edge/en/p092-pool"
)

func Example() {
	var ts []pool.Tenant
	for i := range 400 { // 400 small venues and associations
		id := fmt.Sprint("org-", i)
		ts = append(ts, pool.Tenant{ID: id, Load: 20 + i%60})
	}
	pools := pool.Pack(ts, 5000)
	fmt.Println("400 organizers in", len(pools), "pools")
	fmt.Println("as silos, it would take 400 stacks")
	// Output:
	// 400 organizers in 4 pools
	// as silos, it would take 400 stacks
}
