package outbox_test

import (
	"fmt"

	"github.com/hbenslama/the-scaling-edge/en/p035-boite-envoi"
)

func Example() {
	db := outbox.NewDB()
	// A single transaction: the order and its event.
	db.InTx(func(tx *outbox.Tx) error {
		tx.SaveOrder("ord-81", "paid")
		tx.Emit("orders", `{"type":"order.paid","order":"ord-81"}`)
		return nil
	})
	// The relay runs separately, every second.
	n, err := db.Relay(func(r outbox.Row) error {
		fmt.Println("published", r.Seq, r.Topic, r.Payload)
		return nil
	})
	fmt.Println(n, err)
	// Output:
	// published 1 orders {"type":"order.paid","order":"ord-81"}
	// 1 <nil>
}
