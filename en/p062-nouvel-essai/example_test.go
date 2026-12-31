package retry_test

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/hbenslama/the-scaling-edge/en/p062-nouvel-essai"
)

func Example() {
	p := retry.Default(nil)
	p.Rand = func() float64 { return 0.5 } // jitter fixed for the example
	p.Sleep = func(context.Context, time.Duration) error { return nil }

	calls := 0
	waits, err := p.Do(context.Background(), func() error {
		calls++
		if calls < 3 {
			return retry.Transient // the provider hiccups
		}
		return nil
	})
	fmt.Println("attempts:", calls, "| waits:", waits, "|", err)

	refused := errors.New("card declined")
	calls = 0
	pay := func() error { calls++; return refused }
	_, err = p.Do(context.Background(), pay)
	fmt.Println("attempts:", calls, "|", err)
	// Output:
	// attempts: 3 | waits: [50ms 100ms] | <nil>
	// attempts: 1 | card declined
}

func Example_budget() {
	b := retry.NewBudget(0.1, 5)
	p := retry.Default(b)
	p.Sleep = func(context.Context, time.Duration) error { return nil }

	calls := 0
	for range 100 { // total outage: 100 requests fail
		b.Call()
		p.Do(context.Background(), func() error {
			calls++
			return retry.Transient
		})
	}
	fmt.Println("100 requests,", calls, "calls instead of 400")
	// Output:
	// 100 requests, 114 calls instead of 400
}
