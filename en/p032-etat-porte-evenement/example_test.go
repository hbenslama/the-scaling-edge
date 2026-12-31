package replica_test

import (
	"fmt"

	"github.com/hbenslama/the-scaling-edge/en/p032-etat-porte-evenement"
)

func Example() {
	tickets := replica.New()
	// The catalog publishes the full state on every change.
	tickets.Apply(replica.EventChanged{EventID: "e42", Title: "Jazz Night",
		StartsAt: "2027-03-12T19:30:00Z", Capacity: 800, Version: 1})
	tickets.Apply(replica.EventChanged{EventID: "e42", Title: "Jazz Night",
		StartsAt: "2027-03-12T20:00:00Z", Capacity: 950, Version: 2})

	// The catalog is down for maintenance: ticketing keeps selling.
	e, err := tickets.Get("e42")
	fmt.Println(e.Title, e.StartsAt, e.Capacity, err)
	// Output: Jazz Night 2027-03-12T20:00:00Z 950 <nil>
}
