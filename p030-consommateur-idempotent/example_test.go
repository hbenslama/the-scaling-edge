package idem_test

import (
	"context"
	"fmt"
	"time"

	"github.com/hbenslama/the-scaling-edge/p030-consommateur-idempotent"
)

func Example() {
	store := idem.NewStore(7*24*time.Hour, time.Minute)
	balance := 100_00 // centimes sur la carte cadeau
	debit := func(context.Context) error {
		balance -= 39_50
		return nil
	}
	// La file livre deux fois « payer la commande cmd-81 ».
	for range 2 {
		applied, err := store.Handle(context.Background(),
			"pay-cmd-81", debit)
		fmt.Println("appliqué :", applied, err)
	}
	fmt.Printf("solde : %d,%02d €\n", balance/100, balance%100)
	// Output:
	// appliqué : true <nil>
	// appliqué : false <nil>
	// solde : 60,50 €
}
