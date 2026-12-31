package ratelimit

import (
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
)

// Solution to the exercise of entry P018. Statement and explanation:
// solutions/, at the root of the repository.

// Concurrent limits requests in flight per client, whatever their rate.
type Concurrent struct {
	Max  int
	mu   sync.Mutex
	busy map[string]int
}

func (c *Concurrent) Middleware(key func(*http.Request) string, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		k := key(r)
		if !c.enter(k) {
			http.Error(w, "too many concurrent requests", http.StatusTooManyRequests)
			return
		}
		defer c.leave(k) // given back even on panic
		next.ServeHTTP(w, r)
	})
}

func (c *Concurrent) enter(k string) bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.busy[k] >= c.Max {
		return false
	}
	if c.busy == nil {
		c.busy = map[string]int{}
	}
	c.busy[k]++
	return true
}

func (c *Concurrent) leave(k string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.busy[k]--; c.busy[k] == 0 {
		delete(c.busy, k)
	}
}

func TestTwoReportsAtOnce(t *testing.T) {
	started, finish := make(chan bool), make(chan bool)
	h := (&Concurrent{Max: 2}).Middleware(func(r *http.Request) string { return r.Header.Get("X-Key") },
		http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { started <- true; <-finish }))
	call := func(key string) int {
		r := httptest.NewRequest("GET", "/reports", nil)
		r.Header.Set("X-Key", key)
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, r)
		return rec.Code
	}
	done := make(chan int, 4)
	for range 2 {
		go func() { done <- call("alice") }()
		<-started
	}
	if code := call("alice"); code != 429 {
		t.Fatalf("third: %d", code)
	}
	go func() { done <- call("bob") }() // another client is not blocked
	<-started
	close(finish)
	for range 3 {
		<-done
	}
	go func() { done <- call("alice") }()
	<-started
	if code := <-done; code != 200 {
		t.Fatalf("slot not given back: %d", code)
	}
}
