// Package reduse implémente le pattern P113 Métriques RED et USE du
// livre The Scaling Edge : trois nombres par service (débit, erreurs,
// durée) et trois par ressource (utilisation, saturation, erreurs).
// Code compagnon testé : go test -race ./...
package reduse

import (
	"slices"
	"time"
)

// Req : une requête servie.
type Req struct {
	Dur time.Duration
	Err bool
}

// RED : ce que le client vit.
type RED struct {
	Rate     float64 // requêtes par seconde
	ErrRate  float64 // part en erreur
	P50, P99 time.Duration
}

// ComputeRED résume une fenêtre de requêtes.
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
		P99:     rank(durs, 0.99), // ③ Duration : jamais la moyenne
	}
}

func rank(sorted []time.Duration, q float64) time.Duration {
	i := int(q*float64(len(sorted))+0.999999) - 1 // rang le plus proche
	return sorted[max(i, 0)]
}

// USE : ce que la ressource subit.
type USE struct {
	Utilization float64 // part du temps occupée
	Saturation  int     // travail en attente
	Errors      int
}

// Verdict lit USE dans l'ordre de la méthode de Brendan Gregg.
func (u USE) Verdict() string {
	switch {
	case u.Errors > 0:
		return "erreurs : à examiner d'abord"
	case u.Saturation > 0: // ④ une file signale le goulot
		return "saturée : du travail attend"
	case u.Utilization > 0.8:
		return "proche de la saturation"
	}
	return "saine"
}
