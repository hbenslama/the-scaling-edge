package noisy_test

import (
	"fmt"

	"github.com/hbenslama/the-scaling-edge/en/p095-voisin-bruyant"
)

func Example() {
	var q noisy.FairQueue
	for i := range 1000 { // a festival launches 1,000 exports
		q.Push("grand-festival", fmt.Sprint("export-", i))
	}
	for i := range 3 { // a small venue launches 3
		q.Push("small-venue", fmt.Sprint("export-", i))
	}
	served := 0
	for {
		t, _, _ := q.Next()
		served++
		if t == "small-venue" && served >= 6 {
			break
		}
	}
	fmt.Println("small venue served after", served, "jobs, not 1003")
	// Output:
	// small venue served after 6 jobs, not 1003
}
