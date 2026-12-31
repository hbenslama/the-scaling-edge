package cell

import (
	"fmt"
	"testing"
)

// Solution to the exercise of entry P009. Statement and explanation:
// solutions/, at the root of the repository.

// Dedicated reserves cells for one organizer; the others go through the shared router.
type Dedicated struct {
	Pins   map[string]string // organizer -> reserved cell
	Shared *Router           // does not know the reserved cells
}

func (d Dedicated) Route(tenant string) (string, error) {
	if id, ok := d.Pins[tenant]; ok {
		return id, nil
	}
	return d.Shared.Route(tenant)
}

func TestNobodyElseLandsInTheDedicatedCell(t *testing.T) {
	d := Dedicated{Pins: map[string]string{"arena": "vip"}, Shared: NewRouter(
		Cell{ID: "c1", Max: 6000, Healthy: true}, Cell{ID: "c2", Max: 6000, Healthy: true})}
	if id, _ := d.Route("arena"); id != "vip" {
		t.Fatal(id)
	}
	for i := range 10_000 {
		if id, err := d.Route(fmt.Sprint("org-", i)); err != nil || id == "vip" {
			t.Fatalf("org-%d: %s %v", i, id, err)
		}
	}
}
