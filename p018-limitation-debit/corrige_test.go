package ratelimit

import (
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
)

// Corrigé de l'exercice de la fiche P018. Énoncé et explication :
// corriges/, à la racine du dépôt.

// Concurrent limite les requêtes en cours par client, quel que soit leur débit.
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
		defer c.leave(k) // rendu même en cas de panique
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
		t.Fatalf("troisième: %d", code)
	}
	go func() { done <- call("bob") }() // un autre client n'est pas bloqué
	<-started
	close(finish)
	for range 3 {
		<-done
	}
	go func() { done <- call("alice") }()
	<-started
	if code := <-done; code != 200 {
		t.Fatalf("place non rendue: %d", code)
	}
}
