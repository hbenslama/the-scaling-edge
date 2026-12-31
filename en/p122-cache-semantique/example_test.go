package cachesem_test

import (
	"fmt"
	"time"

	"github.com/hbenslama/the-scaling-edge/en/p122-cache-semantique"
)

func Example() {
	// Vectors from an embedding model, reduced to 4 dimensions and frozen
	// for the example.
	vec := map[string][]float64{
		"What time do the doors open on Saturday?": {0.81, 0.52, 0.10, 0.02},
		"When do doors open, Saturday evening?":    {0.78, 0.57, 0.12, 0.05},
		"Can I get a refund for my ticket?":        {0.05, 0.12, 0.90, 0.40},
	}
	c := &cachesem.Cache{Threshold: 0.95, TTL: time.Hour}
	now := time.Date(2026, 11, 7, 10, 0, 0, 0, time.UTC)
	c.Put("client-42", vec["What time do the doors open on Saturday?"],
		"Doors open at 7 pm.", now)

	for _, q := range []string{"When do doors open, Saturday evening?",
		"Can I get a refund for my ticket?"} {
		ans, sim, ok := c.Get("client-42", vec[q], now.Add(time.Minute))
		if ok {
			fmt.Printf("cache (%.3f): %s\n", sim, ans)
		} else {
			fmt.Printf("model (best similarity %.3f)\n", sim)
		}
	}
	_, _, ok := c.Get("client-7", vec["When do doors open, Saturday evening?"], now)
	fmt.Println("other customer, same question, cached:", ok)
	// Output:
	// cache (0.998): Doors open at 7 pm.
	// model (best similarity 0.209)
	// other customer, same question, cached: false
}
