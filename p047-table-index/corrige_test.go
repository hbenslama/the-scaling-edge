package indextable

import (
	"slices"
	"testing"
)

// Corrigé de l'exercice de la fiche P047. Énoncé et explication :
// corriges/, à la racine du dépôt.

// Rename déplace les commandes d'un e-mail vers un autre, en une seule fois.
func (x *Index) Rename(from, to string) {
	x.mu.Lock()
	defer x.mu.Unlock()
	a, b := norm(from), norm(to)
	if a == b {
		return // seule la casse change
	}
	for _, l := range x.byEm[a] {
		if !slices.Contains(x.byEm[b], l) {
			x.byEm[b] = append(x.byEm[b], l)
		}
	}
	delete(x.byEm, a)
}

func TestRenameMovesEveryOrder(t *testing.T) {
	x := New()
	x.Add("old@mail.fr", Location{12, "ord-1"})
	x.Add("old@mail.fr", Location{305, "ord-2"})
	x.Add("new@mail.fr", Location{12, "ord-3"})
	x.Rename("old@mail.fr", "New@mail.fr")
	x.Rename("old@mail.fr", "New@mail.fr") // rejoué sans effet
	x.Rename("new@mail.fr", "NEW@mail.fr")
	if len(x.Lookup("old@mail.fr")) != 0 || len(x.Lookup("new@mail.fr")) != 3 {
		t.Fatalf("%v", x.Lookup("new@mail.fr"))
	}
}
