package cacheaside

import (
	"errors"
	"testing"
	"time"
)

type db struct {
	v   string
	err error
}

func (d *db) Load(string) (string, error) { return d.v, d.err }
func (d *db) Save(_, v string) error      { d.v = v; return nil }

func TestExpiry(t *testing.T) {
	now := time.Unix(0, 0)
	s := New(&db{v: "a"}, 10*time.Second)
	s.Now = func() time.Time { return now }
	s.Get("k")
	now = now.Add(12 * time.Second) // au-delà de ttl + 10 %
	s.Get("k")
	if s.Loads != 2 {
		t.Fatalf("attendu 2 lectures, obtenu %d", s.Loads)
	}
}

func TestErrorNotCached(t *testing.T) {
	d := &db{err: errors.New("panne")}
	s := New(d, time.Minute)
	if _, err := s.Get("k"); err == nil {
		t.Fatal("erreur attendue")
	}
	d.err, d.v = nil, "ok"
	if v, _ := s.Get("k"); v != "ok" {
		t.Fatalf("obtenu %q", v)
	}
}
