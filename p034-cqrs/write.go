// Package cqrs implémente le pattern P034 CQRS du livre The Scaling Edge.
// Code compagnon testé : go test -race ./...
package cqrs

import (
	"errors"
	"fmt"
	"sync"
)

var (
	ErrSoldOut = errors.New("cqrs: plus assez de places")
	ErrInvalid = errors.New("cqrs: commande invalide")
)

// Event est un fait publié par le côté écriture. Il porte l'état utile
// à la lecture (P032), et sa version ne saute jamais de valeur.
type Event struct {
	Stream    string // événement et catégorie : "tour-2027/fosse"
	Version   int64  // position dans le flux de la catégorie
	Remaining int    // places restantes après le fait
}

type category struct {
	capacity, reserved int
	version            int64
}

// WriteModel détient l'état qui fait foi et sa boîte d'envoi (P035).
type WriteModel struct {
	mu         sync.Mutex
	categories map[string]*category
	outbox     []Event
}

func NewWriteModel() *WriteModel {
	return &WriteModel{categories: map[string]*category{}}
}

// OpenCategory ouvre une catégorie à la vente et publie son premier état.
func (w *WriteModel) OpenCategory(stream string, capacity int) error {
	w.mu.Lock()
	defer w.mu.Unlock()
	if _, ok := w.categories[stream]; ok || capacity <= 0 {
		return ErrInvalid
	}
	w.categories[stream] = &category{capacity: capacity, version: 1}
	w.outbox = append(w.outbox, Event{stream, 1, capacity})
	return nil
}

// ReserveSeats est la commande : elle protège l'invariant, puis enregistre
// l'état et l'événement dans la même transaction.
func (w *WriteModel) ReserveSeats(stream string, qty int) (int64, error) {
	w.mu.Lock() // ① tient lieu de transaction : état et événement ensemble
	defer w.mu.Unlock()
	c, ok := w.categories[stream]
	if !ok || qty <= 0 {
		return 0, fmt.Errorf("%w : %q", ErrInvalid, stream)
	}
	if c.reserved+qty > c.capacity {
		return 0, ErrSoldOut // ② vérifié ici, jamais dans la vue
	}
	c.reserved += qty
	c.version++
	remaining := c.capacity - c.reserved
	w.outbox = append(w.outbox, Event{stream, c.version, remaining})
	return c.version, nil // ③ la version sert de jeton de lecture
}

// Outbox renvoie une copie des événements à partir de la position from.
func (w *WriteModel) Outbox(from int) []Event {
	w.mu.Lock()
	defer w.mu.Unlock()
	if from >= len(w.outbox) {
		return nil
	}
	return append([]Event(nil), w.outbox[from:]...)
}
