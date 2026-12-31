// Package reduse implements the P113 RED and USE Metrics pattern from the
// book The Scaling Edge: three numbers per service (rate, errors,
// duration) and three per resource (utilization, saturation, errors).
// Tested companion code: go test -race ./...
package reduse

import (
	"slices"
	"time"
)

// Req: a request served.
type Req struct {
	Dur time.Duration
	Err bool
}

// RED: what the customer experiences.
type RED struct {
	Rate     float64 // requests per second
	ErrRate  float64 // share in error
	P50, P99 time.Duration
}

// ComputeRED summarizes a window of requests.
func ComputeRED(reqs []Req, window time.Duration) RED {
	if len(reqs) == 0 {
		return RED{}
	}
	durs := make([]time.Duration, len(reqs))
	errs := 0
	for i, r := range reqs {
		durs[i] = r.Dur
		if r.Err {
			errs++
		}
	}
	slices.Sort(durs)
	return RED{
		Rate:    float64(len(reqs)) / window.Seconds(), // ① Rate
		ErrRate: float64(errs) / float64(len(reqs)),    // ② Errors
		P50:     rank(durs, 0.50),
		P99:     rank(durs, 0.99), // ③ Duration: never the average
	}
}

func rank(sorted []time.Duration, q float64) time.Duration {
	i := int(q*float64(len(sorted))+0.999999) - 1 // nearest rank
	return sorted[max(i, 0)]
}

// USE: what the resource goes through.
type USE struct {
	Utilization float64 // share of time busy
	Saturation  int     // work waiting
	Errors      int
}

// Verdict reads USE in the order of Brendan Gregg's method.
func (u USE) Verdict() string {
	switch {
	case u.Errors > 0:
		return "errors: check these first"
	case u.Saturation > 0: // ④ a queue points to the bottleneck
		return "saturated: work is waiting"
	case u.Utilization > 0.8:
		return "close to saturation"
	}
	return "healthy"
}
