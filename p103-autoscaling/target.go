// Package autoscaling implémente le pattern P103 Mise à l'échelle
// automatique réactive et prédictive du livre The Scaling Edge : une
// boucle vise une utilisation cible, monte vite, descend lentement, et une
// prévision prépare la capacité avant les pics connus.
// Code compagnon testé : go test -race ./...
package autoscaling

import "math"

type Policy struct {
	Target   float64 // utilisation visée, par exemple 0,6 du CPU
	Min, Max int
	Window   int // nombre de décisions gardées avant de descendre
	recent   []int
}

// Desired calcule le nombre d'instances voulu par suivi de cible.
func (p *Policy) Desired(current int, utilization float64) int {
	raw := int(math.Ceil(float64(current) * utilization / p.Target)) // ①
	raw = max(p.Min, min(p.Max, raw))                                // ②
	p.recent = append(p.recent, raw)
	if len(p.recent) > p.Window {
		p.recent = p.recent[1:]
	}
	best := 0
	// ③ monter tout de suite ; descendre seulement si toute la fenêtre
	// le demande
	for _, r := range p.recent {
		best = max(best, r)
	}
	return best
}
