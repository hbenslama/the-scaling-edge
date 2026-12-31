package ownership_test

import (
	"fmt"

	"github.com/hbenslama/the-scaling-edge/en/p041-base-par-service"
)

func Example() {
	owner := map[string]string{
		"orders": "orders", "refunds": "orders",
		"payments": "payments", "seats": "inventory",
	}
	queries := []string{
		"SELECT id FROM orders WHERE customer_id = $1",
		"SELECT status FROM payments WHERE order_id = $1", // shortcut
		"UPDATE seats SET held = held - 4 WHERE show_id = $1",
	}
	for _, v := range ownership.Check("orders", queries, owner) {
		fmt.Printf("%s reads %s, which belongs to %s\n",
			v.Service, v.Table, v.Owner)
	}
	// Output:
	// orders reads payments, which belongs to payments
	// orders reads seats, which belongs to inventory
}
