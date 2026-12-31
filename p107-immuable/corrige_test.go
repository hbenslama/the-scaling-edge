package immuable

import (
	"strings"
	"testing"
)

// Corrigé de l'exercice de la fiche P107. Énoncé et explication :
// corriges/, à la racine du dépôt.

// Capacity rejoue un plan et rend le plus petit nombre d'instances en service.
func Capacity(steps []string, inService int) (lowest, extra int) {
	lowest, now, launched := inService, inService, 0
	for _, s := range steps {
		switch {
		case strings.HasPrefix(s, "lancer"):
			launched++ // pas encore prête : elle ne compte pas
			extra = max(extra, launched)
		case strings.HasPrefix(s, "attendre"):
			now, launched = now+launched, 0
		default:
			now--
		}
		lowest = min(lowest, now)
	}
	return lowest, extra
}

func TestOneAtATime(t *testing.T) {
	fleet := []Instance{{Name: "api-1"}, {Name: "api-2"}, {Name: "api-3"}, {Name: "api-4"}}
	if low, extra := Capacity(Roll(fleet, "img-42", 1), 4); low != 4 || extra != 1 {
		t.Fatalf("lot de 1: %d, +%d", low, extra)
	}
	if low, extra := Capacity(Roll(fleet, "img-42", 4), 4); low != 4 || extra != 4 {
		t.Fatalf("lot de 4 : il faut payer le double: %d, +%d", low, extra)
	}
}
