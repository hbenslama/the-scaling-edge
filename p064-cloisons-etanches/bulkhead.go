// Package bulkhead implémente le pattern P064 Cloisons étanches du livre
// The Scaling Edge : chaque dépendance a son propre nombre maximal
// d'appels simultanés ; une dépendance lente ne remplit que sa cloison.
// Code compagnon testé : go test -race ./...
package bulkhead

import (
	"context"
	"errors"
	"fmt"
	"time"
)

var ErrFull = errors.New("cloison pleine")

// Bulkhead : un sémaphore par dépendance, et une attente bornée.
type Bulkhead struct {
	Name  string
	slots chan struct{}
	wait  time.Duration
}

func New(name string, max int, wait time.Duration) *Bulkhead {
	return &Bulkhead{Name: name, slots: make(chan struct{}, max), wait: wait}
}

// Do exécute fn si une place se libère dans le délai d'attente.
func (b *Bulkhead) Do(ctx context.Context, fn func() error) error {
	t := time.NewTimer(b.wait)
	defer t.Stop()
	select {
	case b.slots <- struct{}{}: // ① prendre une place de la cloison
	case <-t.C:
		return fmt.Errorf("%s : %w", b.Name, ErrFull) // ② refus rapide
	case <-ctx.Done():
		return ctx.Err()
	}
	defer func() { <-b.slots }() // ③ rendre la place, même en cas de panique
	return fn()
}

// InFlight expose l'occupation, pour les métriques et les alertes.
func (b *Bulkhead) InFlight() int {
	return len(b.slots)
}
