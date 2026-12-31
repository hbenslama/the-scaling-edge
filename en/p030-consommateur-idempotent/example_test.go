package idem_test

import (
	"context"
	"fmt"
	"time"

	"github.com/hbenslama/the-scaling-edge/en/p030-consommateur-idempotent"
)

func Example() {
	store := idem.NewStore(7*24*time.Hour, time.Minute)
	balance := 100_00 // cents on the gift card
	debit := func(context.Context) error {
		balance -= 39_50
		return nil
	}
	// The queue delivers "pay order ord-81" twice.
	for range 2 {
		applied, err := store.Handle(context.Background(),
			"pay-ord-81", debit)
		fmt.Println("applied:", applied, err)
	}
	fmt.Printf("balance: €%d.%02d\n", balance/100, balance%100)
	// Output:
	// applied: true <nil>
	// applied: false <nil>
	// balance: €60.50
}
