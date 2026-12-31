package cdn

import (
	"testing"
	"time"
)

func TestExpiry(t *testing.T) {
	now := time.Unix(0, 0)
	e := NewEdge(func(string) Response {
		return Response{CacheControl: "public, s-maxage=60"}
	})
	e.Now = func() time.Time { return now }
	e.Get("/a")
	now = now.Add(61 * time.Second)
	e.Get("/a")
	if e.Misses != 2 {
		t.Fatalf("obtenu %d", e.Misses)
	}
}

func TestNoDirectiveNotCached(t *testing.T) {
	e := NewEdge(func(string) Response { return Response{} })
	e.Get("/a")
	e.Get("/a")
	if e.Misses != 2 {
		t.Fatalf("obtenu %d", e.Misses)
	}
}
