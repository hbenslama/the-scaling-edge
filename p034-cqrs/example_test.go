package cqrs_test

import (
	"context"
	"fmt"
	"time"

	cqrs "github.com/hbenslama/the-scaling-edge/p034-cqrs"
)

// Scena : la réservation passe par la commande, la lecture par la vue.
func Example() {
	w, r := cqrs.NewWriteModel(), cqrs.NewReadModel()
	_ = w.OpenCategory("tour-2027/fosse", 1200)

	go func() { // le projecteur tourne en tâche de fond
		pos := 0
		for range time.Tick(5 * time.Millisecond) {
			pos, _ = cqrs.Project(w, r, pos)
		}
	}()

	v, err := w.ReserveSeats("tour-2027/fosse", 4)
	if err != nil {
		fmt.Println("refus :", err)
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	row, err := r.Get(ctx, "tour-2027/fosse", v) // lire sa propre écriture
	fmt.Println(row.Remaining, err)
	// Output: 1196 <nil>
}
