package cost_test

import (
	"fmt"

	"github.com/hbenslama/the-scaling-edge/en/p119-cout"
)

func Example() {
	nov := []cost.Line{
		{Service: "api-tickets", Euros: 9200},
		{Service: "logs", Euros: 7400}, // DEBUG left on
		{Service: "database", Euros: 6100},
		{Service: "pdf", Euros: 900},
		{Euros: 5100}, // forgotten test machines
	}
	for _, l := range cost.Report(nov, 1_060_000) {
		fmt.Println(l)
	}
	msg, alert := cost.Drift(20_800, 28_700, 1_000_000, 1_060_000)
	fmt.Println(msg, "; alert:", alert)
	// Output:
	// total €28700, €27.08 per 1000 orders
	// api-tickets      € 9200  32%
	// logs             € 7400  26%
	// database         € 6100  21%
	// (untagged)       € 5100  18%
	// pdf              €  900   3%
	// cost +38%, usage +6% ; alert: true
}
