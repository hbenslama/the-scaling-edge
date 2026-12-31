package discovery

import (
	"errors"
	"sync"
	"testing"
	"time"
)

// Corrigé de l'exercice de la fiche P017. Énoncé et explication :
// corriges/, à la racine du dépôt.

// Bounded : la dernière liste connue n'est servie que pendant MaxAge.
type Bounded struct {
	Lookup func(service string) ([]string, error)
	MaxAge time.Duration
	Now    func() time.Time
	mu     sync.Mutex
	last   map[string]answer
}

type answer struct {
	addrs []string
	at    time.Time
}

func (c *Bounded) Instances(service string) ([]string, error) {
	addrs, err := c.Lookup(service)
	c.mu.Lock()
	defer c.mu.Unlock()
	if err == nil && len(addrs) > 0 {
		if c.last == nil {
			c.last = map[string]answer{}
		}
		c.last[service] = answer{addrs, c.Now()}
		return addrs, nil
	}
	if a, ok := c.last[service]; ok && c.Now().Sub(a.at) <= c.MaxAge {
		return a.addrs, nil
	}
	return nil, ErrUnknown
}

func TestCacheExpiresAfterFiveMinutes(t *testing.T) {
	now := time.Unix(0, 0)
	up := true
	c := &Bounded{MaxAge: 5 * time.Minute, Now: func() time.Time { return now },
		Lookup: func(string) ([]string, error) {
			if up {
				return []string{"10.0.0.1"}, nil
			}
			return nil, errors.New("down")
		}}
	c.Instances("orders")
	up = false
	now = now.Add(4 * time.Minute)
	if a, err := c.Instances("orders"); err != nil || len(a) != 1 {
		t.Fatalf("4 min: %v %v", a, err)
	}
	now = now.Add(2 * time.Minute)
	if _, err := c.Instances("orders"); !errors.Is(err, ErrUnknown) {
		t.Fatalf("6 min: %v", err)
	}
}
