package idem

import (
	"context"
	"errors"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestDuplicateIgnored(t *testing.T) {
	s := NewStore(time.Hour, time.Minute)
	var n int
	eff := func(context.Context) error { n++; return nil }
	a, _ := s.Handle(context.Background(), "m1", eff)
	b, _ := s.Handle(context.Background(), "m1", eff)
	if !a || b || n != 1 {
		t.Fatal(a, b, n)
	}
}

func TestFailureAllowsRetry(t *testing.T) {
	s := NewStore(time.Hour, time.Minute)
	_, err := s.Handle(context.Background(), "m1", func(context.Context) error { return errors.New("x") })
	if err == nil {
		t.Fatal()
	}
	ok, err := s.Handle(context.Background(), "m1", func(context.Context) error { return nil })
	if !ok || err != nil {
		t.Fatal(ok, err)
	}
}

func TestConcurrentDuplicates(t *testing.T) {
	s := NewStore(time.Hour, time.Minute)
	var applied atomic.Int32
	var wg sync.WaitGroup
	for range 50 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			s.Handle(context.Background(), "pay-1", func(context.Context) error {
				applied.Add(1)
				time.Sleep(5 * time.Millisecond)
				return nil
			})
		}()
	}
	wg.Wait()
	if applied.Load() != 1 {
		t.Fatalf("debited %d times", applied.Load())
	}
}

func TestLeaseExpiryAndPurge(t *testing.T) {
	now := time.Unix(0, 0)
	s := NewStore(time.Hour, time.Minute)
	s.now = func() time.Time { return now }
	s.seen["m"] = &state{until: now.Add(time.Minute)} // dead consumer
	if _, err := s.Handle(context.Background(), "m", func(context.Context) error { return nil }); !errors.Is(err, ErrInProgress) {
		t.Fatal(err)
	}
	now = now.Add(2 * time.Minute)
	if ok, _ := s.Handle(context.Background(), "m", func(context.Context) error { return nil }); !ok {
		t.Fatal("expired lease not taken over")
	}
	now = now.Add(2 * time.Hour)
	s.Purge()
	if len(s.seen) != 0 {
		t.Fatal(len(s.seen))
	}
}
