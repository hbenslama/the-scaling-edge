package bulkhead

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"
)

// Corrigé de l'exercice de la fiche P064. Énoncé et explication :
// corriges/, à la racine du dépôt.

// Exports : deux par organisateur, six en tout.
type Exports struct {
	mu    sync.Mutex
	total *Bulkhead
	each  map[string]*Bulkhead
}

func (e *Exports) Do(ctx context.Context, org string, fn func() error) error {
	e.mu.Lock()
	b := e.each[org]
	if b == nil {
		b = New(org, 2, time.Millisecond)
		e.each[org] = b
	}
	e.mu.Unlock()
	return b.Do(ctx, func() error { // ① sa propre cloison d'abord : un organisateur
		return e.total.Do(ctx, fn) // gourmand n'occupe jamais plus de 2 places communes
	})
}

func TestNestedBulkheads(t *testing.T) {
	e := &Exports{total: New("exports", 6, time.Millisecond), each: map[string]*Bulkhead{}}
	started, finish, done := make(chan bool), make(chan bool), make(chan error, 10)
	run := func(org string) {
		go func() {
			done <- e.Do(context.Background(), org, func() error { started <- true; <-finish; return nil })
		}()
	}
	for _, org := range []string{"a", "a", "b", "b", "c"} {
		run(org)
		<-started
	}
	nop := func() error { return nil }
	if err := e.Do(context.Background(), "a", nop); !errors.Is(err, ErrFull) { // a a déjà ses 2 exports
		t.Fatalf("a: %v", err)
	}
	run("d") // sixième et dernière place commune
	<-started
	if err := e.Do(context.Background(), "e", func() error { return nil }); !errors.Is(err, ErrFull) {
		t.Fatalf("septième export: %v", err)
	}
	close(finish)
	for range 6 {
		if err := <-done; err != nil {
			t.Fatal(err)
		}
	}
	if err := e.Do(context.Background(), "a", func() error { return nil }); err != nil {
		t.Fatal("places non rendues:", err)
	}
}
