package bulkhead

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"
)

// Solution to the exercise of entry P064. Statement and explanation:
// solutions/, at the root of the repository.

// Exports : two per organizer, six in total.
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
	return b.Do(ctx, func() error { // ① its own bulkhead first: a greedy
		return e.total.Do(ctx, fn) // organizer never holds more than 2 shared slots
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
	if err := e.Do(context.Background(), "a", nop); !errors.Is(err, ErrFull) { // a already has its 2 exports
		t.Fatalf("a: %v", err)
	}
	run("d") // sixth and last shared slot
	<-started
	if err := e.Do(context.Background(), "e", func() error { return nil }); !errors.Is(err, ErrFull) {
		t.Fatalf("seventh export: %v", err)
	}
	close(finish)
	for range 6 {
		if err := <-done; err != nil {
			t.Fatal(err)
		}
	}
	if err := e.Do(context.Background(), "a", func() error { return nil }); err != nil {
		t.Fatal("slots not given back:", err)
	}
}
