// Package retry implements the P062 Retry with Exponential Backoff and
// Jitter pattern from the book The Scaling Edge: with a retry budget that
// prevents retry storms.
// Tested companion code: go test -race ./...
package retry

import (
	"context"
	"time"
)

// Policy describes the attempts; Rand and Sleep can be replaced in tests.
type Policy struct {
	Attempts  int
	Base, Cap time.Duration
	Retryable func(error) bool
	Budget    *Budget
	Rand      func() float64
	Sleep     func(context.Context, time.Duration) error
}

// Backoff: full jitter, a draw between 0 and min(Cap, Base × 2^n).
func (p Policy) Backoff(n int) time.Duration {
	ceil := min(p.Cap, p.Base<<n)                  // ① double, capped
	return time.Duration(p.Rand() * float64(ceil)) // ② in [0, ceil)
}

// Do calls fn until success, a permanent error or the last attempt.
// It also returns the waits, for measurement.
func (p Policy) Do(ctx context.Context, fn func() error) ([]time.Duration,
	error) {
	var waits []time.Duration
	var err error
	for n := 0; n < p.Attempts; n++ {
		if err = fn(); err == nil || !p.Retryable(err) {
			return waits, err // ③ success, or an error that will not pass
		}
		if n == p.Attempts-1 || !p.Budget.Allow() {
			break // ④ budget spent: do not add to the storm
		}
		d := p.Backoff(n)
		waits = append(waits, d)
		if e := p.Sleep(ctx, d); e != nil {
			return waits, e // ⑤ the incoming request gave up
		}
	}
	return waits, err
}
