package lois_test

import (
	"fmt"
	"time"

	"github.com/hbenslama/the-scaling-edge/p000-lois"
)

func Example() {
	fmt.Printf("Little : %.0f requêtes en cours\n",
		lois.InFlight(2000, 150*time.Millisecond))
	for _, n := range []int{1, 8, 32, 64} {
		fmt.Printf("USL n=%d : x%.1f\n", n, lois.USL(0.05, 0.0005, n))
	}
	fmt.Printf("sommet vers n=%.0f\n", lois.PeakN(0.05, 0.0005))
	for _, u := range []float64{0.5, 0.8, 0.95} {
		fmt.Printf("charge %.0f %% : attente %v\n", 100*u,
			lois.Wait(u*100, 100))
	}
	fmt.Printf("série : %.4f\n", lois.Serial(0.999, 0.9995, 0.999))
	fmt.Printf("deux copies : %.6f\n", lois.Parallel(0.99, 2))
	peak, n := lois.Plan(lois.Load{DailyUsers: 300000, ReqPerUser: 120,
		PeakFactor: 8, PerInstanceRPS: 250, TargetUtil: 0.6, Zones: 3})
	fmt.Printf("pic %.0f req/s, %d instances\n", peak, n)
	// Output:
	// Little : 300 requêtes en cours
	// USL n=1 : x1.0
	// USL n=8 : x5.8
	// USL n=32 : x10.5
	// USL n=64 : x10.4
	// sommet vers n=44
	// charge 50 % : attente 20ms
	// charge 80 % : attente 50ms
	// charge 95 % : attente 200ms
	// série : 0.9975
	// deux copies : 0.999900
	// pic 3333 req/s, 36 instances
}
