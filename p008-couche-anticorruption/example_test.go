package acl_test

import (
	"context"
	"fmt"

	acl "github.com/hbenslama/the-scaling-edge/p008-couche-anticorruption"
)

type billetel struct{}

func (billetel) Ticket(_ context.Context, n string) (
	acl.LegacyTicket, error) {
	return acl.LegacyTicket{NumBillet: n, Etat: "U", PrixCts: "3900",
		DateSeanc: "12/03/2027 20:30"}, nil
}

func Example() {
	a := acl.Adapter{Client: billetel{}}
	t, err := a.Ticket(context.Background(), "BT-000123")
	fmt.Println(t.ID, t.Status == acl.Scanned, t.PriceCts, t.StartsAt, err)
	// Output: BT-000123 true 3900 2027-03-12 19:30:00 +0000 UTC <nil>
}
