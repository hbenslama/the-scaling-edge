package routing_test

import (
	"fmt"

	"github.com/hbenslama/the-scaling-edge/p094-routage-tenant"
)

func Example() {
	var d routing.Directory
	put := func(t, r, target string) {
		d.Set(routing.Placement{Tenant: t, Region: r, Target: target})
	}
	put("lyon", "eu-west-3", "cellule-eu-2")
	put("montreal-jazz", "ca-central-1", "cellule-ca-1")
	put("ville-de-paris", "eu-west-3", "silo-ville-de-paris")

	for _, h := range []string{"lyon.scena.app", "ville-de-paris.scena.app",
		"inconnu.scena.app"} {
		p, err := d.Resolve(h)
		if err != nil {
			fmt.Println(h, ":", err)
			continue
		}
		fmt.Println(h, ":", p.Target)
	}
	put("lyon", "eu-west-3", "cellule-eu-3") // migration du client
	p, _ := d.Resolve("lyon.scena.app")
	fmt.Println("après migration :", p.Target)
	// Output:
	// lyon.scena.app : cellule-eu-2
	// ville-de-paris.scena.app : silo-ville-de-paris
	// inconnu.scena.app : client inconnu
	// après migration : cellule-eu-3
}
