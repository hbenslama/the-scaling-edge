package es

import (
	"errors"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

var t0 = time.Date(2027, 1, 10, 10, 0, 0, 0, time.UTC)

func TestFoldAndTimeTravel(t *testing.T) {
	evs := []Event{
		{Kind: "opened", Seats: 100, At: t0},
		{Kind: "reserved", Seats: 4, At: t0.Add(time.Minute)},
		{Kind: "reserved", Seats: 2, At: t0.Add(2 * time.Minute)},
		{Kind: "cancelled", Seats: 4, At: t0.Add(time.Hour)},
	}
	if s := Fold(evs, time.Time{}); s.Reserved != 2 || s.Version != 4 {
		t.Fatal(s)
	}
	if s := Fold(evs, t0.Add(30*time.Minute)); s.Reserved != 6 {
		t.Fatal("état passé faux", s)
	}
}

func TestReserveRule(t *testing.T) {
	s := Show{Capacity: 10, Reserved: 8}
	if _, err := Reserve(s, 3, "c", t0); !errors.Is(err, ErrSoldOut) {
		t.Fatal(err)
	}
}

func TestNoOversellUnderConcurrency(t *testing.T) {
	st := NewStore()
	st.Append("show", 0, Event{Kind: "opened", Seats: 50, At: t0})
	var ok atomic.Int32
	var wg sync.WaitGroup
	for range 200 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for {
				evs := st.Load("show")
				s := Fold(evs, time.Time{})
				e, err := Reserve(s, 1, "x", t0)
				if err != nil {
					return
				}
				if st.Append("show", s.Version, e) == nil {
					ok.Add(1)
					return
				}
			}
		}()
	}
	wg.Wait()
	if ok.Load() != 50 {
		t.Fatalf("%d places vendues pour 50", ok.Load())
	}
}
