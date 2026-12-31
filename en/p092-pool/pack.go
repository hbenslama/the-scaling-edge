// Package pool implements the P092 Pooled Tenancy pattern from the book
// The Scaling Edge: small customers share the same stack; when a pool is
// full, another one is opened, instead of one stack per customer.
// Tested companion code: go test -race ./...
package pool

import (
	"slices"
	"sort"
)

type Tenant struct {
	ID   string
	Load int // requests per minute at peak
}

// Pack places clients in fixed-capacity pools (first fit, largest
// first).
func Pack(ts []Tenant, capacity int) [][]string {
	ts = slices.Clone(ts)
	sort.Slice(ts, func(i, j int) bool { // ① largest first
		return ts[i].Load > ts[j].Load
	})
	var pools [][]string
	var free []int
	for _, t := range ts {
		placed := false
		for i := range pools {
			if free[i] >= t.Load { // ② the first pool with room
				pools[i] = append(pools[i], t.ID)
				free[i] -= t.Load
				placed = true
				break
			}
		}
		if !placed { // ③ no pool has room: open one
			pools = append(pools, []string{t.ID})
			free = append(free, capacity-t.Load)
		}
	}
	return pools
}
