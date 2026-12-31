// Package leader implements the P067 Leader Election pattern from the book
// The Scaling Edge: a time-limited lease designates the instance that runs
// the scheduled jobs, and an increasing token rules out a former leader.
// Tested companion code: go test -race ./...
package leader

import (
	"errors"
	"sync"
	"time"
)

var ErrStale = errors.New("stale token")

// Lease: one database row, modified by compare-and-swap.
type Lease struct {
	mu     sync.Mutex
	holder string
	until  time.Time
	token  int64
}

// TryAcquire takes or renews the lease; returns the leader's token.
func (l *Lease) TryAcquire(node string, now time.Time,
	ttl time.Duration) (int64, bool) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.holder != node && now.Before(l.until) {
		return 0, false // ① another leader holds the lease
	}
	if l.holder != node {
		l.token++ // ② new leader, new token, always larger
		l.holder = node
	}
	l.until = now.Add(ttl) // ③ renew before it expires
	return l.token, true
}

// Store refuses any write carrying a token older than the
// last one seen: fencing.
type Store struct {
	mu   sync.Mutex
	seen int64
	Log  []string
}

func (s *Store) Write(token int64, what string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if token < s.seen {
		return ErrStale // ④ the former leader woke up too late
	}
	s.seen = token
	s.Log = append(s.Log, what)
	return nil
}
