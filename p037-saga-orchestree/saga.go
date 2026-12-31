// Package saga implémente le pattern P037 Saga orchestrée du livre
// The Scaling Edge : un orchestrateur enchaîne les étapes d'une opération
// métier et, en cas d'échec, déroule les compensations à rebours.
// Code compagnon testé : go test -race ./...
package saga

import (
	"context"
	"errors"
	"fmt"
)

// Step : une action locale à un service et son action inverse.
type Step struct {
	Name string
	Do   func(ctx context.Context) error
	Undo func(ctx context.Context) error // compensation, idempotente
}

// Log : ce que l'orchestrateur écrit à chaque étape (en base en prod).
type Log func(step, state string)

var ErrCompensationFailed = errors.New("saga: compensation en échec")

// Run exécute les étapes ; au premier échec, compense ce qui est fait.
func Run(ctx context.Context, steps []Step, log Log) error {
	for i, s := range steps {
		log(s.Name, "début")
		if err := s.Do(ctx); err != nil {
			log(s.Name, "échec")
			return compensate(ctx, steps[:i], log, // ① à rebours
				fmt.Errorf("saga: %s : %w", s.Name, err))
		}
		log(s.Name, "fait") // ② l'état survit à un redémarrage
	}
	return nil
}

func compensate(ctx context.Context, done []Step, log Log,
	cause error) error {
	for i := len(done) - 1; i >= 0; i-- {
		s := done[i]
		if s.Undo == nil {
			continue // étape sans effet à annuler
		}
		if err := s.Undo(ctx); err != nil { // ③ à reprendre, pas ignorer
			log(s.Name, "compensation en échec")
			return errors.Join(cause, ErrCompensationFailed, err)
		}
		log(s.Name, "compensé")
	}
	return cause
}
