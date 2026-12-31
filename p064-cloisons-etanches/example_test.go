package bulkhead_test

import (
	"context"
	"fmt"
	"time"

	bh "github.com/hbenslama/the-scaling-edge/p064-cloisons-etanches"
)

func Example() {
	ctx := context.Background()
	payment := bh.New("paiement", 10, 50*time.Millisecond)
	catalog := bh.New("catalogue", 50, 50*time.Millisecond)

	stuck := make(chan struct{}) // le prestataire ne répond plus
	for range 10 {
		go payment.Do(ctx, func() error { <-stuck; return nil })
	}
	for payment.InFlight() < 10 {
		time.Sleep(time.Millisecond)
	}

	ok := func() error { return nil }
	fmt.Println("11e paiement :", payment.Do(ctx, ok))
	fmt.Println("catalogue :", catalog.Do(ctx, ok))
	fmt.Println("en cours :", payment.InFlight(), "/", catalog.InFlight())
	close(stuck)
	// Output:
	// 11e paiement : paiement : cloison pleine
	// catalogue : <nil>
	// en cours : 10 / 0
}
