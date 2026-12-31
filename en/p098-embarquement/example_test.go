package onboarding_test

import (
	"errors"
	"fmt"

	ob "github.com/hbenslama/the-scaling-edge/en/p098-embarquement"
)

func Example() {
	calls := map[string]int{}
	dnsDown := true
	step := func(name string) ob.Step {
		return ob.Step{Name: name, Do: func(t string) error {
			calls[name]++
			if name == "domain" && dnsDown {
				return errors.New("DNS unavailable")
			}
			return nil
		}}
	}
	steps := []ob.Step{step("account"), step("placement"), step("domain"),
		step("administrator"), step("plan")}
	j := ob.Journal{}

	fmt.Println(ob.Run("festival-nancy", steps, j))
	dnsDown = false
	fmt.Println(ob.Run("festival-nancy", steps, j)) // rerun
	fmt.Println(calls)
	// Output:
	// festival-nancy: step "domain": DNS unavailable
	// <nil>
	// map[account:1 administrator:1 domain:2 placement:1 plan:1]
}
