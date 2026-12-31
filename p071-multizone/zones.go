// Package multiaz implémente le pattern P071 Redondance multizone du
// livre The Scaling Edge : chaque zone peut absorber la perte d'une autre,
// et le trafic est réparti entre les zones saines.
// Code compagnon testé : go test -race ./...
package multiaz

import (
	"hash/fnv"
	"sort"
)

// PerZone : capacité à prévoir par zone pour survivre à la perte d'une
// zone entière (N + 1 zones).
func PerZone(peak float64, zones int) float64 {
	return peak / float64(zones-1) // ① les survivantes portent tout
}

type Router struct {
	healthy map[string]bool
}

func NewRouter(zones ...string) *Router {
	r := &Router{healthy: map[string]bool{}}
	for _, z := range zones {
		r.healthy[z] = true
	}
	return r
}

func (r *Router) SetHealthy(zone string, ok bool) { r.healthy[zone] = ok }

// Route choisit une zone saine, de façon stable pour une même clé.
func (r *Router) Route(key string) string {
	var up []string
	for z, ok := range r.healthy {
		if ok {
			up = append(up, z) // ② seules les zones saines comptent
		}
	}
	if len(up) == 0 {
		return ""
	}
	sort.Strings(up)
	h := fnv.New32a()
	h.Write([]byte(key))
	return up[h.Sum32()%uint32(len(up))] // ③ réparti sur les survivantes
}
