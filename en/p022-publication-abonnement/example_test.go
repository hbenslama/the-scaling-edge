package pubsub_test

import (
	"fmt"

	ps "github.com/hbenslama/the-scaling-edge/en/p022-publication-abonnement"
)

func Example() {
	b := ps.NewBroker()
	tickets := b.Subscribe("orders", "ticket-sender", 100, nil)
	stats := b.Subscribe("orders", "statistics", 100, nil)
	refunds := b.Subscribe("orders", "accounting", 100,
		func(e ps.Event) bool { return e.Type == "order.refunded" })

	// The orders service publishes without knowing its subscribers.
	b.Publish(ps.Event{Topic: "orders", Type: "order.paid", Data: "ord-81"})
	b.Publish(ps.Event{Topic: "orders", Type: "order.refunded",
		Data: "ord-12"})

	for _, s := range []*ps.Subscription{tickets, stats, refunds} {
		fmt.Printf("%-14s %d event(s)\n", s.Name, len(s.C))
	}
	// Output:
	// ticket-sender  2 event(s)
	// statistics     2 event(s)
	// accounting     1 event(s)
}
