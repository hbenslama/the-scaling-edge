// Package dlq implémente le pattern P029 File des messages en échec du
// livre The Scaling Edge : un message qui échoue trop souvent, ou qui ne
// pourra jamais réussir, sort de la file principale avec son diagnostic.
// Code compagnon testé : go test -race ./...
package dlq

import (
	"errors"
	"time"
)

// Permanent marque une erreur qu'aucun nouvel essai ne corrigera.
type Permanent struct{ Err error }

func (p Permanent) Error() string { return "permanente : " + p.Err.Error() }
func (p Permanent) Unwrap() error { return p.Err }

// Outcome : ce que le consommateur fait du message.
type Outcome int

const (
	Done       Outcome = iota // acquitter
	Retry                     // laisser la file le relivrer plus tard
	DeadLetter                // déplacer vers la file des messages en échec
)

// Dead : ce que l'on garde pour comprendre et rejouer.
type Dead struct {
	ID       string
	Body     []byte
	Attempts int
	Reason   string
	At       time.Time
}

// Decide applique la politique : erreur permanente ou trop d'essais.
func Decide(err error, attempts, max int) Outcome {
	switch {
	case err == nil:
		return Done
	case errors.As(err, new(Permanent)): // ① inutile d'insister
		return DeadLetter
	case attempts >= max: // ② message empoisonné
		return DeadLetter
	default:
		return Retry // ③ erreur passagère : réessayer plus tard
	}
}

// Backoff : délai avant le prochain essai, doublé à chaque fois.
func Backoff(attempts int, base, max time.Duration) time.Duration {
	d := base << (attempts - 1)
	if d > max || d <= 0 {
		return max
	}
	return d
}
