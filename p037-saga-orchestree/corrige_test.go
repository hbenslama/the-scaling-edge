package saga

import (
	"context"
	"errors"
	"testing"
)

// Corrigé de l'exercice de la fiche P037. Énoncé et explication :
// corriges/, à la racine du dépôt.

func TestTicketExchange(t *testing.T) {
	seats := map[string]string{"A1": "alice"}
	paid := 40
	run := func(cardOK bool) error {
		put := func(seat, who string) func(context.Context) error {
			return func(context.Context) error {
				if who != "" && seats[seat] != "" && seats[seat] != who {
					return errors.New("place prise")
				}
				seats[seat] = who
				return nil
			}
		}
		return Run(context.Background(), []Step{
			{Name: "réserver la nouvelle place", Do: put("B7", "alice"), Undo: put("B7", "")},
			{Name: "ajuster le paiement", Do: func(context.Context) error {
				if !cardOK {
					return errors.New("carte refusée")
				}
				paid += 15
				return nil
			}, Undo: func(context.Context) error { paid -= 15; return nil }},
			// Libérer en dernier : tant que le paiement peut échouer, alice garde A1.
			{Name: "rendre l'ancienne place", Do: put("A1", ""), Undo: put("A1", "alice")},
		}, func(string, string) {})
	}
	if err := run(false); err == nil || seats["A1"] != "alice" || seats["B7"] != "" || paid != 40 {
		t.Fatalf("échec: %v %v %d", err, seats, paid)
	}
	if err := run(true); err != nil || seats["A1"] != "" || seats["B7"] != "alice" || paid != 55 {
		t.Fatalf("succès: %v %v %d", err, seats, paid)
	}
}
