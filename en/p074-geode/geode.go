// Package geode implements the P074 Geode pattern from the book The
// Scaling Edge: each region deploys the whole application and reads data
// replicated everywhere; the request goes to the nearest healthy geode.
// Tested companion code: go test -race ./...
package geode

import "time"

// Geode: a complete deployment in one region.
type Geode struct {
	Region  string
	Healthy bool
	RTT     time.Duration // measured from the client, by the edge
}

// Pick chooses the nearest healthy geode; all of them can serve anything.
func Pick(gs []Geode) (string, bool) {
	best, found := Geode{}, false
	for _, g := range gs {
		if !g.Healthy {
			continue // ① a failed geode is simply skipped
		}
		if !found || g.RTT < best.RTT {
			best, found = g, true // ② the nearest one wins
		}
	}
	return best.Region, found // ③ any geode serves everyone
}
