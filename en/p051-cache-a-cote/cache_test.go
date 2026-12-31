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
	now = now.Add(12 * time.Second) // beyond ttl + 10%
	s.Get("k")
	if s.Loads != 2 {
		t.Fatalf("want 2 reads, got %d", s.Loads)
	}
}

func TestErrorNotCached(t *testing.T) {
	d := &db{err: errors.New("outage")}
	s := New(d, time.Minute)
	if _, err := s.Get("k"); err == nil {
		t.Fatal("error expected")
	}
	d.err, d.v = nil, "ok"
	if v, _ := s.Get("k"); v != "ok" {
		t.Fatalf("got %q", v)
	}
}
