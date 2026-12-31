// Package idem implémente le pattern P030 Consommateur idempotent du livre
// The Scaling Edge : chaque message porte un identifiant ; le consommateur
// se souvient de ceux qu'il a déjà appliqués et ignore les doublons,
// même s'ils arrivent en même temps. Code compagnon testé : go test -race
package idem

import (
	"context"
	"errors"
	"sync"
	"time"
)

type state struct {
	done  bool
	until time.Time // fin du bail de traitement
}

// Store retient les identifiants traités pendant Window.
type Store struct {
	Window time.Duration // fenêtre de déduplication
	Lease  time.Duration // durée maximale d'un traitement
	mu     sync.Mutex
	seen   map[string]*state
	now    func() time.Time
}

func NewStore(window, lease time.Duration) *Store {
	return &Store{Window: window, Lease: lease,
		seen: map[string]*state{}, now: time.Now}
}

var ErrInProgress = errors.New("idem: déjà en cours ailleurs")

// Handle applique effect une seule fois par identifiant.
// Renvoie applied=false pour un doublon déjà traité.
func (s *Store) Handle(ctx context.Context, id string,
	effect func(context.Context) error) (applied bool, err error) {
	s.mu.Lock()
	st, ok := s.seen[id]
	switch {
	case ok && st.done:
		s.mu.Unlock()
		return false, nil // ① doublon : acquitter sans rien refaire
	case ok && s.now().Before(st.until):
		s.mu.Unlock()
		return false, ErrInProgress // ② même message, autre consommateur
	}
	s.seen[id] = &state{until: s.now().Add(s.Lease)} // ③ bail pris
	s.mu.Unlock()

	if err := effect(ctx); err != nil {
		s.mu.Lock()
		delete(s.seen, id) // ④ échec : un nouvel essai est permis
		s.mu.Unlock()
		return false, err
	}
	s.mu.Lock()
	s.seen[id] = &state{done: true, until: s.now().Add(s.Window)}
	s.mu.Unlock()
	return true, nil
}

// Purge oublie les identifiants sortis de la fenêtre.
func (s *Store) Purge() {
	s.mu.Lock()
	defer s.mu.Unlock()
	for id, st := range s.seen {
		if st.done && s.now().After(st.until) {
			delete(s.seen, id)
		}
	}
}
