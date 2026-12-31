// Package stamps implements the P010 Deployment Stamps pattern from the
// book The Scaling Edge: a catalog of stamps, each a complete
// installation, and the rule that chooses where to host a new organizer.
// Tested companion code: go test -race ./...
package stamps

import (
	"errors"
	"slices"
)

// Stamp: a complete installation of Scena in one region.
type Stamp struct {
	ID        string
	Region    string // "eu-west", "ca-central"...
	Ring      int    // 0: gets new releases first
	Dedicated string // non-empty: reserved for one organizer
	Tenants   int
	Max       int
}

// Request: what a new organizer requires.
type Request struct {
	Tenant  string
	Regions []string // regions allowed by data residency
}

var ErrNoStamp = errors.New("stamps: no compliant stamp, deploy one")

// Choose applies the rules in order: dedicated, residency, capacity.
func Choose(catalog []Stamp, req Request) (Stamp, error) {
	var ok []Stamp
	for _, s := range catalog {
		if s.Dedicated == req.Tenant && s.Dedicated != "" {
			return s, nil // ① a dedicated stamp wins
		}
		if s.Dedicated == "" && slices.Contains(req.Regions, s.Region) &&
			s.Tenants < s.Max { // ② residency, then capacity
			ok = append(ok, s)
		}
	}
	if len(ok) == 0 {
		return Stamp{}, ErrNoStamp
	}
	return slices.MinFunc(ok, func(a, b Stamp) int { // ③ the least full
		return a.Tenants*b.Max - b.Tenants*a.Max
	}), nil
}

// Waves orders the stamps by ring: a release moves from one ring
// to the next, never to all of them at once.
func Waves(catalog []Stamp) [][]string {
	var out [][]string
	for _, s := range catalog {
		for len(out) <= s.Ring {
			out = append(out, nil)
		}
		out[s.Ring] = append(out[s.Ring], s.ID)
	}
	return out
}
