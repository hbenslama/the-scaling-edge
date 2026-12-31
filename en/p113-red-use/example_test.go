package reduse_test

import (
	"fmt"
	"time"

	"github.com/hbenslama/the-scaling-edge/en/p113-red-use"
)

func Example() {
	var reqs []reduse.Req
	for i := range 1000 { // one minute of the tickets API
		d := time.Duration(40+i%20) * time.Millisecond
		if i%50 == 0 {
			d = 900 * time.Millisecond // 2% of slow requests
		}
		reqs = append(reqs, reduse.Req{Dur: d, Err: i%250 == 0})
	}
	r := reduse.ComputeRED(reqs, time.Minute)
	fmt.Printf("rate %.1f/s, errors %.1f%%, p50 %v, p99 %v\n",
		r.Rate, 100*r.ErrRate, r.P50, r.P99)
	pool := reduse.USE{Utilization: 0.97, Saturation: 42}
	fmt.Println("connection pool:", pool.Verdict())
	// Output:
	// rate 16.7/s, errors 0.4%, p50 50ms, p99 900ms
	// connection pool: saturated: work is waiting
}
