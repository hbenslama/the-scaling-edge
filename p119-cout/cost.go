// Package cout implémente le pattern P119 Architecture pilotée par le
// coût du livre The Scaling Edge : chaque euro est rattaché à un
// service, rapporté à une unité métier, et sa croissance comparée à
// celle de l'usage.
// Code compagnon testé : go test -race ./...
package cout

import (
	"fmt"
	"sort"
)

// Line : une ligne de facture, avec l'étiquette service si elle existe.
type Line struct {
	Service string // vide si la ressource n'est pas étiquetée
	Euros   float64
}

// Report : coût par service et par millier de commandes.
func Report(lines []Line, orders float64) []string {
	by := map[string]float64{}
	total := 0.0
	for _, l := range lines {
		s := l.Service
		if s == "" {
			s = "(non étiqueté)" // ① ce qu'on ne peut attribuer
		}
		by[s] += l.Euros
		total += l.Euros
	}
	names := make([]string, 0, len(by))
	for s := range by {
		names = append(names, s)
	}
	sort.Slice(names, func(i, j int) bool {
		return by[names[i]] > by[names[j]]
	})
	out := []string{fmt.Sprintf(
		"total %.0f €, %.2f € pour 1000 commandes",
		total, 1000*total/orders)} // ② le coût unitaire
	for _, s := range names {
		out = append(out, fmt.Sprintf("%-16s %6.0f € %3.0f %%",
			s, by[s], 100*by[s]/total))
	}
	return out
}

// Drift compare la croissance du coût à celle de l'usage.
func Drift(prevCost, cost, prevUnits, units float64) (string, bool) {
	gc := cost/prevCost - 1
	gu := units/prevUnits - 1
	msg := fmt.Sprintf("coût %+.0f %%, usage %+.0f %%", 100*gc, 100*gu)
	return msg, gc > gu+0.10 // ③ dix points d'écart : on enquête
}
