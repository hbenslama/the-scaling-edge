package cqrs_test

import (
	"context"
	"fmt"
	"time"

	cqrs "github.com/hbenslama/the-scaling-edge/en/p034-cqrs"
)

// Scena: the reservation goes through the command, the read through the view.
func Example() {
	w, r := cqrs.NewWriteModel(), cqrs.NewReadModel()
	_ = w.OpenCategory("tour-2027/floor", 1200)

	go func() { // the projector runs in the background
		pos := 0
		for range time.Tick(5 * time.Millisecond) {
			pos, _ = cqrs.Project(w, r, pos)
		}
	}()

	v, err := w.ReserveSeats("tour-2027/floor", 4)
	if err != nil {
		fmt.Println("rejected:", err)
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	row, err := r.Get(ctx, "tour-2027/floor", v) // read your own write
	fmt.Println(row.Remaining, err)
	// Output: 1196 <nil>
}
