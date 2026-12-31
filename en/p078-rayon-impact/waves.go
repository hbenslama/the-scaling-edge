// Package blast implements the P078 Blast Radius Reduction pattern from
// the book The Scaling Edge: a change goes out in larger and larger waves,
// observed, and stops at the first unhealthy wave.
// Tested companion code: go test -race ./...
package blast

import "fmt"

type Wave struct {
	Name  string
	Share float64 // share of traffic affected by this wave
}

// Rollout applies the change wave by wave.
func Rollout(waves []Wave, apply, revert func(Wave),
	healthy func(Wave) bool) (string, float64) {
	touched := 0.0
	for _, w := range waves {
		apply(w)
		touched += w.Share
		if !healthy(w) { // ① observe before widening
			revert(w) // ② roll back automatically
			return fmt.Sprintf("stopped at %q", w.Name), touched
		}
	}
	return "deployed everywhere", touched // ③ never two regions at once
}
