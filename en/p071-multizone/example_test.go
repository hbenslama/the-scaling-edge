package multiaz_test

import (
	"fmt"

	"github.com/hbenslama/the-scaling-edge/en/p071-multizone"
)

func Example() {
	fmt.Println("per zone:", multiaz.PerZone(9000, 3), "req/s")

	r := multiaz.NewRouter("eu-west-3a", "eu-west-3b", "eu-west-3c")
	r.SetHealthy("eu-west-3a", false) // loss of one zone
	count := map[string]int{}
	for i := range 9000 {
		count[r.Route(fmt.Sprint("req-", i))]++
	}
	fmt.Println("3a:", count["eu-west-3a"], "| 3b + 3c:",
		count["eu-west-3b"]+count["eu-west-3c"])
	// Output:
	// per zone: 4500 req/s
	// 3a: 0 | 3b + 3c: 9000
}
