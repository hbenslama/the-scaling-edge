package flags_test

import (
	"fmt"

	"github.com/hbenslama/the-scaling-edge/en/p099-drapeaux"
)

func Example() {
	f := flags.Flag{
		Name:    "new-payment",
		Tenants: map[string]bool{"city-of-paris": true},
		Percent: 10,
	}
	on := 0
	for i := range 10_000 {
		c := flags.Context{Tenant: "lyon", User: fmt.Sprint("u-", i)}
		if f.On(c) {
			on++
		}
	}
	fmt.Println("lyon:", on, "users out of 10000")
	paris := flags.Context{Tenant: "city-of-paris", User: "u-1"}
	fmt.Println("city of paris:", f.On(paris))
	f.Killed = true // an incident: cut off in one second
	fmt.Println("after the cut:", f.On(paris))
	// Output:
	// lyon: 988 users out of 10000
	// city of paris: true
	// after the cut: false
}
