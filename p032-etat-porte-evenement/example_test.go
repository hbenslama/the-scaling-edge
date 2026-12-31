package replica_test

import (
	"fmt"

	"github.com/hbenslama/the-scaling-edge/p032-etat-porte-evenement"
)

func Example() {
	tickets := replica.New()
	// Le catalogue publie l'état complet à chaque changement.
	tickets.Apply(replica.EventChanged{EventID: "e42", Title: "Nuit du jazz",
		StartsAt: "2027-03-12T19:30:00Z", Capacity: 800, Version: 1})
	tickets.Apply(replica.EventChanged{EventID: "e42", Title: "Nuit du jazz",
		StartsAt: "2027-03-12T20:00:00Z", Capacity: 950, Version: 2})

	// Le catalogue est arrêté pour maintenance : la billetterie vend.
	e, err := tickets.Get("e42")
	fmt.Println(e.Title, e.StartsAt, e.Capacity, err)
	// Output: Nuit du jazz 2027-03-12T20:00:00Z 950 <nil>
}
