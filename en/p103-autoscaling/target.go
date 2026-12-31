// Package autoscaling implements the P103 Reactive and Predictive
// Autoscaling pattern from the book The Scaling Edge: a loop aims at a
// target utilization, scales up fast, scales down slowly, and a forecast
// prepares capacity before known peaks.
// Tested companion code: go test -race ./...
package autoscaling

import "math"

type Policy struct {
	Target   float64 // target utilization, 0.6 of the CPU for example
	Min, Max int
	Window   int // number of decisions kept before scaling down
	recent   []int
}

// Desired computes the desired instance count by target tracking.
func (p *Policy) Desired(current int, utilization float64) int {
	raw := int(math.Ceil(float64(current) * utilization / p.Target)) // ①
	raw = max(p.Min, min(p.Max, raw))                                // ②
	p.recent = append(p.recent, raw)
	if len(p.recent) > p.Window {
		p.recent = p.recent[1:]
	}
	best := 0
	// ③ scale up at once; scale down only if the whole window
	// asks for it
	for _, r := range p.recent {
		best = max(best, r)
	}
	return best
}
