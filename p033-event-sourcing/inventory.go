// Package es implémente le pattern P033 Event Sourcing du livre
// The Scaling Edge : la jauge d'une séance n'est pas une ligne qu'on
// modifie, c'est la somme des événements qui lui sont arrivés.
// Code compagnon testé : go test -race ./...
package es

import (
	"errors"
	"fmt"
	"time"
)

// Event : un fait passé, immuable.
type Event struct {
	Kind  string // "opened", "reserved", "cancelled"
	Seats int
	Ref   string // commande concernée
	At    time.Time
}

// Show : l'état dérivé, jamais stocké tel quel.
type Show struct {
	Capacity int
	Reserved int
	Version  int // nombre d'événements appliqués
}

// Apply fait avancer l'état d'un événement, sans aucune règle métier.
func (s Show) Apply(e Event) Show {
	switch e.Kind {
	case "opened":
		s.Capacity = e.Seats
	case "reserved":
		s.Reserved += e.Seats
	case "cancelled":
		s.Reserved -= e.Seats
	}
	s.Version++
	return s
}

// Fold rejoue une histoire ; avec until, l'état à une date passée.
func Fold(events []Event, until time.Time) Show {
	var s Show
	for _, e := range events {
		if !until.IsZero() && e.At.After(until) {
			break // ① voyage dans le temps : on s'arrête à la date
		}
		s = s.Apply(e)
	}
	return s
}

var ErrSoldOut = errors.New("es: plus assez de places")

// Reserve décide : lit l'état, vérifie la règle, renvoie un événement.
func Reserve(s Show, seats int, ref string,
	now time.Time) (Event, error) {
	if left := s.Capacity - s.Reserved; seats > left { // ② règle métier
		return Event{}, fmt.Errorf("%w : %d demandées, %d libres",
			ErrSoldOut, seats, left)
	}
	return Event{Kind: "reserved", Seats: seats, Ref: ref, At: now}, nil
}
