// Package drplan implements the P076 Disaster Recovery Driven by RPO and
// RTO pattern from the book The Scaling Edge: each service gets its two
// numbers, and the cheapest strategy that meets them.
// Tested companion code: go test -race ./...
package drplan

import "time"

// Strategy: orders of magnitude, to be replaced by the measurements
// of the recovery drills.
type Strategy struct {
	Name     string
	RPO, RTO time.Duration
	Cost     int // relative cost, 1 = the cheapest
}

var Catalog = []Strategy{ // ① from the cheapest to the most expensive
	{"backup and restore", 24 * time.Hour, 12 * time.Hour, 1},
	{"pilot light", time.Minute, 45 * time.Minute, 2},
	{"warm standby", time.Minute, 10 * time.Minute, 3},
	{"actif-actif", 5 * time.Second, time.Minute, 5},
}

// Choose returns the cheapest strategy that meets both objectives.
func Choose(rpo, rto time.Duration) (Strategy, bool) {
	for _, s := range Catalog {
		if s.RPO <= rpo && s.RTO <= rto { // ② both, not one or the other
			return s, true
		}
	}
	return Strategy{}, false // ③ objective out of reach: discuss it
}

// Drill compares the RTO measured during a drill with the objective.
func Drill(target, measured time.Duration) bool {
	return measured <= target // ④ only the measured number counts
}
