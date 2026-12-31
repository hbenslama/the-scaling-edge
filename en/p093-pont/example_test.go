package bridge_test

import (
	"fmt"

	b "github.com/hbenslama/the-scaling-edge/en/p093-pont"
)

func Example() {
	for _, tier := range []string{"free", "pro", "enterprise"} {
		fmt.Printf("%-10s", tier)
		for _, l := range []b.Layer{b.Front, b.Compute, b.Data, b.Keys} {
			fmt.Printf(" %s=%s", l, b.Resolve(tier, l))
		}
		fmt.Println()
	}
	// Output:
	// free       front=pool compute=pool data=pool keys=pool
	// pro        front=pool compute=pool data=pool keys=silo
	// enterprise front=pool compute=silo data=silo keys=silo
}
