package onboarding_test

import (
	"errors"
	"fmt"

	ob "github.com/hbenslama/the-scaling-edge/p098-embarquement"
)

func Example() {
	calls := map[string]int{}
	dnsDown := true
	step := func(name string) ob.Step {
		return ob.Step{Name: name, Do: func(t string) error {
			calls[name]++
			if name == "domaine" && dnsDown {
				return errors.New("DNS indisponible")
			}
			return nil
		}}
	}
	steps := []ob.Step{step("compte"), step("placement"), step("domaine"),
		step("administrateur"), step("offre")}
	j := ob.Journal{}

	fmt.Println(ob.Run("festival-nancy", steps, j))
	dnsDown = false
	fmt.Println(ob.Run("festival-nancy", steps, j)) // relance
	fmt.Println(calls)
	// Output:
	// festival-nancy : étape « domaine » : DNS indisponible
	// <nil>
	// map[administrateur:1 compte:1 domaine:2 offre:1 placement:1]
}
