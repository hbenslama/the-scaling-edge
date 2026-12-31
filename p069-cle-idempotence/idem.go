// Package idempotency implémente le pattern P069 Clé d'idempotence d'API
// du livre The Scaling Edge : le client joint une clé à chaque paiement ;
// le serveur rejoue la première réponse au lieu de débiter deux fois.
// Code compagnon testé : go test -race ./...
package idempotency

import (
	"crypto/sha256"
	"errors"
	"sync"
)

var (
	ErrInProgress = errors.New("requête identique en cours")
	ErrMismatch   = errors.New("clé déjà utilisée pour une autre requête")
)

type record struct {
	hash [32]byte
	done bool
	resp string
}

type Store struct {
	mu   sync.Mutex
	keys map[string]*record
}

func NewStore() *Store { return &Store{keys: map[string]*record{}} }

// Do exécute fn une seule fois par clé, et rejoue sa réponse ensuite.
func (s *Store) Do(key string, body []byte,
	fn func() (string, error)) (string, error) {
	h := sha256.Sum256(body)
	s.mu.Lock()
	if r, ok := s.keys[key]; ok {
		s.mu.Unlock()
		switch {
		case r.hash != h:
			return "", ErrMismatch // ① même clé, autre montant : refus
		case !r.done:
			return "", ErrInProgress // ② le premier essai tourne encore
		}
		return r.resp, nil // ③ rejouer la réponse, sans débiter
	}
	r := &record{hash: h}
	s.keys[key] = r // ④ la clé est prise avant l'appel
	s.mu.Unlock()

	resp, err := fn()
	s.mu.Lock()
	defer s.mu.Unlock()
	if err != nil {
		delete(s.keys, key) // ⑤ échec : le client pourra réessayer
		return "", err
	}
	r.done, r.resp = true, resp
	return resp, nil
}
