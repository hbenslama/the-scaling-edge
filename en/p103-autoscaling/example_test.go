package autoscaling_test

import (
	"fmt"

	"github.com/hbenslama/the-scaling-edge/en/p103-autoscaling"
)

func Example() {
	p := &autoscaling.Policy{Target: 0.6, Min: 4, Max: 200, Window: 5}
	n := 10
	var steps []int
	for _, u := range []float64{0.9, 0.95, 0.4, 0.3, 0.3, 0.3, 0.3, 0.3} {
		n = p.Desired(n, u)
		steps = append(steps, n)
	}
	fmt.Println("instances:", steps)

	// Sales open on Friday at 8 p.m.: 18,000, 21,000 and 19,500
	// requests per second over the last three weeks.
	past := []float64{18000, 21000, 19500}
	ready := autoscaling.Forecast(past, 250, 0.2, 12)
	fmt.Println("instances ready at 7:50 p.m.:", ready)
	// Output:
	// instances: [15 24 24 24 24 24 17 12]
	// instances ready at 7:50 p.m.: 101
}
