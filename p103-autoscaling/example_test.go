package autoscaling_test

import (
	"fmt"

	"github.com/hbenslama/the-scaling-edge/p103-autoscaling"
)

func Example() {
	p := &autoscaling.Policy{Target: 0.6, Min: 4, Max: 200, Window: 5}
	n := 10
	var steps []int
	for _, u := range []float64{0.9, 0.95, 0.4, 0.3, 0.3, 0.3, 0.3, 0.3} {
		n = p.Desired(n, u)
		steps = append(steps, n)
	}
	fmt.Println("instances :", steps)

	// Ouverture des ventes le vendredi à 20 h : 18 000, 21 000 et
	// 19 500 requêtes par seconde les trois dernières semaines.
	past := []float64{18000, 21000, 19500}
	ready := autoscaling.Forecast(past, 250, 0.2, 12)
	fmt.Println("instances prêtes à 19 h 50 :", ready)
	// Output:
	// instances : [15 24 24 24 24 24 17 12]
	// instances prêtes à 19 h 50 : 101
}
