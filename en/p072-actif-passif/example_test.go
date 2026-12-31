package activepassive_test

import (
	"fmt"

	ap "github.com/hbenslama/the-scaling-edge/en/p072-actif-passif"
)

func Example() {
	f := &ap.Failover{Active: "eu-west-3", Standby: "eu-central-1",
		Threshold: 3, Manual: true}
	for _, ok := range []bool{false, true, false, false, false} {
		f.Observe(ok)
	}
	fmt.Println("active:", f.Active, "| failover proposed:", f.Pending)
	f.Promote() // on-call approves
	fmt.Println("active:", f.Active)
	// Output:
	// active: eu-west-3 | failover proposed: true
	// active: eu-central-1
}
