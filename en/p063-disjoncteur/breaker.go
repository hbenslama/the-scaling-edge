// Package breaker implements the P063 Circuit Breaker pattern
// from the book The Scaling Edge. Tested companion code: go test -race ./...
package breaker

import (
	"context"
	"errors"
	"sync"
	"time"
)

// ErrOpen is returned without calling the dependency when the circuit is open.
var ErrOpen = errors.New("breaker: circuit open")

// State is the state of the circuit breaker.
type State int

const (
	Closed   State = iota // current flows: calls reach the dependency
	Open                  // the circuit is cut: immediate failure
	HalfOpen              // a few trial calls test the recovery
)

func (s State) String() string {
	return [...]string{"closed", "open", "half-open"}[s]
}

// Config tunes the circuit breaker.
type Config struct {
	FailureThreshold int                  // consecutive failures before opening
	OpenTimeout      time.Duration        // open duration before trials
	HalfOpenProbes   int                  // successful trials required to close again
	IsFailure        func(error) bool     // which errors count
	OnStateChange    func(from, to State) // log and metrics
	Now              func() time.Time     // clock that tests can inject
}

// Breaker protects the calls to a dependency.
type Breaker struct {
	mu         sync.Mutex
	cfg        Config
	state      State
	failures   int       // consecutive failures in the closed state
	successes  int       // successful trials in the half-open state
	probes     int       // trials in flight in the half-open state
	openedAt   time.Time // time of the last opening
	generation uint64    // changes on every transition
}

// New creates a closed circuit breaker, with cautious default values.
func New(cfg Config) *Breaker {
	if cfg.FailureThreshold <= 0 {
		cfg.FailureThreshold = 5
	}
	if cfg.OpenTimeout <= 0 {
		cfg.OpenTimeout = 30 * time.Second
	}
	if cfg.HalfOpenProbes <= 0 {
		cfg.HalfOpenProbes = 1
	}
	if cfg.IsFailure == nil {
		cfg.IsFailure = DefaultIsFailure
	}
	if cfg.Now == nil {
		cfg.Now = time.Now
	}
	return &Breaker{cfg: cfg}
}

// DefaultIsFailure counts every error, except cancellation by the caller.
func DefaultIsFailure(err error) bool {
	return err != nil && !errors.Is(err, context.Canceled)
}

// State returns the current state, taking the elapsed open duration into account.
func (b *Breaker) State() State {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.state == Open && b.cfg.Now().Sub(b.openedAt) >= b.cfg.OpenTimeout {
		return HalfOpen
	}
	return b.state
}

// Do runs fn if the circuit allows it, then records the result.
func (b *Breaker) Do(fn func() error) error {
	gen, err := b.before()
	if err != nil {
		return err // ① immediate failure, the dependency is not called
	}
	err = fn()
	b.after(gen, err)
	return err
}

func (b *Breaker) before() (uint64, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.state == Open {
		if b.cfg.Now().Sub(b.openedAt) < b.cfg.OpenTimeout {
			return 0, ErrOpen
		}
		b.setState(HalfOpen) // ② the delay has elapsed: trials are allowed
	}
	if b.state == HalfOpen {
		if b.probes >= b.cfg.HalfOpenProbes {
			return 0, ErrOpen // ③ trials are limited, the rest waits
		}
		b.probes++
	}
	return b.generation, nil
}

func (b *Breaker) after(gen uint64, err error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if gen != b.generation {
		return // ④ result of a call started before a transition: ignored
	}
	failed := b.cfg.IsFailure(err)
	switch b.state {
	case Closed:
		if !failed {
			b.failures = 0
			return
		}
		b.failures++
		if b.failures >= b.cfg.FailureThreshold {
			b.setState(Open) // ⑤ threshold reached: cut
		}
	case HalfOpen:
		if failed {
			b.setState(Open) // ⑥ a trial fails: cut again
			return
		}
		b.successes++
		if b.successes >= b.cfg.HalfOpenProbes {
			b.setState(Closed) // ⑦ the dependency answers: close
		}
	}
}

func (b *Breaker) setState(to State) {
	from := b.state
	b.state = to
	b.generation++
	b.failures, b.successes, b.probes = 0, 0, 0
	if to == Open {
		b.openedAt = b.cfg.Now()
	}
	if b.cfg.OnStateChange != nil && from != to {
		b.cfg.OnStateChange(from, to)
	}
}
