// Package cacheaside implémente le pattern P051 Cache à côté du livre
// The Scaling Edge : l'application lit le cache, le remplit à la demande
// depuis la base et l'efface après chaque écriture.
// Code compagnon testé : go test -race ./...
package cacheaside

import (
	"math/rand/v2"
	"sync"
	"time"
)

// DB est la source de vérité (la base des concerts).
type DB interface {
	Load(id string) (string, error)
	Save(id, v string) error
}

type entry struct {
	v   string
	exp time.Time
}

// Service lit à travers un cache qu'il gère lui-même.
type Service struct {
	mu    sync.Mutex
	m     map[string]entry
	db    DB
	ttl   time.Duration
	Now   func() time.Time
	Loads int // lectures en base, pour les mesures
}

func New(db DB, ttl time.Duration) *Service {
	return &Service{m: map[string]entry{}, db: db, ttl: ttl, Now: time.Now}
}

// Get : le cache d'abord, la base en cas d'absence.
func (s *Service) Get(id string) (string, error) {
	s.mu.Lock()
	e, ok := s.m[id]
	s.mu.Unlock()
	if ok && s.Now().Before(e.exp) {
		return e.v, nil // ① succès : la base n'est pas touchée
	}
	v, err := s.db.Load(id) // ② échec : lecture en base
	if err != nil {
		return "", err // une erreur ne se met jamais en cache
	}
	jitter := time.Duration(rand.Int64N(int64(s.ttl / 10)))
	s.mu.Lock()
	s.Loads++
	s.m[id] = entry{v, s.Now().Add(s.ttl + jitter)} // ③ durée dispersée
	s.mu.Unlock()
	return v, nil
}

// Update écrit la base, puis efface la clé : la prochaine lecture
// rechargera la valeur à jour.
func (s *Service) Update(id, v string) error {
	if err := s.db.Save(id, v); err != nil {
		return err
	}
	s.mu.Lock()
	delete(s.m, id) // ④ effacer, pas réécrire : idempotent
	s.mu.Unlock()
	return nil
}
