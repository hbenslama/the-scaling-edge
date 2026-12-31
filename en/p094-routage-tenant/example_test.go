package routing_test

import (
	"fmt"

	"github.com/hbenslama/the-scaling-edge/en/p094-routage-tenant"
)

func Example() {
	var d routing.Directory
	put := func(t, r, target string) {
		d.Set(routing.Placement{Tenant: t, Region: r, Target: target})
	}
	put("lyon", "eu-west-3", "cell-eu-2")
	put("montreal-jazz", "ca-central-1", "cell-ca-1")
	put("city-of-paris", "eu-west-3", "silo-city-of-paris")

	for _, h := range []string{"lyon.scena.app", "city-of-paris.scena.app",
		"unknown.scena.app"} {
		p, err := d.Resolve(h)
		if err != nil {
			fmt.Println(h, ":", err)
			continue
		}
		fmt.Println(h, ":", p.Target)
	}
	put("lyon", "eu-west-3", "cell-eu-3") // customer migration
	p, _ := d.Resolve("lyon.scena.app")
	fmt.Println("after migration:", p.Target)
	// Output:
	// lyon.scena.app : cell-eu-2
	// city-of-paris.scena.app : silo-city-of-paris
	// unknown.scena.app : unknown customer
	// after migration: cell-eu-3
}
