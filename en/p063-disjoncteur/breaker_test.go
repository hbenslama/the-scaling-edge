package breaker

import (
	"errors"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

var errDown = errors.New("payment unavailable")
var errBusiness = errors.New("card declined")

type clock struct{ t time.Time }

func (c *clock) now() time.Time          { return c.t }
func (c *clock) advance(d time.Duration) { c.t = c.t.Add(d) }

func newTestBreaker(c *clock) *Breaker {
	return New(Config{
		FailureThreshold: 3,
		OpenTimeout:      10 * time.Second,
		HalfOpenProbes:   2,
		IsFailure: func(err error) bool {
			return err != nil && !errors.Is(err, errBusiness)
		},
		Now: c.now,
	})
}

func fail() error { return errDown }
func ok() error   { return nil }

func TestOpensAfterThreshold(t *testing.T) {
	b := newTestBreaker(&clock{t: time.Unix(0, 0)})
	for i := 0; i < 3; i++ {
		_ = b.Do(fail)
	}
	if b.State() != Open {
		t.Fatalf("state = %v, want open", b.State())
	}
	called := false
	err := b.Do(func() error { called = true; return nil })
	if !errors.Is(err, ErrOpen) || called {
		t.Fatalf("open circuit: err = %v, called = %v", err, called)
	}
}

func TestSuccessResetsConsecutiveFailures(t *testing.T) {
	b := newTestBreaker(&clock{t: time.Unix(0, 0)})
	_ = b.Do(fail)
	_ = b.Do(fail)
	_ = b.Do(ok)
	_ = b.Do(fail)
	if b.State() != Closed {
		t.Fatalf("state = %v, want closed", b.State())
	}
}

func TestBusinessErrorsDoNotTrip(t *testing.T) {
	b := newTestBreaker(&clock{t: time.Unix(0, 0)})
	for i := 0; i < 10; i++ {
		_ = b.Do(func() error { return errBusiness })
	}
	if b.State() != Closed {
		t.Fatalf("a business error opened the circuit")
	}
}

func TestHalfOpenClosesAfterSuccessfulProbes(t *testing.T) {
	c := &clock{t: time.Unix(0, 0)}
	b := newTestBreaker(c)
	for i := 0; i < 3; i++ {
		_ = b.Do(fail)
	}
	c.advance(10 * time.Second)
	if b.State() != HalfOpen {
		t.Fatalf("state = %v, want half-open", b.State())
	}
	if err := b.Do(ok); err != nil {
		t.Fatal(err)
	}
	if b.State() != HalfOpen {
		t.Fatalf("a single trial must not be enough")
	}
	if err := b.Do(ok); err != nil {
		t.Fatal(err)
	}
	if b.State() != Closed {
		t.Fatalf("state = %v, want closed", b.State())
	}
}

func TestHalfOpenFailureReopensForFullTimeout(t *testing.T) {
	c := &clock{t: time.Unix(0, 0)}
	b := newTestBreaker(c)
	for i := 0; i < 3; i++ {
		_ = b.Do(fail)
	}
	c.advance(10 * time.Second)
	_ = b.Do(fail)
	if b.State() != Open {
		t.Fatalf("state = %v, want open", b.State())
	}
	c.advance(9 * time.Second)
	if err := b.Do(ok); !errors.Is(err, ErrOpen) {
		t.Fatalf("the open duration must start again from zero")
	}
}

func TestHalfOpenLimitsConcurrentProbes(t *testing.T) {
	c := &clock{t: time.Unix(0, 0)}
	b := newTestBreaker(c)
	for i := 0; i < 3; i++ {
		_ = b.Do(fail)
	}
	c.advance(10 * time.Second)

	release := make(chan struct{})
	var started, rejected int32
	var wg sync.WaitGroup
	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			err := b.Do(func() error {
				atomic.AddInt32(&started, 1)
				<-release
				return nil
			})
			if errors.Is(err, ErrOpen) {
				atomic.AddInt32(&rejected, 1)
			}
		}()
	}
	for atomic.LoadInt32(&started)+atomic.LoadInt32(&rejected) < 10 {
		time.Sleep(time.Millisecond)
	}
	close(release)
	wg.Wait()
	if started != 2 || rejected != 8 {
		t.Fatalf("trials = %d, rejections = %d, want 2 and 8", started, rejected)
	}
	if b.State() != Closed {
		t.Fatalf("state = %v, want closed", b.State())
	}
}

func TestStaleResultIsIgnored(t *testing.T) {
	c := &clock{t: time.Unix(0, 0)}
	b := newTestBreaker(c)
	slow := make(chan struct{})
	done := make(chan struct{})
	go func() {
		_ = b.Do(func() error { <-slow; return errDown })
		close(done)
	}()
	time.Sleep(10 * time.Millisecond)
	for i := 0; i < 3; i++ {
		_ = b.Do(fail)
	}
	c.advance(10 * time.Second)
	_ = b.Do(ok)
	_ = b.Do(ok) // the circuit is closed again
	close(slow)  // the slow call, started before the opening, fails now
	<-done
	if b.State() != Closed {
		t.Fatalf("a stale result changed the state")
	}
}

func TestOnStateChangeIsCalled(t *testing.T) {
	var transitions []string
	c := &clock{t: time.Unix(0, 0)}
	b := New(Config{
		FailureThreshold: 1,
		OpenTimeout:      time.Second,
		Now:              c.now,
		OnStateChange: func(from, to State) {
			transitions = append(transitions, from.String()+" > "+to.String())
		},
	})
	_ = b.Do(fail)
	c.advance(time.Second)
	_ = b.Do(ok)
	want := []string{"closed > open", "open > half-open", "half-open > closed"}
	if len(transitions) != len(want) {
		t.Fatalf("transitions = %v", transitions)
	}
	for i := range want {
		if transitions[i] != want[i] {
			t.Fatalf("transitions = %v, want %v", transitions, want)
		}
	}
}
