package alertes_test

import (
	"fmt"

	"github.com/hbenslama/the-scaling-edge/p115-alertes"
)

func Example() {
	var alerts []alertes.Alert
	causes := []string{"CPU > 80 %", "disque > 70 %", "file > 1000",
		"GC long"}
	for i := range 296 { // vendredi 20 h 10 : quinze services s'agitent
		alerts = append(alerts, alertes.Alert{
			Name:    causes[i%len(causes)],
			Service: fmt.Sprintf("svc-%d", i%15),
		})
	}
	for _, n := range []string{"SLO achat : combustion 20", "p99 > 300 ms",
		"erreurs 5xx > 1 %", "sonde synthétique en échec"} {
		alerts = append(alerts, alertes.Alert{Name: n, Service: "achat",
			Symptom: true})
	}
	pages, tickets := alertes.Route(alerts)
	fmt.Println(len(alerts), "alertes")
	fmt.Println(pages)
	fmt.Println("tickets :", tickets)
	// Output:
	// 300 alertes
	// [appel : achat (4 signaux)]
	// tickets : 296
}
