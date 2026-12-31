// Package chaos implements the P070 Chaos Engineering pattern from the
// book The Scaling Edge: an experiment states a hypothesis about the
// steady state, injects a failure, measures, and stops by itself if the
// impact exceeds the limit set.
// Tested companion code: go test -race ./...
package chaos

import (
	"fmt"
)

// pct writes 0.995 as "99.5%".
func pct(v float64) string {
	return fmt.Sprintf("%.1f%%", v*100)
}

type Experiment struct {
	Name     string
	Measure  func() float64 // order success rate, from 0 to 1
	Expect   float64        // hypothesis: at least this value
	AbortAt  float64        // guardrail: immediate stop below it
	Inject   func()
	Rollback func()
	Rounds   int
}

func (e Experiment) Run() string {
	if e.Measure() < e.Expect {
		return "no experiment: the system is already unwell" // ①
	}
	e.Inject()
	defer e.Rollback() // ② the failure is always removed
	worst := 1.0
	for range e.Rounds {
		v := e.Measure()
		worst = min(worst, v)
		if v < e.AbortAt {
			return "aborted: " + pct(v) + " success" // ③
		}
	}
	if worst < e.Expect {
		return "hypothesis refuted: " + pct(worst)
	}
	return "hypothesis held: " + pct(worst) + " at worst"
}
