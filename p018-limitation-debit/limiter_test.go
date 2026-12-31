package ratelimit

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"
)

func clock(l *Limiter) *time.Time {
	t := time.Unix(0, 0)
	l.now = func() time.Time { return t }
	return &t
}

func TestBurstThenRate(t *testing.T) {
	l := New(10, 5)
	now := clock(l)
	for i := range 5 {
		if ok, _ := l.Allow("k"); !ok {
			t.Fatalf("rafale refusée à %d", i)
		}
	}
	ok, wait := l.Allow("k")
	if ok || wait != 100*time.Millisecond {
		t.Fatalf("ok=%v wait=%v", ok, wait)
	}
	*now = now.Add(100 * time.Millisecond)
	if ok, _ := l.Allow("k"); !ok {
		t.Fatal("jeton non rendu")
	}
	*now = now.Add(time.Hour)
	n := 0
	for {
		if ok, _ := l.Allow("k"); !ok {
			break
		}
		n++
	}
	if n != 5 {
		t.Fatalf("plafond de rafale dépassé : %d", n)
	}
}

func TestKeysAreIndependent(t *testing.T) {
	l := New(1, 1)
	clock(l)
	l.Allow("a")
	if ok, _ := l.Allow("b"); !ok {
		t.Fatal("b pénalisé par a")
	}
}

func TestMiddleware(t *testing.T) {
	l := New(1, 2)
	clock(l)
	h := l.Middleware(func(r *http.Request) string { return r.Header.Get("X-Key") },
		http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { fmt.Fprint(w, "ok") }))
	codes := []int{}
	for range 3 {
		req := httptest.NewRequest("GET", "/", nil)
		req.Header.Set("X-Key", "p1")
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		codes = append(codes, rec.Code)
		if rec.Code == 429 && rec.Header().Get("Retry-After") != "1" {
			t.Fatal(rec.Header())
		}
	}
	if fmt.Sprint(codes) != "[200 200 429]" {
		t.Fatal(codes)
	}
}

func TestConcurrent(t *testing.T) {
	l := New(0.0001, 100)
	clock(l)
	var wg sync.WaitGroup
	var mu sync.Mutex
	ok := 0
	for range 300 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if a, _ := l.Allow("k"); a {
				mu.Lock()
				ok++
				mu.Unlock()
			}
		}()
	}
	wg.Wait()
	if ok != 100 {
		t.Fatalf("acceptées = %d", ok)
	}
}
