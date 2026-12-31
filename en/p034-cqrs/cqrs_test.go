package cqrs

import (
	"context"
	"errors"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

const pit = "tour-2027/pit"

func TestCommandThenProjection(t *testing.T) {
	w, r := NewWriteModel(), NewReadModel()
	if err := w.OpenCategory(pit, 100); err != nil {
		t.Fatal(err)
	}
	v, err := w.ReserveSeats(pit, 4)
	if err != nil || v != 2 {
		t.Fatalf("version = %d, err = %v", v, err)
	}
	if _, err := Project(w, r, 0); err != nil {
		t.Fatal(err)
	}
	got, err := r.Get(context.Background(), pit, v)
	if err != nil || got.Remaining != 96 {
		t.Fatalf("vue = %+v, err = %v", got, err)
	}
}

func TestInvariantHoldsEvenWhenViewIsStale(t *testing.T) {
	w, r := NewWriteModel(), NewReadModel()
	_ = w.OpenCategory(pit, 5)
	_, _ = Project(w, r, 0) // the view shows 5 seats
	if _, err := w.ReserveSeats(pit, 5); err != nil {
		t.Fatal(err)
	}
	// the view is not projected: it still shows 5 seats
	row, _ := r.Get(context.Background(), pit, 0)
	if row.Remaining != 5 {
		t.Fatalf("view = %d, want 5 (stale)", row.Remaining)
	}
	if _, err := w.ReserveSeats(pit, 1); !errors.Is(err, ErrSoldOut) {
		t.Fatalf("the command must refuse: err = %v", err)
	}
}

func TestNoOverbookingUnderConcurrency(t *testing.T) {
	w := NewWriteModel()
	_ = w.OpenCategory(pit, 50)
	var ok int32
	var wg sync.WaitGroup
	for i := 0; i < 200; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if _, err := w.ReserveSeats(pit, 1); err == nil {
				atomic.AddInt32(&ok, 1)
			}
		}()
	}
	wg.Wait()
	if ok != 50 {
		t.Fatalf("accepted reservations = %d, want 50", ok)
	}
}

func TestApplyIsIdempotent(t *testing.T) {
	r := NewReadModel()
	e1 := Event{pit, 1, 100}
	e2 := Event{pit, 2, 96}
	for _, e := range []Event{e1, e2, e2, e1} { // at-least-once delivery
		if err := r.Apply(e); err != nil {
			t.Fatal(err)
		}
	}
	row, _ := r.Get(context.Background(), pit, 0)
	if row.Remaining != 96 || row.Version != 2 {
		t.Fatalf("vue = %+v", row)
	}
}

func TestApplyRefusesGaps(t *testing.T) {
	r := NewReadModel()
	_ = r.Apply(Event{pit, 1, 100})
	if err := r.Apply(Event{pit, 3, 90}); !errors.Is(err, ErrGap) {
		t.Fatalf("err = %v, want ErrGap", err)
	}
	_ = r.Apply(Event{pit, 2, 96})
	if err := r.Apply(Event{pit, 3, 90}); err != nil {
		t.Fatal(err)
	}
}

func TestReadYourWritesWaitsForProjection(t *testing.T) {
	w, r := NewWriteModel(), NewReadModel()
	_ = w.OpenCategory(pit, 100)
	v, _ := w.ReserveSeats(pit, 2)
	go func() {
		time.Sleep(20 * time.Millisecond) // projection lag
		_, _ = Project(w, r, 0)
	}()
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	row, err := r.Get(ctx, pit, v)
	if err != nil || row.Remaining != 98 {
		t.Fatalf("vue = %+v, err = %v", row, err)
	}
}

func TestReadYourWritesTimesOutAsStale(t *testing.T) {
	w, r := NewWriteModel(), NewReadModel()
	_ = w.OpenCategory(pit, 100)
	_, _ = Project(w, r, 0)
	v, _ := w.ReserveSeats(pit, 2) // never projected
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Millisecond)
	defer cancel()
	row, err := r.Get(ctx, pit, v)
	if !errors.Is(err, ErrStale) || row.Remaining != 100 {
		t.Fatalf("vue = %+v, err = %v", row, err)
	}
}

func TestInvalidCommands(t *testing.T) {
	w := NewWriteModel()
	if _, err := w.ReserveSeats("unknown", 1); !errors.Is(err, ErrInvalid) {
		t.Fatalf("err = %v", err)
	}
	_ = w.OpenCategory(pit, 10)
	if _, err := w.ReserveSeats(pit, 0); !errors.Is(err, ErrInvalid) {
		t.Fatalf("err = %v", err)
	}
	if err := w.OpenCategory(pit, 10); !errors.Is(err, ErrInvalid) {
		t.Fatalf("double opening accepted")
	}
}
