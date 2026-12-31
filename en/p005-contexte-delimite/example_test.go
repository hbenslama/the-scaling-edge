package acl_test

import (
	"fmt"

	acl "github.com/hbenslama/the-scaling-edge/en/p005-contexte-delimite"
)

func Example() {
	e := acl.CatalogEvent{
		ID: "e42", Title: "Jazz Night", Artists: []string{"Trio K"},
		StartsAt: "2027-03-12T20:30:00+01:00", VenueID: "v7",
		Capacity: 800,
	}
	s, err := acl.ToShow(e)
	fmt.Println(s.ShowID, s.Opens.Format("15:04 MST"), s.SeatsLeft, err)

	_, err = acl.ToShow(acl.CatalogEvent{ID: "e43", StartsAt: "tomorrow"})
	fmt.Println(err)
	// Output:
	// show-e42 19:30 UTC 800 <nil>
	// acl: event cannot be sold: date "tomorrow"
}
