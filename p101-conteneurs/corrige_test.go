package orchestration

import (
	"maps"
	"slices"
	"testing"
)

// Corrigé de l'exercice de la fiche P101. Énoncé et explication :
// corriges/, à la racine du dépôt.

// Spread place chaque réplique dans la zone la moins remplie qui a encore de la place.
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
	small[2].FreeCPUm = 0 // zone b pleine : ScheduleAnyway, on place ailleurs
	if got, _ := Spread(6, 500, small, zone); got["a"] != 3 || got["b"] != 0 || got["c"] != 3 {
		t.Fatalf("%v", got)
	}
}
