// Package cacheaside implements the P051 Cache-Aside pattern from the book
// The Scaling Edge: the application reads the cache, fills it on demand
// from the database and clears it after each write.
// Tested companion code: go test -race ./...
package cacheaside

import (
	"math/rand/v2"
	"sync"
	"time"
)

// DB is the source of truth (the concert database).
type DB interface {
	Load(id string) (string, error)
	Save(id, v string) error
}

type entry struct {
	v   string
	exp time.Time
}

// Service reads through a cache it manages itself.
type Service struct {
	mu    sync.Mutex
	m     map[string]entry
	db    DB
	ttl   time.Duration
	Now   func() time.Time
	Loads int // database reads, for the measurements
}

func New(db DB, ttl time.Duration) *Service {
	return &Service{m: map[string]entry{}, db: db, ttl: ttl, Now: time.Now}
}

// Get: the cache first, the database on a miss.
func (s *Service) Get(id string) (string, error) {
	s.mu.Lock()
	e, ok := s.m[id]
	s.mu.Unlock()
	if ok && s.Now().Before(e.exp) {
		return e.v, nil // ① hit: the database is not touched
	}
	v, err := s.db.Load(id) // ② miss: read the database
	if err != nil {
		return "", err // an error is never cached
	}
	jitter := time.Duration(rand.Int64N(int64(s.ttl / 10)))
	s.mu.Lock()
	s.Loads++
	s.m[id] = entry{v, s.Now().Add(s.ttl + jitter)} // ③ spread-out lifetime
	s.mu.Unlock()
	return v, nil
}

// Update writes the database, then deletes the key: the next read
// will reload the current value.
func (s *Service) Update(id, v string) error {
	if err := s.db.Save(id, v); err != nil {
		return err
	}
	s.mu.Lock()
	delete(s.m, id) // ④ delete, do not rewrite: idempotent
	s.mu.Unlock()
	return nil
}
