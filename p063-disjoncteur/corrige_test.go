package breaker

import (
	"errors"
	"math"
	"sync"
	"testing"
	"time"
)

// Corrigé de l'exercice de la fiche P063. Énoncé et explication :
// corriges/, à la racine du dépôt.

// Window garde les résultats des Span dernières secondes, une case par seconde.
type Window struct {
	Span     int // 10 secondes
	MinCalls int // 20 appels
	MaxRate  float64
	Now      func() time.Time
	slots    map[int64][2]int // seconde -> {appels, échecs}}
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
			delete(w.slots, s) // ① sorti de la fenêtre
			continue
		}
		calls += v[0]
		failures += v[1]
	}
	return calls >= w.MinCalls && float64(failures) >= w.MaxRate*float64(calls) // ②
}

// Rated réutilise le disjoncteur de la fiche : la fenêtre décide de l'ouverture, lui garde
// les états ouvert et semi-ouvert. Un appel à la fois, pour rester lisible.
type Rated struct {
	mu sync.Mutex
	b  *Breaker
	w  *Window
}

func NewRated(cfg Config, w *Window) *Rated {
	cfg.Now, cfg.FailureThreshold = w.Now, math.MaxInt // ③ le compteur consécutif ne sert plus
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
		clear(r.w.slots) // ④ après un essai, on repart d'une fenêtre vide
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
	// Le compteur consécutif de la fiche ne voit rien : un succès sur deux le remet à zéro.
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
		t.Fatal("le compteur consécutif ne devait pas s'ouvrir")
	}
	if opened != 20 { // refus dès le 21e appel
		t.Fatalf("ouvert à l'appel %d", opened)
	}
	now = now.Add(31 * time.Second)
	if err := r.Do(func() error { return nil }); err != nil || r.b.State() != Closed {
		t.Fatalf("l'essai réussi doit refermer: %v %v", err, r.b.State())
	}
}

func TestFewCallsNeverOpen(t *testing.T) {
	now := time.Unix(1_000, 0)
	w := &Window{Span: 10, MinCalls: 20, MaxRate: 0.5, Now: func() time.Time { return now }, slots: map[int64][2]int{}}
	for range 60 { // un échec par seconde : jamais plus de 10 appels dans la fenêtre
		w.Record(true)
		if w.Trip() {
			t.Fatal("moins de 20 appels")
		}
		now = now.Add(time.Second)
	}
}
