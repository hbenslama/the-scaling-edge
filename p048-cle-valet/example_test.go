package valet_test

import (
	"fmt"
	"time"

	"github.com/hbenslama/the-scaling-edge/p048-cle-valet"
)

func Example() {
	s := valet.NewSigner([]byte("secret-du-stockage"))
	now := time.Unix(1_800_000_000, 0)
	u := s.Grant("PUT", "/affiches/e42.jpg", 5*time.Minute, now)

	fmt.Println("dépôt :", s.Check("PUT", u, now.Add(time.Minute)))
	fmt.Println("lecture :", s.Check("GET", u, now.Add(time.Minute)))
	fmt.Println("plus tard :", s.Check("PUT", u, now.Add(time.Hour)))
	// Output:
	// dépôt : <nil>
	// lecture : signature invalide
	// plus tard : clé expirée
}
