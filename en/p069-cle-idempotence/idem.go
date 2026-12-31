// Package idempotency implements the P069 API Idempotency Key pattern from
// the book The Scaling Edge: the client attaches a key to each payment;
// the server replays the first response instead of charging twice.
// Tested companion code: go test -race ./...
package idempotency

import (
	"crypto/sha256"
	"errors"
	"sync"
)

var (
	ErrInProgress = errors.New("identical request in progress")
	ErrMismatch   = errors.New("key already used for another request")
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

// Do runs fn only once per key, and replays its response afterward.
func (s *Store) Do(key string, body []byte,
	fn func() (string, error)) (string, error) {
	h := sha256.Sum256(body)
	s.mu.Lock()
	if r, ok := s.keys[key]; ok {
		s.mu.Unlock()
		switch {
		case r.hash != h:
			return "", ErrMismatch // ① same key, other amount: refused
		case !r.done:
			return "", ErrInProgress // ② the first attempt is still running
		}
		return r.resp, nil // ③ replay the response, no charge
	}
	r := &record{hash: h}
	s.keys[key] = r // ④ the key is taken before the call
	s.mu.Unlock()

	resp, err := fn()
	s.mu.Lock()
	defer s.mu.Unlock()
	if err != nil {
		delete(s.keys, key) // ⑤ failure: the client may retry
		return "", err
	}
	r.done, r.resp = true, resp
	return resp, nil
}
