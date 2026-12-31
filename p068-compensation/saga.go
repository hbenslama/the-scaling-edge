// Package compensation implémente le pattern P068 Transaction de
// compensation du livre The Scaling Edge : chaque étape validée dans un
// autre système a son action inverse, rejouée dans l'ordre inverse.
// Code compagnon testé : go test -race ./...
package compensation

import "fmt"

type Step struct {
	Name string
	Do   func() error
	Undo func() error // doit être idempotente : elle peut être rejouée
}

// Run exécute les étapes ; en cas d'échec, compense celles déjà faites.
func Run(steps []Step) error {
	for i, s := range steps {
		if err := s.Do(); err != nil {
			for j := i - 1; j >= 0; j-- { // ① du plus récent au plus ancien
				if uerr := steps[j].Undo(); uerr != nil {
					// ② une compensation qui échoue part en reprise
					return fmt.Errorf("%s : %w ; compensation %s à "+
						"reprendre : %v", s.Name, err, steps[j].Name, uerr)
				}
			}
			return fmt.Errorf("%s : %w, étapes compensées", s.Name, err)
		}
	}
	return nil // ③ aucune étape n'est annulée : tout est validé
}
