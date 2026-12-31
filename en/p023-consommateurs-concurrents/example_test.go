package workers_test

import (
	"fmt"
	"time"

	w "github.com/hbenslama/the-scaling-edge/en/p023-consommateurs-concurrents"
)

func Example() {
	// Opening of a festival: 1,400 tickets to send per second,
	// 50 ms per email, consumers at most 70% busy.
	fmt.Println("peak:", w.Needed(1400, 50*time.Millisecond, 0.7))
	fmt.Println("night:", w.Needed(20, 50*time.Millisecond, 0.7))
	// Output:
	// peak: 100
	// night: 2
}
