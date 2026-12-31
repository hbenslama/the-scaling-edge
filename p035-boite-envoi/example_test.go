package outbox_test

import (
	"fmt"

	"github.com/hbenslama/the-scaling-edge/p035-boite-envoi"
)

func Example() {
	db := outbox.NewDB()
	// Une seule transaction : la commande et son événement.
	db.InTx(func(tx *outbox.Tx) error {
		tx.SaveOrder("cmd-81", "paid")
		tx.Emit("orders", `{"type":"order.paid","order":"cmd-81"}`)
		return nil
	})
	// Le relais tourne à part, toutes les secondes.
	n, err := db.Relay(func(r outbox.Row) error {
		fmt.Println("publié", r.Seq, r.Topic, r.Payload)
		return nil
	})
	fmt.Println(n, err)
	// Output:
	// publié 1 orders {"type":"order.paid","order":"cmd-81"}
	// 1 <nil>
}
