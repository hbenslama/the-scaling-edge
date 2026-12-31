package cell

import (
	"fmt"
	"testing"
)

// Corrigé de l'exercice de la fiche P009. Énoncé et explication :
// corriges/, à la racine du dépôt.

// Dedicated réserve des cellules à un organisateur ; les autres passent par le routeur commun.
type Dedicated struct {
	Pins   map[string]string // organisateur -> cellule réservée
	Shared *Router           // ne connaît pas les cellules réservées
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
