package mview_test

import (
	"fmt"

	"github.com/hbenslama/the-scaling-edge/en/p046-vue-materialisee"
)

func Example() {
	v := mview.New()
	for i := range 50_000 { // the opening night of the Nord festival
		v.Apply(mview.Sale{ID: fmt.Sprint("s", i), Organizer: "nord",
			Tickets: 2, AmountCts: 2 * 3950})
	}
	r := v.Get("nord") // one read, no SUM over 50,000 rows
	fmt.Printf("%d orders, %d tickets, €%d\n",
		r.Orders, r.Tickets, r.AmountCts/100)
	// Output: 50000 orders, 100000 tickets, €3950000
}
