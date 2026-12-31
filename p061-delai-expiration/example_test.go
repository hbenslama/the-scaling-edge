package timeout_test

import (
	"context"
	"fmt"
	"time"

	"github.com/hbenslama/the-scaling-edge/p061-delai-expiration"
)

// slowPayment simule un prestataire qui répond en 25 secondes.
func slowPayment(ctx context.Context) (string, error) {
	select {
	case <-time.After(25 * time.Second):
		return "payé", nil
	case <-ctx.Done():
		return "", ctx.Err()
	}
}

func Example() {
	start := time.Now()
	_, err := timeout.Call(context.Background(), "paiement",
		300*time.Millisecond, slowPayment)
	fast := time.Since(start) < time.Second
	fmt.Println(err, "| rendu en moins d'1 s :", fast)

	bg := context.Background()
	req, cancel := context.WithTimeout(bg, 500*time.Millisecond)
	defer cancel()
	b := timeout.Budget(req, 2*time.Second, 20*time.Millisecond)
	fmt.Println("budget sous 500 ms :", b < 500*time.Millisecond)
	// Output:
	// paiement : délai dépassé | rendu en moins d'1 s : true
	// budget sous 500 ms : true
}
