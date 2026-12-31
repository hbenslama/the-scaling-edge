package saga_test

import (
	"context"
	"errors"
	"fmt"

	"github.com/hbenslama/the-scaling-edge/en/p037-saga-orchestree"
)

func Example() {
	act := func(msg string, err error) func(context.Context) error {
		return func(context.Context) error { fmt.Println(msg); return err }
	}
	purchase := []saga.Step{
		{Name: "seats", Do: act("seats: 4 reserved", nil),
			Undo: act("seats: 4 released", nil)},
		{Name: "payment", Do: act("payment: card declined",
			errors.New("card declined")), Undo: act("payment: nothing", nil)},
		{Name: "tickets", Do: act("tickets: issued", nil)},
	}
	err := saga.Run(context.Background(), purchase, func(string, string) {})
	fmt.Println(err)
	// Output:
	// seats: 4 reserved
	// payment: card declined
	// seats: 4 released
	// saga: payment: card declined
}
