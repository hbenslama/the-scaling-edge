// Package cost implements the P119 Cost-Aware Architecture pattern from
// the book The Scaling Edge: every euro is attached to a service, related
// to a business unit, and its growth compared with that of usage.
// Tested companion code: go test -race ./...
package cost

import (
	"fmt"
	"sort"
)

// Line: one line of the bill, with the service tag if it exists.
type Line struct {
	Service string // empty if the resource is not tagged
	Euros   float64
}

// Report: cost per service and per thousand orders.
func Report(lines []Line, orders float64) []string {
	by := map[string]float64{}
	total := 0.0
	for _, l := range lines {
		s := l.Service
		if s == "" {
			s = "(untagged)" // ① what cannot be attributed
		}
		by[s] += l.Euros
		total += l.Euros
	}
	names := make([]string, 0, len(by))
	for s := range by {
		names = append(names, s)
	}
	sort.Slice(names, func(i, j int) bool {
		return by[names[i]] > by[names[j]]
	})
	out := []string{fmt.Sprintf(
		"total €%.0f, €%.2f per 1000 orders",
		total, 1000*total/orders)} // ② the unit cost
	for _, s := range names {
		out = append(out, fmt.Sprintf("%-16s €%5.0f %3.0f%%",
			s, by[s], 100*by[s]/total))
	}
	return out
}

// Drift compares cost growth with usage growth.
func Drift(prevCost, cost, prevUnits, units float64) (string, bool) {
	gc := cost/prevCost - 1
	gu := units/prevUnits - 1
	msg := fmt.Sprintf("cost %+.0f%%, usage %+.0f%%", 100*gc, 100*gu)
	return msg, gc > gu+0.10 // ③ ten points apart: investigate
}
