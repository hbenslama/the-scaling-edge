// Package chaos implémente le pattern P070 Ingénierie du chaos du livre
// The Scaling Edge : une expérience pose une hypothèse sur l'état normal,
// injecte une panne, mesure, et s'arrête d'elle-même si l'impact dépasse
// la limite fixée.
// Code compagnon testé : go test -race ./...
package chaos

import (
	"fmt"
	"strings"
)

// pct écrit 0.995 comme « 99,5 % ».
func pct(v float64) string {
	return strings.Replace(fmt.Sprintf("%.1f %%", v*100), ".", ",", 1)
}

type Experiment struct {
	Name     string
	Measure  func() float64 // taux de succès des commandes, de 0 à 1
	Expect   float64        // hypothèse : au moins cette valeur
	AbortAt  float64        // garde-fou : arrêt immédiat en dessous
	Inject   func()
	Rollback func()
	Rounds   int
}

func (e Experiment) Run() string {
	if e.Measure() < e.Expect {
		return "pas d'expérience : le système va déjà mal" // ①
	}
	e.Inject()
	defer e.Rollback() // ② la panne est toujours retirée
	worst := 1.0
	for range e.Rounds {
		v := e.Measure()
		worst = min(worst, v)
		if v < e.AbortAt {
			return "arrêtée : " + pct(v) + " de succès" // ③
		}
	}
	if worst < e.Expect {
		return "hypothèse réfutée : " + pct(worst)
	}
	return "hypothèse tenue : " + pct(worst) + " au pire"
}
