package silo_test

import (
	"fmt"

	"github.com/hbenslama/the-scaling-edge/p091-silo"
)

func Example() {
	s, _ := silo.Provision("ville-de-lyon", "eu-west-3")
	fmt.Println(s.Account, "|", s.Database, "|", s.Cluster, "|", s.Key)
	fmt.Println("coût fixe :", s.MonthlyFixed, "€ par mois")
	_, err := silo.Provision("Ville de Lyon!", "eu-west-3")
	fmt.Println(err)
	// Output:
	// scena-ville-de-lyon | scena-ville-de-lyon-db | scena-ville-de-lyon-eu-west-3 | alias/scena-ville-de-lyon
	// coût fixe : 1800 € par mois
	// identifiant invalide : "Ville de Lyon!"
}
