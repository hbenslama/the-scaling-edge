// Package blast implémente le pattern P078 Réduction du rayon d'impact du
// livre The Scaling Edge : un changement part par vagues de plus en plus
// larges, observées, et s'arrête à la première vague malade.
// Code compagnon testé : go test -race ./...
package blast

import "fmt"

type Wave struct {
	Name  string
	Share float64 // part du trafic touchée par cette vague
}

// Rollout applique le changement vague par vague.
func Rollout(waves []Wave, apply, revert func(Wave),
	healthy func(Wave) bool) (string, float64) {
	touched := 0.0
	for _, w := range waves {
		apply(w)
		touched += w.Share
		if !healthy(w) { // ① observer avant d'élargir
			revert(w) // ② revenir en arrière automatiquement
			return fmt.Sprintf("arrêté à « %s »", w.Name), touched
		}
	}
	return "déployé partout", touched // ③ jamais deux régions à la fois
}
