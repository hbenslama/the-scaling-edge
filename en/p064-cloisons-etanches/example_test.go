package bulkhead_test

import (
	"context"
	"fmt"
	"time"

	bh "github.com/hbenslama/the-scaling-edge/en/p064-cloisons-etanches"
)

func Example() {
	ctx := context.Background()
	payment := bh.New("payment", 10, 50*time.Millisecond)
	catalog := bh.New("catalog", 50, 50*time.Millisecond)

	stuck := make(chan struct{}) // the provider no longer answers
	for range 10 {
		go payment.Do(ctx, func() error { <-stuck; return nil })
	}
	for payment.InFlight() < 10 {
		time.Sleep(time.Millisecond)
	}

	ok := func() error { return nil }
	fmt.Println("11th payment:", payment.Do(ctx, ok))
	fmt.Println("catalog:", catalog.Do(ctx, ok))
	fmt.Println("in flight:", payment.InFlight(), "/", catalog.InFlight())
	close(stuck)
	// Output:
	// 11th payment: payment: bulkhead full
	// catalog: <nil>
	// in flight: 10 / 0
}
