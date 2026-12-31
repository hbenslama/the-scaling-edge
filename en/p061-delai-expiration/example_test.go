package timeout_test

import (
	"context"
	"fmt"
	"time"

	"github.com/hbenslama/the-scaling-edge/en/p061-delai-expiration"
)

// slowPayment simulates a provider that answers in 25 seconds.
func slowPayment(ctx context.Context) (string, error) {
	select {
	case <-time.After(25 * time.Second):
		return "paid", nil
	case <-ctx.Done():
		return "", ctx.Err()
	}
}

func Example() {
	start := time.Now()
	_, err := timeout.Call(context.Background(), "payment",
		300*time.Millisecond, slowPayment)
	fast := time.Since(start) < time.Second
	fmt.Println(err, "| returned in under 1 s:", fast)

	bg := context.Background()
	req, cancel := context.WithTimeout(bg, 500*time.Millisecond)
	defer cancel()
	b := timeout.Budget(req, 2*time.Second, 20*time.Millisecond)
	fmt.Println("budget under 500 ms:", b < 500*time.Millisecond)
	// Output:
	// payment: deadline exceeded | returned in under 1 s: true
	// budget under 500 ms: true
}
