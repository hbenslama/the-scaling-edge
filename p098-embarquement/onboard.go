// Package onboarding implémente le pattern P098 Embarquement automatisé
// du tenant du livre The Scaling Edge : la création d'un client est une
// suite d'étapes idempotentes, enregistrées, qu'on peut relancer après un
// échec sans rien refaire deux fois.
// Code compagnon testé : go test -race ./...
package onboarding

import "fmt"

type Step struct {
	Name string
	Do   func(tenant string) error // idempotente
}

// Journal : l'état d'avancement, stocké avec le client.
type Journal map[string]bool

// Run exécute les étapes non encore faites, dans l'ordre.
func Run(tenant string, steps []Step, j Journal) error {
	for _, s := range steps {
		if j[s.Name] {
			continue // ① déjà fait : on ne recommence pas
		}
		if err := s.Do(tenant); err != nil {
			// ② on s'arrête, le journal dit où reprendre
			return fmt.Errorf("%s : étape « %s » : %w", tenant, s.Name, err)
		}
		j[s.Name] = true // ③ noté seulement après le succès
	}
	return nil
}
