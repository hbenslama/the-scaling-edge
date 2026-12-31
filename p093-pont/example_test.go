package bridge_test

import (
	"fmt"

	b "github.com/hbenslama/the-scaling-edge/p093-pont"
)

func Example() {
	for _, tier := range []string{"gratuit", "pro", "entreprise"} {
		fmt.Printf("%-10s", tier)
		for _, l := range []b.Layer{b.Front, b.Compute, b.Data, b.Keys} {
			fmt.Printf(" %s=%s", l, b.Resolve(tier, l))
		}
		fmt.Println()
	}
	// Output:
	// gratuit    frontal=pool calcul=pool données=pool clés=pool
	// pro        frontal=pool calcul=pool données=pool clés=silo
	// entreprise frontal=pool calcul=silo données=silo clés=silo
}
