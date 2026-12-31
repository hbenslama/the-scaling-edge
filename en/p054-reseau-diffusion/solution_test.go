package cdn

import (
	"fmt"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

// Solution to the exercise of entry P054. Statement and explanation:
// solutions/, at the root of the repository.

// SWR : after max-age, the old response is served while a copy reloads.
type SWR struct {
	Fresh, Stale time.Duration
	Origin       Origin
	Now          func() time.Time
	mu           sync.Mutex
	m            map[string]*page
	wg           sync.WaitGroup
}

type page struct {
	r         Response
	at        time.Time
	reloading bool
}

func (e *SWR) Get(path string) Response {
	e.mu.Lock()
	defer e.mu.Unlock()
	p := e.m[path]
	if p == nil || e.Now().Sub(p.at) >= e.Fresh+e.Stale {
		p = &page{r: e.Origin(path), at: e.Now()} // ① nothing usable: wait for the origin
		e.m[path] = p
		return p.r
	}
	if e.Now().Sub(p.at) >= e.Fresh && !p.reloading {
		p.reloading = true // ② only one reload at a time
		e.wg.Add(1)
		go func() {
			defer e.wg.Done()
			r := e.Origin(path)
			e.mu.Lock()
			defer e.mu.Unlock()
			e.m[path] = &page{r: r, at: e.Now()}
		}()
	}
	return p.r // ③ immediate response
}

func TestStaleWhileRevalidate(t *testing.T) {
	now := time.Unix(0, 0)
	var calls atomic.Int32
	e := &SWR{Fresh: time.Minute, Stale: time.Minute, Now: func() time.Time { return now }, m: map[string]*page{},
		Origin: func(string) Response { return Response{Body: fmt.Sprint("v", calls.Add(1))} }}
	check := func(want string) {
		t.Helper()
		if got := e.Get("/e42").Body; got != want {
			t.Fatalf("%s, want %s", got, want)
		}
	}
	check("v1")
	now = now.Add(70 * time.Second)
	check("v1") // stale, but served right away
	e.wg.Wait()
	check("v2")
	now = now.Add(10 * time.Minute)
	check("v3") // too old: wait for the origin
}
