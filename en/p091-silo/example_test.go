package silo_test

import (
	"fmt"

	"github.com/hbenslama/the-scaling-edge/en/p091-silo"
)

func Example() {
	s, _ := silo.Provision("city-of-lyon", "eu-west-3")
	fmt.Println(s.Account, "|", s.Database, "|", s.Cluster, "|", s.Key)
	fmt.Println("fixed cost: €", s.MonthlyFixed, "per month")
	_, err := silo.Provision("City of Lyon!", "eu-west-3")
	fmt.Println(err)
	// Output:
	// scena-city-of-lyon | scena-city-of-lyon-db | scena-city-of-lyon-eu-west-3 | alias/scena-city-of-lyon
	// fixed cost: € 1800 per month
	// invalid identifier: "City of Lyon!"
}
