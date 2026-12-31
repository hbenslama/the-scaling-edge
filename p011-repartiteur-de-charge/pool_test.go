package lb

import (
	"errors"
	"sync"
	"testing"
	"time"
)

func TestBusyBackendIsAvoided(t *testing.T) {
	p := NewPool("a", "b")
	// a garde 50 requêtes en cours ; b est libre.
	for range 50 {
		for {
			addr, _, _ := p.Acquire()
			if addr == "a" {
				break
			}
			p.backends[1].inflight-- // on rend b immédiatement
		}
	}
	got := map[string]int{}
	for range 1000 {
		addr, done, _ := p.Acquire()
		got[addr]++
		done(true)
	}
	if got["b"] < 700 {
		t.Fatalf("répartition = %v", got)
	}
}

func TestFailingBackendIsEjectedThenBack(t *testing.T) {
	now := time.Unix(0, 0)
	p := NewPool("a", "b")
	p.now = func() time.Time { return now }
	for i := 0; i < 3; {
		addr, done, _ := p.Acquire()
		done(addr != "a")
		if addr == "a" {
			i++
		}
	}
	for range 200 {
		addr, done, _ := p.Acquire()
		if addr == "a" {
			t.Fatal("instance retirée encore choisie")
		}
		done(true)
	}
	now = now.Add(11 * time.Second)
	seen := false
	for range 200 {
		addr, done, _ := p.Acquire()
		seen = seen || addr == "a"
		done(true)
	}
	if !seen {
		t.Fatal("instance jamais réintégrée")
	}
}

func TestAllDown(t *testing.T) {
	p := NewPool("a")
	p.MaxFails = 1
	_, done, _ := p.Acquire()
	done(false)
	if _, _, err := p.Acquire(); !errors.Is(err, ErrNoBackend) {
		t.Fatalf("err = %v", err)
	}
}

func TestConcurrent(t *testing.T) {
	p := NewPool("a", "b", "c")
	var wg sync.WaitGroup
	for range 100 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, done, err := p.Acquire()
			if err == nil {
				done(true)
			}
		}()
	}
	wg.Wait()
	for _, b := range p.backends {
		if b.inflight != 0 {
			t.Fatalf("%s inflight = %d", b.Addr, b.inflight)
		}
	}
}
