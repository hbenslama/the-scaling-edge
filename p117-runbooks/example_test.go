package runbooks_test

import (
	"fmt"
	"time"

	"github.com/hbenslama/the-scaling-edge/p117-runbooks"
)

func Example() {
	waiting := 42
	rb := &runbooks.Runbook{
		Name: "pool PostgreSQL saturé",
		Diagnose: func() (bool, string) {
			if waiting > 0 {
				return true, fmt.Sprintf("%d requêtes en attente", waiting)
			}
			return false, "aucune attente"
		},
		Fix: func() error {
			waiting = 0 // fermer les connexions inactives de plus de 5 min
			return nil
		},
		Cooldown: 30 * time.Minute,
	}
	t := time.Date(2026, 11, 6, 20, 10, 0, 0, time.UTC)
	fmt.Println(rb.Run(t))
	waiting = 37 // le problème revient
	fmt.Println(rb.Run(t.Add(12 * time.Minute)))
	// Output:
	// pool PostgreSQL saturé : 42 requêtes en attente, corrigé
	// pool PostgreSQL saturé : déjà appliqué il y a 12m0s, escalade
}
