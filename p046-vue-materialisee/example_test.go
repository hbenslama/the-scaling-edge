package mview_test

import (
	"fmt"

	"github.com/hbenslama/the-scaling-edge/p046-vue-materialisee"
)

func Example() {
	v := mview.New()
	for i := range 50_000 { // la soirée d'ouverture du festival Nord
		v.Apply(mview.Sale{ID: fmt.Sprint("s", i), Organizer: "nord",
			Tickets: 2, AmountCts: 2 * 3950})
	}
	r := v.Get("nord") // une lecture, aucun SUM sur 50 000 lignes
	fmt.Printf("%d commandes, %d billets, %d €\n",
		r.Orders, r.Tickets, r.AmountCts/100)
	// Output: 50000 commandes, 100000 billets, 3950000 €
}
