// Package leader implémente le pattern P067 Élection de chef du livre
// The Scaling Edge : un bail à durée limitée désigne l'instance qui lance
// les tâches planifiées, et un jeton croissant écarte un ancien chef.
// Code compagnon testé : go test -race ./...
package leader

import (
	"errors"
	"sync"
	"time"
)

var ErrStale = errors.New("jeton périmé")

// Lease : une ligne en base, modifiée par comparaison et échange.
type Lease struct {
	mu     sync.Mutex
	holder string
	until  time.Time
	token  int64
}

// TryAcquire prend ou renouvelle le bail ; renvoie le jeton du chef.
func (l *Lease) TryAcquire(node string, now time.Time,
	ttl time.Duration) (int64, bool) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.holder != node && now.Before(l.until) {
		return 0, false // ① un autre chef tient le bail
	}
	if l.holder != node {
		l.token++ // ② nouveau chef, nouveau jeton, toujours plus grand
		l.holder = node
	}
	l.until = now.Add(ttl) // ③ renouveler avant l'échéance
	return l.token, true
}

// Store refuse toute écriture portant un jeton plus ancien que le
// dernier vu : la clôture.
type Store struct {
	mu   sync.Mutex
	seen int64
	Log  []string
}

func (s *Store) Write(token int64, what string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if token < s.seen {
		return ErrStale // ④ l'ancien chef s'est réveillé trop tard
	}
	s.seen = token
	s.Log = append(s.Log, what)
	return nil
}
