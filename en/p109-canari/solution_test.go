package canary

import (
	"testing"
	"time"
)

// Solution to the exercise of entry P109. Statement and explanation:
// solutions/, at the root of the repository.

type Verdict int

const (
	KeepWaiting Verdict = iota
	Promote
	Abort
)

// Step : 30 minutes before promoting, but stopping stays possible right away.
func Step(elapsed time.Duration, base, can Stats) Verdict {
	if can.Requests < 500 {
		return KeepWaiting
	}
	if Judge(base, can, 0.005, 1.2) != nil {
		return Abort
	}
	if elapsed < 30*time.Minute {
		return KeepWaiting
	}
	return Promote
}

func TestThirtyMinutesBeforePromotion(t *testing.T) {
	base := Stats{Requests: 10_000, Errors: 30, P99ms: 200}
	good := Stats{Requests: 1_000, Errors: 3, P99ms: 210}
	bad := Stats{Requests: 1_000, Errors: 40, P99ms: 210}
	for _, c := range []struct {
		after time.Duration
		can   Stats
		want  Verdict
	}{
		{5 * time.Minute, good, KeepWaiting},
		{30 * time.Minute, good, Promote},
		{5 * time.Minute, bad, Abort}, // a failure does not wait for the end of the step
		{2 * time.Hour, Stats{Requests: 40}, KeepWaiting},
	} {
		if got := Step(c.after, base, c.can); got != c.want {
			t.Errorf("%v %+v: %d", c.after, c.can, got)
		}
	}
}
