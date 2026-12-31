// Package laws gathers the calculations of Chapter 0 of the book
// The Scaling Edge: Little's law, Amdahl and USL, the M/M/1 queue,
// composed availability and capacity planning.
// Tested companion code: go test -race ./...
package laws

import (
	"math"
	"time"
)

// InFlight: Little's law, L = λ × W.
func InFlight(perSecond float64, latency time.Duration) float64 {
	return perSecond * latency.Seconds() // ① requests in flight
}

// USL: relative throughput of n instances (Gunther's universal law).
// kappa = 0 gives Amdahl's law.
func USL(sigma, kappa float64, n int) float64 {
	x := float64(n)
	return x / (1 + sigma*(x-1) + kappa*x*(x-1)) // ② contention, coherency
}

// PeakN: number of instances beyond which adding more lowers throughput.
func PeakN(sigma, kappa float64) float64 {
	if kappa == 0 {
		return math.Inf(1)
	}
	return math.Sqrt((1 - sigma) / kappa) // ③ the top of the curve
}

// Wait: mean time spent in an M/M/1 queue served at mu per second.
func Wait(lambda, mu float64) time.Duration {
	if lambda >= mu {
		return time.Duration(math.MaxInt64) // the queue grows forever
	}
	s := 1 / (mu - lambda) // ④ explodes as λ approaches μ
	return time.Duration(s * float64(time.Second))
}

// Serial: availability of components that are all required.
func Serial(a ...float64) float64 {
	p := 1.0
	for _, x := range a {
		p *= x // ⑤ unavailabilities add up
	}
	return p
}

// Parallel: availability of n copies of which one is enough.
func Parallel(a float64, n int) float64 {
	return 1 - math.Pow(1-a, float64(n)) // ⑥ failures must coincide
}
