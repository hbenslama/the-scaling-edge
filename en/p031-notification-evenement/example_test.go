package notify_test

import (
	"context"
	"fmt"

	n "github.com/hbenslama/the-scaling-edge/en/p031-notification-evenement"
)

func Example() {
	// Actual state in the order service at the time of reading.
	orders := map[string]n.Order{
		"orders/ord-81": {ID: "ord-81", Status: "refunded", Version: 4},
	}
	fetch := func(_ context.Context, r string) (n.Order, error) {
		return orders[r], nil
	}
	h := n.Handler(fetch, func(o n.Order) {
		fmt.Printf("CRM: %s is %s (v%d)\n", o.ID, o.Status, o.Version)
	})
	// Notifications arrive out of order: "paid" after
	// "refunded". It does not matter, the CRM reads the current state.
	h(context.Background(), n.Notification{ID: "e4", Type: "order.refunded",
		Resource: "orders/ord-81"})
	h(context.Background(), n.Notification{ID: "e3", Type: "order.paid",
		Resource: "orders/ord-81"})
	// Output:
	// CRM: ord-81 is refunded (v4)
	// CRM: ord-81 is refunded (v4)
}
