package alerts_test

import (
	"fmt"

	"github.com/hbenslama/the-scaling-edge/en/p115-alertes"
)

func Example() {
	var raised []alerts.Alert
	causes := []string{"CPU > 80%", "disk > 70%", "queue > 1000",
		"long GC"}
	for i := range 296 { // Friday 8:10 pm: fifteen services stir
		raised = append(raised, alerts.Alert{
			Name:    causes[i%len(causes)],
			Service: fmt.Sprintf("svc-%d", i%15),
		})
	}
	for _, n := range []string{"SLO checkout: burn 20", "p99 > 300 ms",
		"5xx errors > 1%", "synthetic probe failing"} {
		raised = append(raised, alerts.Alert{Name: n, Service: "checkout",
			Symptom: true})
	}
	pages, tickets := alerts.Route(raised)
	fmt.Println(len(raised), "alerts")
	fmt.Println(pages)
	fmt.Println("tickets:", tickets)
	// Output:
	// 300 alerts
	// [page: checkout (4 signals)]
	// tickets: 296
}
