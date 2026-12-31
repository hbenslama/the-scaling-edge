// Package slo implements the P114 Service Level Objectives and Error
// Budgets pattern from the book The Scaling Edge.
// Tested companion code: go test -race ./...
package slo

// SLO: an objective over a sliding window, 99.9% of the
// requests served successfully in under 300 ms over 30 days for example.
type SLO struct {
	Target float64 // 0.999
	Days   int     // 30
}

// Budget: the share of failures allowed over the window.
func (s SLO) Budget() float64 {
	return 1 - s.Target // ① 99.9% leaves 0.1% of failures
}

// Remaining: share of the budget still available, negative if exceeded.
func (s SLO) Remaining(good, total int) float64 {
	if total == 0 {
		return 1
	}
	bad := float64(total-good) / float64(total)
	return 1 - bad/s.Budget() // ② 0.04% failures: 60% left
}

// BurnRate: speed of consumption; 1 exhausts the budget in exactly
// one window.
func (s SLO) BurnRate(good, total int) float64 {
	if total == 0 {
		return 0
	}
	return float64(total-good) / float64(total) / s.Budget() // ③
}

// Policy: what the team wrote and signed in advance.
func Policy(remaining float64) string {
	switch {
	case remaining <= 0: // ④ budget exhausted
		return "freeze: only reliability fixes ship"
	case remaining < 0.25:
		return "caution: slow canary releases, reliability review"
	}
	return "normal: keep shipping"
}
