// Package drplan implémente le pattern P076 Stratégie de reprise pilotée
// par RPO et RTO du livre The Scaling Edge : chaque service reçoit ses
// deux chiffres, et la stratégie la moins chère qui les tient.
// Code compagnon testé : go test -race ./...
package drplan

import "time"

// Strategy : ordres de grandeur, à remplacer par les mesures des
// exercices de reprise.
type Strategy struct {
	Name     string
	RPO, RTO time.Duration
	Cost     int // coût relatif, 1 = le moins cher
}

var Catalog = []Strategy{ // ① du moins cher au plus cher
	{"sauvegarde et restauration", 24 * time.Hour, 12 * time.Hour, 1},
	{"veilleuse", time.Minute, 45 * time.Minute, 2},
	{"secours tiède", time.Minute, 10 * time.Minute, 3},
	{"actif-actif", 5 * time.Second, time.Minute, 5},
}

// Choose rend la stratégie la moins chère qui tient les deux objectifs.
func Choose(rpo, rto time.Duration) (Strategy, bool) {
	for _, s := range Catalog {
		if s.RPO <= rpo && s.RTO <= rto { // ② les deux, pas l'un ou l'autre
			return s, true
		}
	}
	return Strategy{}, false // ③ objectif hors d'atteinte : en discuter
}

// Drill compare le RTO mesuré lors d'un exercice à l'objectif.
func Drill(target, measured time.Duration) bool {
	return measured <= target // ④ seul le chiffre mesuré compte
}
