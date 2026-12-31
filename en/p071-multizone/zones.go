// Package multiaz implements the P071 Multi-AZ Redundancy pattern from the
// book The Scaling Edge: each zone can absorb the loss of another, and
// traffic is spread over the healthy zones.
// Tested companion code: go test -race ./...
package multiaz

import (
	"hash/fnv"
	"sort"
)

// PerZone: capacity to plan per zone to survive the loss of a whole
// zone (N + 1 zones).
func PerZone(peak float64, zones int) float64 {
	return peak / float64(zones-1) // ① the survivors carry everything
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

// Route picks a healthy zone, stably for the same key.
func (r *Router) Route(key string) string {
	var up []string
	for z, ok := range r.healthy {
		if ok {
			up = append(up, z) // ② only healthy zones count
		}
	}
	if len(up) == 0 {
		return ""
	}
	sort.Strings(up)
	h := fnv.New32a()
	h.Write([]byte(key))
	return up[h.Sum32()%uint32(len(up))] // ③ spread over the survivors
}
