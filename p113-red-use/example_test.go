package reduse_test

import (
	"fmt"
	"time"

	"github.com/hbenslama/the-scaling-edge/p113-red-use"
)

func Example() {
	var reqs []reduse.Req
	for i := range 1000 { // une minute de l'API billets
		d := time.Duration(40+i%20) * time.Millisecond
		if i%50 == 0 {
			d = 900 * time.Millisecond // 2 % de requêtes lentes
		}
		reqs = append(reqs, reduse.Req{Dur: d, Err: i%250 == 0})
	}
	r := reduse.ComputeRED(reqs, time.Minute)
	fmt.Printf("débit %.1f/s, erreurs %.1f %%, p50 %v, p99 %v\n",
		r.Rate, 100*r.ErrRate, r.P50, r.P99)
	pool := reduse.USE{Utilization: 0.97, Saturation: 42}
	fmt.Println("pool de connexions :", pool.Verdict())
	// Output:
	// débit 16.7/s, erreurs 0.4 %, p50 50ms, p99 900ms
	// pool de connexions : saturée : du travail attend
}
