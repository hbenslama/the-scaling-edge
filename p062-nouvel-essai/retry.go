// Package retry implémente le pattern P062 Nouvel essai avec recul
// exponentiel et gigue du livre The Scaling Edge, avec un budget de
// nouveaux essais qui empêche les tempêtes de retries.
// Code compagnon testé : go test -race ./...
package retry

import (
	"context"
	"time"
)

// Policy décrit les essais ; Rand et Sleep sont remplaçables en test.
type Policy struct {
	Attempts  int
	Base, Cap time.Duration
	Retryable func(error) bool
	Budget    *Budget
	Rand      func() float64
	Sleep     func(context.Context, time.Duration) error
}

// Backoff : gigue complète, un tirage entre 0 et min(Cap, Base × 2^n).
func (p Policy) Backoff(n int) time.Duration {
	ceil := min(p.Cap, p.Base<<n)                  // ① doubler, plafonné
	return time.Duration(p.Rand() * float64(ceil)) // ② dans [0, ceil)
}

// Do appelle fn jusqu'au succès, à une erreur définitive ou à la fin
// des essais. Il renvoie aussi les attentes, pour les mesures.
func (p Policy) Do(ctx context.Context, fn func() error) ([]time.Duration,
	error) {
	var waits []time.Duration
	var err error
	for n := 0; n < p.Attempts; n++ {
		if err = fn(); err == nil || !p.Retryable(err) {
			return waits, err // ③ succès, ou erreur qui ne passera pas
		}
		if n == p.Attempts-1 || !p.Budget.Allow() {
			break // ④ budget épuisé : on n'ajoute pas à la tempête
		}
		d := p.Backoff(n)
		waits = append(waits, d)
		if e := p.Sleep(ctx, d); e != nil {
			return waits, e // ⑤ la requête entrante a abandonné
		}
	}
	return waits, err
}
