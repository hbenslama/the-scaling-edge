// Package pool implémente le pattern P092 Mutualisation en pool du livre
// The Scaling Edge : les petits clients partagent une même pile ; quand
// un pool est plein, on en ouvre un autre, au lieu d'une pile par client.
// Code compagnon testé : go test -race ./...
package pool

import (
	"slices"
	"sort"
)

type Tenant struct {
	ID   string
	Load int // requêtes par minute au pic
}

// Pack range les clients dans des pools de capacité fixe (premier
// emplacement libre, plus gros d'abord).
func Pack(ts []Tenant, capacity int) [][]string {
	ts = slices.Clone(ts)
	sort.Slice(ts, func(i, j int) bool { // ① les plus gros d'abord
		return ts[i].Load > ts[j].Load
	})
	var pools [][]string
	var free []int
	for _, t := range ts {
		placed := false
		for i := range pools {
			if free[i] >= t.Load { // ② le premier pool qui a la place
				pools[i] = append(pools[i], t.ID)
				free[i] -= t.Load
				placed = true
				break
			}
		}
		if !placed { // ③ aucun pool n'a la place : on en ouvre un
			pools = append(pools, []string{t.ID})
			free = append(free, capacity-t.Load)
		}
	}
	return pools
}
