package flags_test

import (
	"fmt"

	"github.com/hbenslama/the-scaling-edge/p099-drapeaux"
)

func Example() {
	f := flags.Flag{
		Name:    "nouveau-paiement",
		Tenants: map[string]bool{"ville-de-paris": true},
		Percent: 10,
	}
	on := 0
	for i := range 10_000 {
		c := flags.Context{Tenant: "lyon", User: fmt.Sprint("u-", i)}
		if f.On(c) {
			on++
		}
	}
	fmt.Println("lyon :", on, "utilisateurs sur 10000")
	paris := flags.Context{Tenant: "ville-de-paris", User: "u-1"}
	fmt.Println("ville de paris :", f.On(paris))
	f.Killed = true // un incident : coupure en une seconde
	fmt.Println("après coupure :", f.On(paris))
	// Output:
	// lyon : 996 utilisateurs sur 10000
	// ville de paris : true
	// après coupure : false
}
