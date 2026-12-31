package saga_test

import (
	"context"
	"errors"
	"fmt"

	"github.com/hbenslama/the-scaling-edge/p037-saga-orchestree"
)

func Example() {
	act := func(msg string, err error) func(context.Context) error {
		return func(context.Context) error { fmt.Println(msg); return err }
	}
	purchase := []saga.Step{
		{Name: "places", Do: act("places : 4 réservées", nil),
			Undo: act("places : 4 libérées", nil)},
		{Name: "paiement", Do: act("paiement : carte refusée",
			errors.New("carte refusée")), Undo: act("paiement : rien", nil)},
		{Name: "billets", Do: act("billets : émis", nil)},
	}
	err := saga.Run(context.Background(), purchase, func(string, string) {})
	fmt.Println(err)
	// Output:
	// places : 4 réservées
	// paiement : carte refusée
	// places : 4 libérées
	// saga: paiement : carte refusée
}
