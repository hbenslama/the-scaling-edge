// Package lois rassemble les calculs du Chapitre 0 du livre
// The Scaling Edge : loi de Little, Amdahl et USL, file M/M/1,
// disponibilité composée et calcul de capacité.
// Code compagnon testé : go test -race ./...
package lois

import (
	"math"
	"time"
)

// InFlight : loi de Little, L = λ × W.
func InFlight(perSecond float64, latency time.Duration) float64 {
	return perSecond * latency.Seconds() // ① requêtes en cours
}

// USL : débit relatif de n instances (loi universelle de Gunther).
// kappa = 0 donne la loi d'Amdahl.
func USL(sigma, kappa float64, n int) float64 {
	x := float64(n)
	return x / (1 + sigma*(x-1) + kappa*x*(x-1)) // ② contention, cohérence
}

// PeakN : nombre d'instances au-delà duquel ajouter fait baisser le débit.
func PeakN(sigma, kappa float64) float64 {
	if kappa == 0 {
		return math.Inf(1)
	}
	return math.Sqrt((1 - sigma) / kappa) // ③ le sommet de la courbe
}

// Wait : temps moyen passé dans une file M/M/1 servie à mu par seconde.
func Wait(lambda, mu float64) time.Duration {
	if lambda >= mu {
		return time.Duration(math.MaxInt64) // la file grandit sans fin
	}
	s := 1 / (mu - lambda) // ④ explose quand λ approche μ
	return time.Duration(s * float64(time.Second))
}

// Serial : disponibilité de composants dont tous sont nécessaires.
func Serial(a ...float64) float64 {
	p := 1.0
	for _, x := range a {
		p *= x // ⑤ les indisponibilités s'additionnent
	}
	return p
}

// Parallel : disponibilité de n copies dont une seule suffit.
func Parallel(a float64, n int) float64 {
	return 1 - math.Pow(1-a, float64(n)) // ⑥ les pannes doivent coïncider
}
