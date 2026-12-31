package pubsub_test

import (
	"fmt"

	ps "github.com/hbenslama/the-scaling-edge/p022-publication-abonnement"
)

func Example() {
	b := ps.NewBroker()
	tickets := b.Subscribe("orders", "envoi-billets", 100, nil)
	stats := b.Subscribe("orders", "statistiques", 100, nil)
	refunds := b.Subscribe("orders", "comptabilite", 100,
		func(e ps.Event) bool { return e.Type == "order.refunded" })

	// Le service des commandes publie, sans connaître ses abonnés.
	b.Publish(ps.Event{Topic: "orders", Type: "order.paid", Data: "cmd-81"})
	b.Publish(ps.Event{Topic: "orders", Type: "order.refunded",
		Data: "cmd-12"})

	for _, s := range []*ps.Subscription{tickets, stats, refunds} {
		fmt.Printf("%-14s %d événement(s)\n", s.Name, len(s.C))
	}
	// Output:
	// envoi-billets  2 événement(s)
	// statistiques   2 événement(s)
	// comptabilite   1 événement(s)
}
