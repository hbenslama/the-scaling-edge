// Package tiers implémente le pattern P097 Niveaux de service par offre
// du livre The Scaling Edge : chaque offre a ses limites, lues dans une
// seule table, et vérifiées avant d'engager la ressource.
// Code compagnon testé : go test -race ./...
package tiers

import "fmt"

type Limits struct {
	RequestsPerMin int
	ParallelExport int
	StorageGB      int
	Priority       int // ordre de service en cas de saturation
}

var Plans = map[string]Limits{ // ① une seule source de vérité
	"gratuit": {RequestsPerMin: 60, ParallelExport: 1,
		StorageGB: 1, Priority: 3},
	"pro": {RequestsPerMin: 1200, ParallelExport: 4,
		StorageGB: 50, Priority: 2},
	"entreprise": {RequestsPerMin: 20000, ParallelExport: 20,
		StorageGB: 1000, Priority: 1},
}

type ErrLimit struct {
	Plan, Metric string
	Max          int
}

func (e ErrLimit) Error() string {
	return fmt.Sprintf("limite de l'offre %s atteinte : %s = %d",
		e.Plan, e.Metric, e.Max) // ② le message dit quoi et comment monter
}

// CheckExport est appelé avant de lancer un export.
func CheckExport(plan string, running int) error {
	l, ok := Plans[plan]
	if !ok {
		// ③ offre inconnue : la plus basse
		l, plan = Plans["gratuit"], "gratuit"
	}
	if running >= l.ParallelExport {
		return ErrLimit{plan, "exports simultanés", l.ParallelExport}
	}
	return nil
}
