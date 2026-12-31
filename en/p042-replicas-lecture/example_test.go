package replicas_test

import (
	"fmt"
	"time"

	"github.com/hbenslama/the-scaling-edge/en/p042-replicas-lecture"
)

func Example() {
	r := &replicas.Router{
		Primary:  "orders-primary",
		Replicas: []string{"orders-ro-1", "orders-ro-2"},
		Lag:      func() time.Duration { return 300 * time.Millisecond },
		MaxLag:   5 * time.Second,
	}
	now := time.Now()
	paidAt := now.Add(-100 * time.Millisecond) // she has just paid
	fmt.Println("\"My tickets\" page:", r.Read(paidAt, now))
	fmt.Println("concert page     :", r.Read(time.Time{}, now))
	fmt.Println("one second later :", r.Read(paidAt, now.Add(time.Second)))
	// Output:
	// "My tickets" page: orders-primary
	// concert page     : orders-ro-2
	// one second later : orders-ro-1
}
