package orchestration

import (
	"maps"
	"slices"
	"testing"
)

// Solution to the exercise of entry P101. Statement and explanation:
// solutions/, at the root of the repository.

// Spread places each replica in the least filled zone that still has room.
func Spread(replicas, cpuM int, nodes []Node, zone map[string]string) (map[string]int, int) {
	perZone, pending := map[string]int{}, 0
	for _, z := range zone {
		perZone[z] = 0
	}
	for range replicas {
		best := -1
		for i, n := range nodes {
			if n.FreeCPUm >= cpuM && (best < 0 || perZone[zone[n.Name]] < perZone[zone[nodes[best].Name]]) {
				best = i
			}
		}
		if best < 0 {
			pending++
			continue
		}
		nodes[best].FreeCPUm -= cpuM
		perZone[zone[nodes[best].Name]]++
	}
	return perZone, pending
}

func TestReplicasSpreadOverThreeZones(t *testing.T) {
	zone := map[string]string{"n1": "a", "n2": "a", "n3": "b", "n4": "c"}
	nodes := func() []Node { return []Node{{"n1", 4000}, {"n2", 4000}, {"n3", 4000}, {"n4", 4000}} }
	got, pending := Spread(7, 500, nodes(), zone)
	if pending != 0 || slices.Max(slices.Collect(maps.Values(got)))-slices.Min(slices.Collect(maps.Values(got))) > 1 {
		t.Fatalf("%v", got)
	}
	small := nodes()
	small[2].FreeCPUm = 0 // zone b full: ScheduleAnyway, place elsewhere
	if got, _ := Spread(6, 500, small, zone); got["a"] != 3 || got["b"] != 0 || got["c"] != 3 {
		t.Fatalf("%v", got)
	}
}
