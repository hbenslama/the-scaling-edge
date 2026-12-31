package replicas_test

import (
	"fmt"
	"time"

	"github.com/hbenslama/the-scaling-edge/p042-replicas-lecture"
)

func Example() {
	r := &replicas.Router{
		Primary:  "orders-primary",
		Replicas: []string{"orders-ro-1", "orders-ro-2"},
		Lag:      func() time.Duration { return 300 * time.Millisecond },
		MaxLag:   5 * time.Second,
	}
	now := time.Now()
	paidAt := now.Add(-100 * time.Millisecond) // elle vient de payer
	fmt.Println("page « Mes billets » :", r.Read(paidAt, now))
	fmt.Println("page d'un concert   :", r.Read(time.Time{}, now))
	fmt.Println("une seconde après   :", r.Read(paidAt, now.Add(time.Second)))
	// Output:
	// page « Mes billets » : orders-primary
	// page d'un concert   : orders-ro-2
	// une seconde après   : orders-ro-1
}
