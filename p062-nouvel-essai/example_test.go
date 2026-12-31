package retry_test

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/hbenslama/the-scaling-edge/p062-nouvel-essai"
)

func Example() {
	p := retry.Default(nil)
	p.Rand = func() float64 { return 0.5 } // gigue fixée pour l'exemple
	p.Sleep = func(context.Context, time.Duration) error { return nil }

	calls := 0
	waits, err := p.Do(context.Background(), func() error {
		calls++
		if calls < 3 {
			return retry.Transient // le prestataire hoquette
		}
		return nil
	})
	fmt.Println("essais :", calls, "| attentes :", waits, "|", err)

	refused := errors.New("carte refusée")
	calls = 0
	pay := func() error { calls++; return refused }
	_, err = p.Do(context.Background(), pay)
	fmt.Println("essais :", calls, "|", err)
	// Output:
	// essais : 3 | attentes : [50ms 100ms] | <nil>
	// essais : 1 | carte refusée
}

func Example_budget() {
	b := retry.NewBudget(0.1, 5)
	p := retry.Default(b)
	p.Sleep = func(context.Context, time.Duration) error { return nil }

	calls := 0
	for range 100 { // panne totale : 100 requêtes échouent
		b.Call()
		p.Do(context.Background(), func() error {
			calls++
			return retry.Transient
		})
	}
	fmt.Println("100 requêtes,", calls, "appels au lieu de 400")
	// Output:
	// 100 requêtes, 114 appels au lieu de 400
}
