package notify_test

import (
	"context"
	"fmt"

	n "github.com/hbenslama/the-scaling-edge/p031-notification-evenement"
)

func Example() {
	// État réel chez le service des commandes au moment de la lecture.
	orders := map[string]n.Order{
		"orders/cmd-81": {ID: "cmd-81", Status: "refunded", Version: 4},
	}
	fetch := func(_ context.Context, r string) (n.Order, error) {
		return orders[r], nil
	}
	h := n.Handler(fetch, func(o n.Order) {
		fmt.Printf("CRM : %s est %s (v%d)\n", o.ID, o.Status, o.Version)
	})
	// Les notifications arrivent dans le désordre : « payée » après
	// « remboursée ». Peu importe, le CRM lit l'état courant.
	h(context.Background(), n.Notification{ID: "e4", Type: "order.refunded",
		Resource: "orders/cmd-81"})
	h(context.Background(), n.Notification{ID: "e3", Type: "order.paid",
		Resource: "orders/cmd-81"})
	// Output:
	// CRM : cmd-81 est refunded (v4)
	// CRM : cmd-81 est refunded (v4)
}
