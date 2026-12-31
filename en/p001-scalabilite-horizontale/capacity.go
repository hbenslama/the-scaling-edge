// Package scaleout implements the P001 Horizontal Scaling pattern from the
// book The Scaling Edge: size a fleet of identical instances.
// Tested companion code: go test -race ./...
package scaleout

import (
	"errors"
	"math"
)

var ErrUnreachable = errors.New("scaleout: target out of reach")

// Capacity returns the throughput of n instances, as a multiple of the
// throughput of one, using Neil Gunther's universal scalability law.
func Capacity(n int, sigma, kappa float64) float64 {
	N := float64(n)
	return N / (1 + sigma*(N-1) + kappa*N*(N-1)) // ①
}

// Peak returns the instance count beyond which total throughput drops.
func Peak(sigma, kappa float64) int {
	if kappa <= 0 {
		return math.MaxInt32 // ② with no coherency cost, no ceiling
	}
	return int(math.Floor(math.Sqrt((1 - sigma) / kappa)))
}

// Plan sizes the fleet: instances to hold the target with headroom,
// plus spare instances to survive a failure.
func Plan(
	target, perInstance, sigma, kappa, headroom float64, spare int,
) (int, error) {
	limit := Peak(sigma, kappa)
	for n := 1; n <= limit && n <= 10000; n++ {
		if perInstance*Capacity(n, sigma, kappa)*(1-headroom) >= target {
			return n + spare, nil // ③ plus the spares
		}
	}
	return 0, ErrUnreachable // ④ reduce σ or κ before adding machines
}
