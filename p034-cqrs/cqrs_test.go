package cqrs

import (
	"context"
	"errors"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

const fosse = "tour-2027/fosse"

func TestCommandThenProjection(t *testing.T) {
	w, r := NewWriteModel(), NewReadModel()
	if err := w.OpenCategory(fosse, 100); err != nil {
		t.Fatal(err)
	}
	v, err := w.ReserveSeats(fosse, 4)
	if err != nil || v != 2 {
		t.Fatalf("version = %d, err = %v", v, err)
	}
	if _, err := Project(w, r, 0); err != nil {
		t.Fatal(err)
	}
	got, err := r.Get(context.Background(), fosse, v)
	if err != nil || got.Remaining != 96 {
		t.Fatalf("vue = %+v, err = %v", got, err)
	}
}

func TestInvariantHoldsEvenWhenViewIsStale(t *testing.T) {
	w, r := NewWriteModel(), NewReadModel()
	_ = w.OpenCategory(fosse, 5)
	_, _ = Project(w, r, 0) // la vue affiche 5 places
	if _, err := w.ReserveSeats(fosse, 5); err != nil {
		t.Fatal(err)
	}
	// la vue n'est pas projetée : elle affiche encore 5 places
	row, _ := r.Get(context.Background(), fosse, 0)
	if row.Remaining != 5 {
		t.Fatalf("vue = %d, attendu 5 (périmée)", row.Remaining)
	}
	if _, err := w.ReserveSeats(fosse, 1); !errors.Is(err, ErrSoldOut) {
		t.Fatalf("la commande doit refuser : err = %v", err)
	}
}

func TestNoOverbookingUnderConcurrency(t *testing.T) {
	w := NewWriteModel()
	_ = w.OpenCategory(fosse, 50)
	var ok int32
	var wg sync.WaitGroup
	for i := 0; i < 200; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if _, err := w.ReserveSeats(fosse, 1); err == nil {
				atomic.AddInt32(&ok, 1)
			}
		}()
	}
	wg.Wait()
	if ok != 50 {
		t.Fatalf("réservations acceptées = %d, attendu 50", ok)
	}
}

func TestApplyIsIdempotent(t *testing.T) {
	r := NewReadModel()
	e1 := Event{fosse, 1, 100}
	e2 := Event{fosse, 2, 96}
	for _, e := range []Event{e1, e2, e2, e1} { // livraison au moins une fois
		if err := r.Apply(e); err != nil {
			t.Fatal(err)
		}
	}
	row, _ := r.Get(context.Background(), fosse, 0)
	if row.Remaining != 96 || row.Version != 2 {
		t.Fatalf("vue = %+v", row)
	}
}

func TestApplyRefusesGaps(t *testing.T) {
	r := NewReadModel()
	_ = r.Apply(Event{fosse, 1, 100})
	if err := r.Apply(Event{fosse, 3, 90}); !errors.Is(err, ErrGap) {
		t.Fatalf("err = %v, attendu ErrGap", err)
	}
	_ = r.Apply(Event{fosse, 2, 96})
	if err := r.Apply(Event{fosse, 3, 90}); err != nil {
		t.Fatal(err)
	}
}

func TestReadYourWritesWaitsForProjection(t *testing.T) {
	w, r := NewWriteModel(), NewReadModel()
	_ = w.OpenCategory(fosse, 100)
	v, _ := w.ReserveSeats(fosse, 2)
	go func() {
		time.Sleep(20 * time.Millisecond) // décalage de la projection
		_, _ = Project(w, r, 0)
	}()
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	row, err := r.Get(ctx, fosse, v)
	if err != nil || row.Remaining != 98 {
		t.Fatalf("vue = %+v, err = %v", row, err)
	}
}

func TestReadYourWritesTimesOutAsStale(t *testing.T) {
	w, r := NewWriteModel(), NewReadModel()
	_ = w.OpenCategory(fosse, 100)
	_, _ = Project(w, r, 0)
	v, _ := w.ReserveSeats(fosse, 2) // jamais projeté
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Millisecond)
	defer cancel()
	row, err := r.Get(ctx, fosse, v)
	if !errors.Is(err, ErrStale) || row.Remaining != 100 {
		t.Fatalf("vue = %+v, err = %v", row, err)
	}
}

func TestInvalidCommands(t *testing.T) {
	w := NewWriteModel()
	if _, err := w.ReserveSeats("inconnue", 1); !errors.Is(err, ErrInvalid) {
		t.Fatalf("err = %v", err)
	}
	_ = w.OpenCategory(fosse, 10)
	if _, err := w.ReserveSeats(fosse, 0); !errors.Is(err, ErrInvalid) {
		t.Fatalf("err = %v", err)
	}
	if err := w.OpenCategory(fosse, 10); !errors.Is(err, ErrInvalid) {
		t.Fatalf("ouverture en double acceptée")
	}
}
