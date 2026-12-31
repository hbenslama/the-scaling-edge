// Package slo implémente le pattern P114 Objectifs de niveau de service
// et budget d'erreur du livre The Scaling Edge.
// Code compagnon testé : go test -race ./...
package slo

// SLO : un objectif sur une fenêtre glissante, par exemple 99,9 % des
// requêtes réussies en moins de 300 ms sur 30 jours.
type SLO struct {
	Target float64 // 0.999
	Days   int     // 30
}

// Budget : la part d'échecs permise sur la fenêtre.
func (s SLO) Budget() float64 {
	return 1 - s.Target // ① 99,9 % laisse 0,1 % d'échecs
}

// Remaining : part du budget encore disponible, négative si dépassé.
func (s SLO) Remaining(good, total int) float64 {
	if total == 0 {
		return 1
	}
	bad := float64(total-good) / float64(total)
	return 1 - bad/s.Budget() // ② 0,04 % d'échecs : 60 % restant
}

// BurnRate : vitesse de consommation ; 1 épuise le budget en
// exactement une fenêtre.
func (s SLO) BurnRate(good, total int) float64 {
	if total == 0 {
		return 0
	}
	return float64(total-good) / float64(total) / s.Budget() // ③
}

// Policy : ce que l'équipe a écrit et signé à l'avance.
func Policy(remaining float64) string {
	switch {
	case remaining <= 0: // ④ budget épuisé
		return "gel : seuls les correctifs de fiabilité partent"
	case remaining < 0.25:
		return "prudence : livraisons en canari lent, revue fiabilité"
	}
	return "normal : on livre"
}
