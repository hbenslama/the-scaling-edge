// Package scaleout implémente le pattern P001 Scalabilité horizontale du
// livre The Scaling Edge : dimensionner un parc d'instances identiques.
// Code compagnon testé : go test -race ./...
package scaleout

import (
	"errors"
	"math"
)

var ErrUnreachable = errors.New("scaleout: cible hors d'atteinte")

// Capacity rend le débit de n instances, en multiple du débit d'une seule,
// selon la loi universelle de scalabilité de Neil Gunther.
func Capacity(n int, sigma, kappa float64) float64 {
	N := float64(n)
	return N / (1 + sigma*(N-1) + kappa*N*(N-1)) // ①
}

// Peak rend le nombre d'instances au-delà duquel le débit total baisse.
func Peak(sigma, kappa float64) int {
	if kappa <= 0 {
		return math.MaxInt32 // ② sans coût de cohérence, pas de plafond
	}
	return int(math.Floor(math.Sqrt((1 - sigma) / kappa)))
}

// Plan dimensionne le parc : instances pour tenir la cible avec une marge,
// plus des instances de secours pour survivre à une panne.
func Plan(
	target, perInstance, sigma, kappa, headroom float64, spare int,
) (int, error) {
	limit := Peak(sigma, kappa)
	for n := 1; n <= limit && n <= 10000; n++ {
		if perInstance*Capacity(n, sigma, kappa)*(1-headroom) >= target {
			return n + spare, nil // ③ plus le secours
		}
	}
	return 0, ErrUnreachable // ④ réduire σ ou κ avant d'ajouter des machines
}
