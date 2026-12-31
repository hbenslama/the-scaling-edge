package multiaz_test

import (
	"fmt"

	"github.com/hbenslama/the-scaling-edge/p071-multizone"
)

func Example() {
	fmt.Println("par zone :", multiaz.PerZone(9000, 3), "req/s")

	r := multiaz.NewRouter("eu-west-3a", "eu-west-3b", "eu-west-3c")
	r.SetHealthy("eu-west-3a", false) // perte d'une zone
	count := map[string]int{}
	for i := range 9000 {
		count[r.Route(fmt.Sprint("req-", i))]++
	}
	fmt.Println("3a :", count["eu-west-3a"], "| 3b + 3c :",
		count["eu-west-3b"]+count["eu-west-3c"])
	// Output:
	// par zone : 4500 req/s
	// 3a : 0 | 3b + 3c : 9000
}
