package laws_test

import (
	"fmt"
	"time"

	"github.com/hbenslama/the-scaling-edge/en/p000-lois"
)

func Example() {
	fmt.Printf("Little: %.0f requests in flight\n",
		laws.InFlight(2000, 150*time.Millisecond))
	for _, n := range []int{1, 8, 32, 64} {
		fmt.Printf("USL n=%d: x%.1f\n", n, laws.USL(0.05, 0.0005, n))
	}
	fmt.Printf("peak near n=%.0f\n", laws.PeakN(0.05, 0.0005))
	for _, u := range []float64{0.5, 0.8, 0.95} {
		fmt.Printf("charge %.0f%%: wait %v\n", 100*u,
			laws.Wait(u*100, 100))
	}
	fmt.Printf("series: %.4f\n", laws.Serial(0.999, 0.9995, 0.999))
	fmt.Printf("two copies: %.6f\n", laws.Parallel(0.99, 2))
	peak, n := laws.Plan(laws.Load{DailyUsers: 300000, ReqPerUser: 120,
		PeakFactor: 8, PerInstanceRPS: 250, TargetUtil: 0.6, Zones: 3})
	fmt.Printf("peak %.0f req/s, %d instances\n", peak, n)
	// Output:
	// Little: 300 requests in flight
	// USL n=1: x1.0
	// USL n=8: x5.8
	// USL n=32: x10.5
	// USL n=64: x10.4
	// peak near n=44
	// charge 50%: wait 20ms
	// charge 80%: wait 50ms
	// charge 95%: wait 200ms
	// series: 0.9975
	// two copies: 0.999900
	// peak 3333 req/s, 36 instances
}
