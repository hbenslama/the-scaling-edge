// Package cochange implements the P006 Decompose by Business Capability
// pattern from the book The Scaling Edge: measure, in the Git history,
// which modules change together. Two well-split capabilities rarely change
// in the same commit.
// Tested companion code: go test -race ./...
package cochange

import (
	"cmp"
	"slices"
)

// Pair: two modules and the share of commits where they change together.
type Pair struct {
	A, B   string
	Shared int     // commits touching A and B
	Ratio  float64 // Shared / commits touching A or B
}

// Couplings reads commits (lists of changed files) and returns the
// pairs whose ratio reaches min, from most to least coupled.
func Couplings(commits [][]string, moduleOf func(string) string,
	min float64) []Pair {
	touched := map[string]int{}
	shared := map[[2]string]int{}
	for _, files := range commits {
		set := map[string]bool{}
		for _, f := range files {
			if m := moduleOf(f); m != "" {
				set[m] = true // ① a module counts once per commit
			}
		}
		mods := make([]string, 0, len(set))
		for m := range set {
			mods = append(mods, m)
			touched[m]++
		}
		slices.Sort(mods)
		for i := range mods {
			for j := i + 1; j < len(mods); j++ {
				shared[[2]string{mods[i], mods[j]}]++ // ② pair
			}
		}
	}
	var out []Pair
	for k, n := range shared {
		union := touched[k[0]] + touched[k[1]] - n // ③ Jaccard
		r := float64(n) / float64(union)
		if r >= min {
			out = append(out, Pair{k[0], k[1], n, r})
		}
	}
	slices.SortFunc(out, func(x, y Pair) int {
		return cmp.Or(cmp.Compare(y.Ratio, x.Ratio),
			cmp.Compare(x.A+x.B, y.A+y.B))
	})
	return out
}
