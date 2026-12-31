// Package schema implémente le pattern P040 Registre de schémas du livre
// The Scaling Edge : chaque nouvelle version d'un événement est vérifiée
// avant publication ; un changement incompatible est refusé.
// Code compagnon testé : go test -race ./...
package schema

import (
	"fmt"
	"sync"
)

type Field struct {
	Type       string // "string", "int", "bool"...
	HasDefault bool
}

type Schema map[string]Field

// Registry garde les versions successives de chaque sujet.
type Registry struct {
	mu       sync.Mutex
	subjects map[string][]Schema
}

func NewRegistry() *Registry {
	return &Registry{subjects: map[string][]Schema{}}
}

// Backward : les consommateurs passés au nouveau schéma lisent-ils
// encore les anciens événements ?
func Backward(old, next Schema) error {
	for name, f := range next {
		o, existed := old[name]
		switch {
		case !existed && !f.HasDefault: // ① nouveau champ obligatoire
			return fmt.Errorf("champ %q ajouté sans valeur par défaut", name)
		case existed && o.Type != f.Type: // ② type changé
			return fmt.Errorf("champ %q : %s devenu %s", name, o.Type, f.Type)
		}
	}
	return nil // ③ retirer un champ est permis dans ce mode
}

// Register enregistre une version si elle est compatible avec la
// précédente, et renvoie son numéro.
func (r *Registry) Register(subject string, s Schema) (int, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	versions := r.subjects[subject]
	if n := len(versions); n > 0 {
		if err := Backward(versions[n-1], s); err != nil {
			return 0, fmt.Errorf("%s v%d refusé : %w", subject, n+1, err)
		}
	}
	r.subjects[subject] = append(versions, s)
	return len(versions) + 1, nil
}
