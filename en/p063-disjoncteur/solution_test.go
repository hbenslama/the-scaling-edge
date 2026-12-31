package breaker

import (
	"errors"
	"math"
	"sync"
	"testing"
	"time"
)

// Solution to the exercise of entry P063. Statement and explanation:
// solutions/, at the root of the repository.

// Window keeps the results of the last Span seconds, one slot per second.
type Window struct {
	Span     int // 10 seconds
	MinCalls int // 20 calls
	MaxRate  float64
	Now      func() time.Time
	slots    map[int64][2]int // second -> {calls, failures}
}

func (w *Window) Record(failed bool) {
	s := w.Now().Unix()
	v := w.slots[s]
	v[0]++
	if failed {
		v[1]++
	}
	w.slots[s] = v
}

func (w *Window) Trip() bool {
	calls, failures := 0, 0
	for s, v := range w.slots {
		if s <= w.Now().Unix()-int64(w.Span) {
			delete(w.slots, s) // ① out of the window
			continue
		}
		calls += v[0]
		failures += v[1]
	}
	return calls >= w.MinCalls && float64(failures) >= w.MaxRate*float64(calls) // ②
}

// Rated reuses the entry's breaker: the window decides when to open, the breaker keeps
// the open and half-open states. One call at a time, to stay readable.
type Rated struct {
	mu sync.Mutex
	b  *Breaker
	w  *Window
}

func NewRated(cfg Config, w *Window) *Rated {
	cfg.Now, cfg.FailureThreshold = w.Now, math.MaxInt // ③ the consecutive counter is no longer used
	return &Rated{b: New(cfg), w: w}
}

func (r *Rated) Do(fn func() error) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	was := r.b.State()
	err := r.b.Do(fn)
	if errors.Is(err, ErrOpen) {
		return err
	}
	if was == HalfOpen {
		clear(r.w.slots) // ④ after a trial, start again from an empty window
		return err
	}
	r.w.Record(r.b.cfg.IsFailure(err))
	if r.w.Trip() {
		r.b.mu.Lock()
		r.b.setState(Open)
		r.b.mu.Unlock()
	}
	return err
}

func TestHalfFailingDependencyOpensTheCircuit(t *testing.T) {
	now := time.Unix(1_000, 0)
	clock := func() time.Time { return now }
	flaky := func(i int) func() error {
		return func() error {
			if i%2 == 0 {
				return errors.New("503")
			}
			return nil
		}
	}
	// The entry's consecutive counter sees nothing: every other success resets it.
	plain := New(Config{FailureThreshold: 5, Now: clock})
	r := NewRated(Config{OpenTimeout: 30 * time.Second},
		&Window{Span: 10, MinCalls: 20, MaxRate: 0.5, Now: clock, slots: map[int64][2]int{}})
	opened := 0
	for i := range 40 {
		plain.Do(flaky(i))
		if err := r.Do(flaky(i)); errors.Is(err, ErrOpen) && opened == 0 {
			opened = i
		}
		now = now.Add(100 * time.Millisecond)
	}
	if plain.State() != Closed {
		t.Fatal("the consecutive counter was not supposed to open")
	}
	if opened != 20 { // refused from the 21st call
		t.Fatalf("opened at call %d", opened)
	}
	now = now.Add(31 * time.Second)
	if err := r.Do(func() error { return nil }); err != nil || r.b.State() != Closed {
		t.Fatalf("the successful trial must close: %v %v", err, r.b.State())
	}
}

func TestFewCallsNeverOpen(t *testing.T) {
	now := time.Unix(1_000, 0)
	w := &Window{Span: 10, MinCalls: 20, MaxRate: 0.5, Now: func() time.Time { return now }, slots: map[int64][2]int{}}
	for range 60 { // one failure per second: never more than 10 calls in the window
		w.Record(true)
		if w.Trip() {
			t.Fatal("fewer than 20 calls")
		}
		now = now.Add(time.Second)
	}
}
