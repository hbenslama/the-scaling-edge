package activepassive_test

import (
	"fmt"

	ap "github.com/hbenslama/the-scaling-edge/p072-actif-passif"
)

func Example() {
	f := &ap.Failover{Active: "eu-west-3", Standby: "eu-central-1",
		Threshold: 3, Manual: true}
	for _, ok := range []bool{false, true, false, false, false} {
		f.Observe(ok)
	}
	fmt.Println("active :", f.Active, "| bascule proposée :", f.Pending)
	f.Promote() // l'astreinte approuve
	fmt.Println("active :", f.Active)
	// Output:
	// active : eu-west-3 | bascule proposée : true
	// active : eu-central-1
}
